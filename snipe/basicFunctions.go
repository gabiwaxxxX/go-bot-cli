package snipe

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func QuerryClient(pairToken listing.PairTokenAdvanced) (*ethclient.Client, *big.Int) {
	ctx := context.Background()
	rpcURL, err := listing.GetWSConnection(pairToken.ChainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}
	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Printf("error creating client Swap: %s", err.Error())
	}

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal("NetworkID ", err)
	}
	return client, chainID
}

func BuildPathDir(pair listing.PairTokenAdvanced, direction string) []common.Address {
	if direction == "in" {
		return []common.Address{common.HexToAddress(pair.TokenIn.Address), common.HexToAddress(pair.TokenOut.Address)}
	} else {
		return []common.Address{common.HexToAddress(pair.TokenOut.Address), common.HexToAddress(pair.TokenIn.Address)}
	}

}

func BuildPathDirWithIn(pair listing.PairTokenAdvanced, tokenIn, direction string) []common.Address {

	tokenInAddr := listing.GetUniqueToken(pair.ChainName, tokenIn)

	if direction == "in" {
		return []common.Address{common.HexToAddress(tokenInAddr), common.HexToAddress(pair.TokenIn.Address), common.HexToAddress(pair.TokenOut.Address)}
	} else {
		return []common.Address{common.HexToAddress(pair.TokenOut.Address), common.HexToAddress(pair.TokenIn.Address), common.HexToAddress(tokenInAddr)}
	}

}

func CreateAuthWithNative(client *ethclient.Client, path []common.Address, nativeCoin string, chainID *big.Int) *bind.TransactOpts {
	auth, err := bind.NewKeyedTransactorWithChainID(commonF.GetUserInfo().PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	if path[0].String() == nativeCoin {
		// ask for eth value to send
		availableFunds := GetUserAvailableFundsForNativeToken(client, nativeCoin)
		log.Printf("You have  %.5f of Native Coin \n", availableFunds)
		log.Println("How much Native Coin do you want to send?")
		var ethValue float64
		fmt.Scanln(&ethValue)
		if ethValue > availableFunds {
			log.Fatal("You don't have enough funds")
		}
		if ethValue < 0 {
			log.Fatal("You can't send negative values")
		}
		if ethValue == 0 {
			log.Fatal("You can't send 0")
		}

		ethValue = ethValue * 1000000000000000000
		auth.Value = big.NewInt(int64(ethValue))

	}

	auth.GasLimit = 3000000
	auth.GasPrice, err = client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal("error getting gas price: ", err.Error())
	}

	// add 10% to auth.GasPrice *big.Int
	auth.GasPrice = new(big.Int).Div(new(big.Int).Mul(auth.GasPrice, big.NewInt(130)), big.NewInt(100))

	return auth
}

func CreateAuth(client *ethclient.Client, chainID *big.Int) *bind.TransactOpts {
	auth, err := bind.NewKeyedTransactorWithChainID(commonF.GetUserInfo().PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	auth.GasLimit = 3000000
	auth.GasPrice, err = client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal("error getting gas price: ", err.Error())
	}

	// add 10% to auth.GasPrice *big.Int
	auth.GasPrice = new(big.Int).Div(new(big.Int).Mul(auth.GasPrice, big.NewInt(130)), big.NewInt(100))

	return auth
}
