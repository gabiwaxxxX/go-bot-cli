package snipe

import (
	"math/big"

	"github.com/gabiwaxxxX/bot-cli/listing"
)

func HexToInt(hex string) *big.Int {
	i := new(big.Int)
	i.SetString(hex, 16)
	return i
}

func AddNewTokenInToTokens(s []listing.Token, e listing.Token) []listing.Token {
	var newList []listing.Token
	newList = append(newList, e)
	for _, t := range s {
		newList = append(newList, t)
	}
	return newList
}
