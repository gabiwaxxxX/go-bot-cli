package listing

type BlockExplorer struct {
	Address string `json:"address"`
	Token   string `json:"token"`
	Code    string `json:"code"`
	Txs     string `json:"txs"`
}

type DexData []struct {
	Name    string `json:"name"`
	Factory string `json:"factory"`
	Router  string `json:"router"`
	Amm     string `json:"AMM"`
}

func ImportNewData() {
	//will ask the user what type of data he wants to import
	// if he wants to create a new BlockChain data folder
	// if he wants to import a new token list
}
