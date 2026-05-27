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

const trendingPoolsURL = "https://api.geckoterminal.com/api/v2/networks/trending_pools"

const (
	maxPages         = 5
	pollInterval     = 60 * time.Second
	interPageDelay   = 2500 * time.Millisecond
	minReserveUSD    = 50000
	minAgeHours      = 720
	threshold1hPct   = 10
	threshold6hPct   = 60
	threshold24hPct  = 60
)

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
	log.Printf("DIP ALERT name=%q id=%s reserve=%s 24h=%s%% 6h=%s%% 1h=%s%% 5m=%s%% swaps24h=%d url=%s",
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
			pools, err := fetchTrendingPools(page)
			if err != nil {
				log.Printf("page %d fetch error: %v", page, err)
				break
			}
			if len(pools) == 0 {
				break
			}
			scanned += len(pools)
			for _, pool := range pools {
				if evaluatePool(notify, pool) {
					matched++
				}
			}
		}
		log.Printf("cycle done: scanned=%d matched=%d, sleeping %s", scanned, matched, pollInterval)
		time.Sleep(pollInterval)
	}
}

func fetchTrendingPools(page int) ([]V2Pool, error) {
	endpoint := fmt.Sprintf("%s?page=%d", trendingPoolsURL, page)
	resp, err := http.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %.200s", resp.StatusCode, body)
	}

	var result V2PoolsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal: %w (body prefix: %.200s)", err, body)
	}
	return result.Data, nil
}

func evaluatePool(notify Notifier, pool V2Pool) bool {
	pc := pool.Attributes.PriceChangePercentage
	if pc.H24 == "" || pc.H6 == "" || pc.H1 == "" || pc.M5 == "" {
		return false
	}

	// stale-data guard: identical values across all windows usually means no data
	if pc.H24 == pc.H6 && pc.H24 == pc.H1 && pc.H24 == pc.M5 {
		return false
	}

	if !strings.HasPrefix(pc.H24, "-") || !strings.HasPrefix(pc.H6, "-") || !strings.HasPrefix(pc.H1, "-") {
		return false
	}

	if absPercent(pc.H24) <= threshold24hPct || absPercent(pc.H6) <= threshold6hPct || absPercent(pc.H1) <= threshold1hPct {
		return false
	}

	reserve, err := strconv.ParseFloat(pool.Attributes.ReserveInUSD, 64)
	if err != nil || reserve <= minReserveUSD {
		return false
	}

	createdAt, err := time.Parse(time.RFC3339, pool.Attributes.PoolCreatedAt)
	if err != nil {
		log.Printf("cannot parse pool_created_at %q: %v", pool.Attributes.PoolCreatedAt, err)
		return false
	}
	if time.Since(createdAt).Hours() <= minAgeHours {
		return false
	}

	network, addr := splitPoolID(pool.ID)
	if network == "" {
		return false
	}

	notify(DipAlert{
		Id:             pool.ID,
		Name:           pool.Attributes.Name,
		PairAddr:       addr,
		Url:            dexscreenerURL(network, addr),
		PriceChange5m:  pc.M5,
		PriceChange1h:  pc.H1,
		PriceChange6h:  pc.H6,
		PriceChange24h: pc.H24,
		ReserveUSD:     pool.Attributes.ReserveInUSD,
		SwapCount24h:   pool.Attributes.Transactions.H24.Buys + pool.Attributes.Transactions.H24.Sells,
	})
	return true
}

// V2 pool IDs are formatted "<network>_<address>" (e.g. "eth_0xabc...").
func splitPoolID(id string) (string, string) {
	idx := strings.Index(id, "_")
	if idx < 0 {
		return "", ""
	}
	return id[:idx], id[idx+1:]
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

func absPercent(s string) float64 {
	if strings.HasPrefix(s, "-") {
		s = s[1:]
	}
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
