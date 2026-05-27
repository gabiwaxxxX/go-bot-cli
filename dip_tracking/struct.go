package dip_tracking

type V2PoolsResponse struct {
	Data []V2Pool `json:"data"`
}

type V2Pool struct {
	ID         string           `json:"id"`
	Type       string           `json:"type"`
	Attributes V2PoolAttributes `json:"attributes"`
}

type V2PoolAttributes struct {
	Name                  string        `json:"name"`
	Address               string        `json:"address"`
	PoolCreatedAt         string        `json:"pool_created_at"`
	ReserveInUSD          string        `json:"reserve_in_usd"`
	PriceChangePercentage V2PriceChange `json:"price_change_percentage"`
	Transactions          struct {
		H24 struct {
			Buys  int `json:"buys"`
			Sells int `json:"sells"`
		} `json:"h24"`
	} `json:"transactions"`
}

type V2PriceChange struct {
	M5  string `json:"m5"`
	H1  string `json:"h1"`
	H6  string `json:"h6"`
	H24 string `json:"h24"`
}
