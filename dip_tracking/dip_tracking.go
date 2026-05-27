package dip_tracking

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const poolsURL = "https://app.geckoterminal.com/api/p1/pools?include=dex%2Cdex.network%2Ctokens&include_network_metrics=true&include_meta=1"

const (
	maxPages         = 500
	pollInterval     = 60 * time.Second
	interPageDelay   = 1500 * time.Millisecond
	rateLimitBackoff = 30 * time.Second
	maxRateRetries   = 3
	minReserveUSD    = 50000
	minAgeHours      = 720
	threshold1hPct   = 10
	threshold6hPct   = 60
	threshold24hPct  = 60
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type Notifier func(DipAlert)

type DipAlert struct {
	Id             string
	Name           string
	PairAddr       string
	Url            string
	PriceChange5m  string
	PriceChange1h  string
	PriceChange6h  string
	PriceChange24h string
	ReserveUSD     string
	SwapCount24h   int
}

func LogNotifier(alert DipAlert) {
	log.Printf("DIP ALERT name=%q id=%s reserve=%s 24h=%s 6h=%s 1h=%s 5m=%s swaps24h=%d url=%s",
		alert.Name, alert.Id, alert.ReserveUSD,
		alert.PriceChange24h, alert.PriceChange6h, alert.PriceChange1h, alert.PriceChange5m,
		alert.SwapCount24h, alert.Url)
}

func DipTracking(notify Notifier) {
	if notify == nil {
		notify = LogNotifier
	}

	for {
		scanned, matched := 0, 0
		for page := 1; page <= maxPages; page++ {
			if page > 1 {
				time.Sleep(interPageDelay)
			}
			result, err := fetchPoolsPage(page)
			if err != nil {
				log.Printf("page %d fetch error: %v", page, err)
				break
			}
			if result == nil || len(result.Data) == 0 {
				break
			}
			dexToNetwork := buildDexToNetwork(result.Included)
			scanned += len(result.Data)
			for _, pool := range result.Data {
				network := dexToNetwork[pool.Rels.Dex.Data.ID]
				if evaluatePool(notify, pool, network) {
					matched++
				}
			}
			if page%25 == 0 {
				log.Printf("progress: page=%d scanned=%d matched=%d", page, scanned, matched)
			}
		}
		log.Printf("cycle done: scanned=%d matched=%d, sleeping %s", scanned, matched, pollInterval)
		time.Sleep(pollInterval)
	}
}

func fetchPoolsPage(page int) (*P1Response, error) {
	endpoint := fmt.Sprintf("%s&page=%d", poolsURL, page)

	for attempt := 0; attempt <= maxRateRetries; attempt++ {
		if attempt > 0 {
			log.Printf("page %d: rate-limited, backing off %s (retry %d/%d)", page, rateLimitBackoff, attempt, maxRateRetries)
			time.Sleep(rateLimitBackoff)
		}

		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("accept", "application/json, text/plain, */*")
		req.Header.Set("origin", "https://www.geckoterminal.com")
		req.Header.Set("referer", "https://www.geckoterminal.com/")
		req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36")

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}

		// 404 means we walked off the end of available pages — clean EOF, not an error.
		if resp.StatusCode == http.StatusNotFound {
			return nil, nil
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d: %.200s", resp.StatusCode, body)
		}

		var result P1Response
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("unmarshal: %w (body prefix: %.200s)", err, body)
		}
		return &result, nil
	}
	return nil, fmt.Errorf("page %d: still rate-limited after %d retries", page, maxRateRetries)
}

// buildDexToNetwork resolves dex_id → network identifier (e.g. "eth", "bsc")
// by walking the response's included array. Pool data only carries a dex ID;
// the network identifier is one hop further (dex → network).
func buildDexToNetwork(included []P1Included) map[string]string {
	netIDToIdent := make(map[string]string)
	dexToNetID := make(map[string]string)
	for _, inc := range included {
		switch inc.Type {
		case "network":
			netIDToIdent[inc.ID] = inc.Attributes.Identifier
		case "dex":
			dexToNetID[inc.ID] = inc.Relationships.Network.Data.ID
		}
	}
	out := make(map[string]string, len(dexToNetID))
	for dexID, netID := range dexToNetID {
		if ident, ok := netIDToIdent[netID]; ok {
			out[dexID] = ident
		}
	}
	return out
}

func evaluatePool(notify Notifier, pool P1Pool, network string) bool {
	pc := pool.Attributes.PricePercentChanges
	if pc.Last24h == "" || pc.Last6h == "" || pc.Last1h == "" || pc.Last5m == "" {
		return false
	}

	// stale-data guard: identical values across all windows usually mean no data
	if pc.Last24h == pc.Last6h && pc.Last24h == pc.Last1h && pc.Last24h == pc.Last5m {
		return false
	}

	if !strings.HasPrefix(pc.Last24h, "-") || !strings.HasPrefix(pc.Last6h, "-") || !strings.HasPrefix(pc.Last1h, "-") {
		return false
	}

	if absPercent(pc.Last24h) <= threshold24hPct || absPercent(pc.Last6h) <= threshold6hPct || absPercent(pc.Last1h) <= threshold1hPct {
		return false
	}

	reserve, err := strconv.ParseFloat(pool.Attributes.ReserveInUSD, 64)
	if err != nil || reserve <= minReserveUSD {
		return false
	}

	createdAt, err := parsePoolCreatedAt(pool.Attributes.PoolCreatedAt)
	if err != nil {
		log.Printf("cannot parse pool_created_at %q: %v", pool.Attributes.PoolCreatedAt, err)
		return false
	}
	if time.Since(createdAt).Hours() <= minAgeHours {
		return false
	}

	if network == "" {
		return false
	}

	notify(DipAlert{
		Id:             pool.ID,
		Name:           pool.Attributes.Name,
		PairAddr:       pool.Attributes.Address,
		Url:            dexscreenerURL(network, pool.Attributes.Address),
		PriceChange5m:  pc.Last5m,
		PriceChange1h:  pc.Last1h,
		PriceChange6h:  pc.Last6h,
		PriceChange24h: pc.Last24h,
		ReserveUSD:     pool.Attributes.ReserveInUSD,
		SwapCount24h:   pool.Attributes.SwapCount24h,
	})
	return true
}

func parsePoolCreatedAt(s string) (time.Time, error) {
	// p1 uses both "2026-05-25T01:51:46.000Z" and plain "2026-05-25T01:51:46Z"
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

func dexscreenerURL(network, addr string) string {
	switch network {
	case "eth":
		return "https://dexscreener.com/ethereum/" + addr
	case "polygon_pos":
		return "https://dexscreener.com/polygon/" + addr
	case "ftm":
		return "https://dexscreener.com/fantom/" + addr
	case "avax":
		return "https://dexscreener.com/avalanche/" + addr
	default:
		return "https://dexscreener.com/" + network + "/" + addr
	}
}

// Values look like "+0.04%" or "-1.07%"; strip sign and "%" before parsing.
func absPercent(s string) float64 {
	s = strings.TrimSuffix(s, "%")
	s = strings.TrimPrefix(s, "-")
	s = strings.TrimPrefix(s, "+")
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
