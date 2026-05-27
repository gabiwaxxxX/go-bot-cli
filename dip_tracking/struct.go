package dip_tracking

type P1Response struct {
	Data     []P1Pool     `json:"data"`
	Included []P1Included `json:"included"`
}

type P1Pool struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Attributes P1PoolAttrs    `json:"attributes"`
	Rels       P1PoolRels     `json:"relationships"`
}

type P1PoolAttrs struct {
	Address             string         `json:"address"`
	Name                string         `json:"name"`
	ReserveInUSD        string         `json:"reserve_in_usd"`
	SwapCount24h        int            `json:"swap_count_24h"`
	PoolCreatedAt       string         `json:"pool_created_at"`
	PricePercentChanges P1PriceChanges `json:"price_percent_changes"`
}

type P1PriceChanges struct {
	Last5m  string `json:"last_5m"`
	Last1h  string `json:"last_1h"`
	Last6h  string `json:"last_6h"`
	Last24h string `json:"last_24h"`
}

type P1PoolRels struct {
	Dex struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	} `json:"dex"`
}

type P1Included struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Attributes struct {
		Identifier string `json:"identifier"`
	} `json:"attributes"`
	Relationships struct {
		Network struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		} `json:"network"`
	} `json:"relationships"`
}
