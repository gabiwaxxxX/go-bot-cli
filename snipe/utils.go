package snipe

import "math/big"

func HexToInt(hex string) *big.Int {
	i := new(big.Int)
	i.SetString(hex, 16)
	return i
}
