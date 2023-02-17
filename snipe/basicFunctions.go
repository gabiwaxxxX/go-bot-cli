package snipe

import (
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func QuerryClientS(chainName string) (*ethclient.Client, *big.Int) {
	ctx := context.Background()
	rpcURL, err := listing.GetWSConnection(chainName)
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

func BuildPathDirS(snipeI SnipeStructure, direction string) []common.Address {
	path := []common.Address{}
	if direction == "in" {
		for _, token := range snipeI.Tokens {
			path = append(path, common.HexToAddress(token.Address))
		}
	} else {
		for i := len(snipeI.Tokens) - 1; i >= 0; i-- {
			path = append(path, common.HexToAddress(snipeI.Tokens[i].Address))
		}
	}

	return path

}

func CreateAuthS(client *ethclient.Client, chainID *big.Int, snipeI SnipeStructure) *bind.TransactOpts {
	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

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
	if snipeI.Tokens[0].Address == nativeCoin {
		auth.Value = snipeI.Amounts.amountIn.bigAmount
	}

	return auth
}
