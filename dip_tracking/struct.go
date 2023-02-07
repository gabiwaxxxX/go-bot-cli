package dip_tracking

import "time"

type ResultPage struct {
	Data []struct {
		// The fields in the JSON response will go here.
		Id         string `json:"id"`
		Attributes struct {
			// The fields in the JSON response will go here.
			Address               string `json:"address"`
			Name                  string `json:"name"`
			Swap_count_24h        int    `json:"swap_count_24h"`
			Price_percent_changes struct {
				// The fields in the JSON response will go here.
				Last_5m  string `json:"last_5m"`
				Last_1h  string `json:"last_1h"`
				Last_6h  string `json:"last_6h"`
				Last_24h string `json:"last_24h"`
			} `json:"price_percent_changes"`
			Reserve_in_usd string `json:"reserve_in_usd"`
		} `json:"attributes"`
	} `json:"data"`

	Links struct {
		Next string `json:"next"`
		Last struct {
			Href string `json:"href"`
		}
	} `json:"links"`

	// The links in the JSON response will go here.

}

type Data struct {
	// The fields in the JSON response will go here.
	Id         string `json:"id"`
	Attributes struct {
		// The fields in the JSON response will go here.
		Address               string `json:"address"`
		Name                  string `json:"name"`
		Swap_count_24h        int    `json:"swap_count_24h"`
		Price_percent_changes struct {
			// The fields in the JSON response will go here.
			Last_5m  string `json:"last_5m"`
			Last_1h  string `json:"last_1h"`
			Last_6h  string `json:"last_6h"`
			Last_24h string `json:"last_24h"`
		} `json:"price_percent_changes"`
		Reserve_in_usd string `json:"reserve_in_usd"`
	} `json:"attributes"`
}
type Result2Page struct {
	Data struct {
		// The fields in the JSON response will go here.
		Attributes struct {
			// The fields in the JSON response will go here.
			Pools []struct {
				// The fields in the JSON response will go here.
				Network struct {
					// The fields in the JSON response will go here.
					Identifier string `json:"identifier"`
				} `json:"network"`
				Dex struct {
					// The fields in the JSON response will go here.
					Name string `json:"name"`
				} `json:"dex"`
				Tokens []struct {
					// The fields in the JSON response will go here.
					Symbol        string `json:"symbol"`
					Is_base_token bool   `json:"is_base_token"`
				} `json:"tokens"`
			} `json:"pools"`
		} `json:"attributes"`
	} `json:"data"`
}

type DexScreenPair struct {
	Pairs []struct {
		// ChainID     string   `json:"chainId"`
		// DexID       string   `json:"dexId"`
		// URL         string   `json:"url"`
		// PairAddress string   `json:"pairAddress"`
		// Labels      []string `json:"labels"`
		// BaseToken   struct {
		// 	Address string `json:"address"`
		// 	Name    string `json:"name"`
		// 	Symbol  string `json:"symbol"`
		// } `json:"baseToken"`
		// QuoteToken struct {
		// 	Address string `json:"address"`
		// 	Name    string `json:"name"`
		// 	Symbol  string `json:"symbol"`
		// } `json:"quoteToken"`
		// PriceNative string `json:"priceNative"`
		// PriceUsd    string `json:"priceUsd"`
		// Txns        struct {
		// 	H24 struct {
		// 		Buys  int `json:"buys"`
		// 		Sells int `json:"sells"`
		// 	} `json:"h24"`
		// 	H6 struct {
		// 		Buys  int `json:"buys"`
		// 		Sells int `json:"sells"`
		// 	} `json:"h6"`
		// 	H1 struct {
		// 		Buys  int `json:"buys"`
		// 		Sells int `json:"sells"`
		// 	} `json:"h1"`
		// 	M5 struct {
		// 		Buys  int `json:"buys"`
		// 		Sells int `json:"sells"`
		// 	} `json:"m5"`
		// } `json:"txns"`
		// Volume struct {
		// 	H24 float64 `json:"h24"`
		// 	H6  float64 `json:"h6"`
		// 	H1  int     `json:"h1"`
		// 	M5  int     `json:"m5"`
		// } `json:"volume"`
		PriceChange struct {
			Last_5m  float64 `json:"m5"`
			Last_1h  float64 `json:"h1"`
			Last_6h  float64 `json:"h6"`
			Last_24h float64 `json:"h24"`
		} `json:"priceChange"`
		// Liquidity struct {
		// 	Usd   float64 `json:"usd"`
		// 	Base  int     `json:"base"`
		// 	Quote float64 `json:"quote"`
		// } `json:"liquidity"`
		// Fdv           float64 `json:"fdv"`
		PairCreatedAt int64 `json:"pairCreatedAt"`
	} `json:"pairs"`
}

type DexTools struct {
	Code string `json:"code"`
	Data []struct {
		ID struct {
			Chain    string `json:"chain"`
			Exchange string `json:"exchange"`
			Pair     string `json:"pair"`
			Token    string `json:"token"`
			TokenRef string `json:"tokenRef"`
		} `json:"id"`
		CreationBlock int       `json:"creationBlock"`
		CreationTime  time.Time `json:"creationTime"`
		DextScore     struct {
			Information  int `json:"information"`
			Holders      int `json:"holders"`
			Pool         int `json:"pool"`
			Transactions int `json:"transactions"`
			Creation     int `json:"creation"`
			Total        int `json:"total"`
		} `json:"dextScore"`
		Name      string `json:"name"`
		NameRef   string `json:"nameRef"`
		Symbol    string `json:"symbol"`
		SymbolRef string `json:"symbolRef"`
		Type      string `json:"type"`
		Team      struct {
			Wallet string `json:"wallet"`
		} `json:"team"`
		Locks   []interface{} `json:"locks"`
		Metrics struct {
			InitialLiquidity   float64   `json:"initialLiquidity"`
			Liquidity          float64   `json:"liquidity"`
			LiquidityUpdatedAt time.Time `json:"liquidityUpdatedAt"`
			Reserve            float64   `json:"reserve"`
			ReserveRef         float64   `json:"reserveRef"`
		} `json:"metrics"`
		Votes struct {
			Warning   int `json:"_warning"`
			Downvotes int `json:"downvotes"`
			Upvotes   int `json:"upvotes"`
		} `json:"votes"`
		Token struct {
			ID struct {
				Chain string `json:"chain"`
				Token string `json:"token"`
			} `json:"id"`
			Decimals int `json:"decimals"`
			Info     struct {
				Dextools      bool   `json:"dextools"`
				Ventures      bool   `json:"ventures"`
				BlueCheckmark string `json:"blueCheckmark"`
				Description   string `json:"description"`
			} `json:"info"`
			Locks   []interface{} `json:"locks"`
			Metrics struct {
				MaxSupply            int         `json:"maxSupply"`
				TotalSupply          float64     `json:"totalSupply"`
				Holders              int         `json:"holders"`
				HoldersUpdatedAt     time.Time   `json:"holdersUpdatedAt"`
				TxCount              int         `json:"txCount"`
				TotalSupplyUpdatedAt time.Time   `json:"totalSupplyUpdatedAt"`
				Mcap                 interface{} `json:"mcap"`
				Fdv                  float64     `json:"fdv"`
			} `json:"metrics"`
			Name          string    `json:"name"`
			Symbol        string    `json:"symbol"`
			TotalSupply   string    `json:"totalSupply"`
			CreationBlock int       `json:"creationBlock"`
			CreationTime  time.Time `json:"creationTime"`
			Audit         struct {
				CodeVerified     bool      `json:"codeVerified"`
				Date             time.Time `json:"date"`
				LockTransactions bool      `json:"lockTransactions"`
				Mint             bool      `json:"mint"`
				Proxy            bool      `json:"proxy"`
				Status           string    `json:"status"`
				UnlimitedFees    bool      `json:"unlimitedFees"`
				Version          int       `json:"version"`
			} `json:"audit"`
			Links struct {
				Telegram string `json:"telegram"`
				Twitter  string `json:"twitter"`
				Website  string `json:"website"`
			} `json:"links"`
			Logo string `json:"logo"`
		} `json:"token"`
		Price   float64 `json:"price"`
		Price6H struct {
			Volume float64 `json:"volume"`
			Swaps  int     `json:"swaps"`
			Price  float64 `json:"price"`
			Buys   int     `json:"buys"`
			Sells  int     `json:"sells"`
		} `json:"price6h"`
		Price24H struct {
			Volume float64 `json:"volume"`
			Swaps  int     `json:"swaps"`
			Price  float64 `json:"price"`
			Buys   int     `json:"buys"`
			Sells  int     `json:"sells"`
		} `json:"price24h"`
	} `json:"data"`
}

type PriceDifferencies struct {
	PriceChange6h  []float64
	PriceChange24h []float64
}

type DexToolsPair struct {
	Code string `json:"code"`
	Data []struct {
		ID struct {
			Chain    string `json:"chain"`
			Exchange string `json:"exchange"`
			Pair     string `json:"pair"`
			Token    string `json:"token"`
			TokenRef string `json:"tokenRef"`
		} `json:"id"`
		CreationBlock int       `json:"creationBlock"`
		CreationTime  time.Time `json:"creationTime"`
		Symbol        string    `json:"symbol"`
		Name          string    `json:"name"`
		SymbolRef     string    `json:"symbolRef"`
		NameRef       string    `json:"nameRef"`
		Type          string    `json:"type"`
		Metrics       struct {
			Reserve            float64   `json:"reserve"`
			ReserveRef         float64   `json:"reserveRef"`
			InitialLiquidity   float64   `json:"initialLiquidity"`
			Liquidity          float64   `json:"liquidity"`
			LiquidityUpdatedAt time.Time `json:"liquidityUpdatedAt"`
		} `json:"metrics"`
		Locks []struct {
			ID         string    `json:"_id"`
			UnlockDate time.Time `json:"unlockDate"`
			Amount     float64   `json:"amount"`
			ProviderID string    `json:"providerId"`
			API        string    `json:"api"`
			LockID     string    `json:"lockId"`
			Percent    float64   `json:"percent"`
			Type       string    `json:"type"`
		} `json:"locks"`
		DextScore struct {
			Information  int `json:"information"`
			Holders      int `json:"holders"`
			Pool         int `json:"pool"`
			Transactions int `json:"transactions"`
			Creation     int `json:"creation"`
			Total        int `json:"total"`
		} `json:"dextScore"`
		Votes struct {
			Warning   int `json:"_warning"`
			Downvotes int `json:"downvotes"`
			Upvotes   int `json:"upvotes"`
		} `json:"votes"`
		Token struct {
			ID struct {
				Chain string `json:"chain"`
				Token string `json:"token"`
			} `json:"id"`
			Symbol        string    `json:"symbol"`
			Name          string    `json:"name"`
			CreationBlock int       `json:"creationBlock"`
			CreationTime  time.Time `json:"creationTime"`
			Metrics       struct {
				Fdv                  float64     `json:"fdv"`
				Tmcap                float64     `json:"tmcap"`
				Holders              int         `json:"holders"`
				TxCount              int         `json:"txCount"`
				UpdatedAt            time.Time   `json:"updatedAt"`
				HoldersUpdatedAt     time.Time   `json:"holdersUpdatedAt"`
				CirculatingSupply    interface{} `json:"circulatingSupply"`
				MaxSupply            int         `json:"maxSupply"`
				TotalSupply          int         `json:"totalSupply"`
				TotalSupplyUpdatedAt time.Time   `json:"totalSupplyUpdatedAt"`
				Mcap                 interface{} `json:"mcap"`
			} `json:"metrics"`
			Decimals    string `json:"decimals"`
			TotalSupply string `json:"totalSupply"`
			Info        struct {
				Cmc           string `json:"cmc"`
				Coingecko     bool   `json:"coingecko"`
				Dextools      bool   `json:"dextools"`
				BlueCheckmark string `json:"blueCheckmark"`
				Description   string `json:"description"`
				Email         string `json:"email"`
				Ventures      bool   `json:"ventures"`
			} `json:"info"`
			Audit struct {
				CodeVerified     bool      `json:"codeVerified"`
				Date             time.Time `json:"date"`
				LockTransactions bool      `json:"lockTransactions"`
				Mint             bool      `json:"mint"`
				Proxy            bool      `json:"proxy"`
				Status           string    `json:"status"`
				UnlimitedFees    bool      `json:"unlimitedFees"`
				Version          int       `json:"version"`
			} `json:"audit"`
			Links struct {
				Facebook string `json:"facebook"`
				Reddit   string `json:"reddit"`
				Telegram string `json:"telegram"`
				Twitter  string `json:"twitter"`
				Website  string `json:"website"`
			} `json:"links"`
		} `json:"token"`
		Price   float64 `json:"price"`
		Price6H struct {
			Volume float64 `json:"volume"`
			Swaps  int     `json:"swaps"`
			Price  float64 `json:"price"`
			Buys   int     `json:"buys"`
			Sells  int     `json:"sells"`
		} `json:"price6h"`
		Price24H struct {
			Volume float64 `json:"volume"`
			Swaps  int     `json:"swaps"`
			Price  float64 `json:"price"`
			Buys   int     `json:"buys"`
			Sells  int     `json:"sells"`
		} `json:"price24h"`
	} `json:"data"`
}
