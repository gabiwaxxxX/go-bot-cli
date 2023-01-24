package commonF

import (
	"math/big"
)

type PairTokenAdvanced struct {
	TokenIn         Token
	PriceTokenIn    float64
	TokenOut        Token
	PairAddress     string
	TokenInReserve  *big.Float
	TokenOutReserve *big.Float
	ValueReserveIn  float64
	FactoryAddress  string
	RouterAddress   string
	ChainName       string
	From            string
}

type Token struct {
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
	Supply   *big.Float
}

func Uint8ToInt(u uint8) int {
	return int(u)
}

func ContainsString(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}
