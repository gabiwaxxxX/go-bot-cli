package listing

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

// maxSubsPerWSClient caps how many active subscriptions share a single
// websocket connection. dRPC and similar providers enforce a per-connection
// limit (close code 1008) so we open additional connections rather than
// pile every subscription onto one. Override via WS_SUBS_PER_CLIENT.
var maxSubsPerWSClient = func() int {
	if v := os.Getenv("WS_SUBS_PER_CLIENT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 5
}()

type wsEntry struct {
	client *ethclient.Client
	subs   int
}

type wsChainPool struct {
	mu      sync.Mutex
	entries []*wsEntry
}

var (
	wsPoolsMu sync.Mutex
	wsPools   = map[string]*wsChainPool{}
)

// ReleaseFunc decrements the subscription count on the leased client.
// Callers must invoke it once when their subscription ends.
type ReleaseFunc func()

func getOrCreatePool(chainName string) *wsChainPool {
	wsPoolsMu.Lock()
	defer wsPoolsMu.Unlock()
	p, ok := wsPools[chainName]
	if !ok {
		p = &wsChainPool{}
		wsPools[chainName] = p
	}
	return p
}

// LeaseChainClient returns a websocket client with capacity for one more
// subscription, opening a new connection if every existing one is at the
// per-client cap. The returned ReleaseFunc must be called when the
// subscription is no longer active (typically via defer).
func LeaseChainClient(chainName string) (*ethclient.Client, ReleaseFunc, error) {
	pool := getOrCreatePool(chainName)
	pool.mu.Lock()
	defer pool.mu.Unlock()

	for _, e := range pool.entries {
		if e.subs < maxSubsPerWSClient {
			e.subs++
			entry := e
			return entry.client, func() { releaseSub(pool, entry) }, nil
		}
	}

	urls, err := GetAllWSConnections(chainName)
	if err != nil {
		return nil, nil, err
	}
	if len(urls) == 0 {
		return nil, nil, fmt.Errorf("no RPC URLs configured for chain %s", chainName)
	}

	// Round-robin across configured providers so we don't slam one endpoint.
	// Try each URL once before giving up; some providers may be temporarily down.
	startIdx := len(pool.entries) % len(urls)
	var client *ethclient.Client
	var dialedURL string
	for offset := 0; offset < len(urls); offset++ {
		url := urls[(startIdx+offset)%len(urls)]
		c, derr := commonF.GetClient(url)
		if derr == nil {
			client = c
			dialedURL = url
			break
		}
		log.Printf("ws pool[%s]: dial failed for %s: %s", chainName, url, derr.Error())
		err = derr
	}
	if client == nil {
		return nil, nil, err
	}

	entry := &wsEntry{client: client, subs: 1}
	pool.entries = append(pool.entries, entry)
	log.Printf("ws pool[%s]: opened client #%d on %s (cap %d subs/client)", chainName, len(pool.entries), shortURL(dialedURL), maxSubsPerWSClient)
	return client, func() { releaseSub(pool, entry) }, nil
}

func shortURL(u string) string {
	if i := strings.Index(u, "?"); i >= 0 {
		u = u[:i]
	}
	return u
}

func releaseSub(pool *wsChainPool, entry *wsEntry) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if entry.subs > 0 {
		entry.subs--
	}
}

// InvalidateChainClient removes the given client from the pool and closes
// it. Other clients in the pool keep serving the remaining subscriptions.
// Safe to call concurrently — only the first caller for a given client
// performs the removal.
func InvalidateChainClient(chainName string, dead *ethclient.Client) {
	wsPoolsMu.Lock()
	pool, ok := wsPools[chainName]
	wsPoolsMu.Unlock()
	if !ok {
		return
	}

	pool.mu.Lock()
	defer pool.mu.Unlock()
	for i, e := range pool.entries {
		if e.client == dead {
			e.client.Close()
			pool.entries = append(pool.entries[:i], pool.entries[i+1:]...)
			log.Printf("ws pool[%s]: invalidated client (%d remaining)", chainName, len(pool.entries))
			return
		}
	}
}
