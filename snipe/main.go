package snipe

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CallSwapTokenForTokensWithFee(pairAddress string) {
	t0 := time.Now()

	ctx := context.Background()
	concernedPair := QuerryPair(pairAddress)
	if (concernedPair == listing.PairTokenAdvanced{}) {

	}
	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPath(concernedPair)
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	auth := CreateAuth(client, path, nativeCoin, chainID)

	var amountIn *big.Int

	if path[0].String() == nativeCoin {
		amountIn = auth.Value
	} else {
		fmt.Printf("How much %s do you want to in ? ", concernedPair.TokenIn.Symbol)
		var tokenInValue float64
		fmt.Scanln(&tokenInValue)
		tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
		amountIn = big.NewInt(int64(tokenInValue))
	}
	amountOutMin := GetAmountOutMin(concernedPair, amountIn)
	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[0].String() == nativeCoin {
		tx, err = router.SwapExactETHForTokens(auth, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		tx, err = router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, amountIn, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}

	}

	// utils.AwaitToConfirmTx(tx)
	log.Printf("Time to process before sending : %v", time.Now().Sub(t0))

	bind.WaitMined(ctx, client, tx)
	receipt, err := client.TransactionReceipt(ctx, tx.Hash())
	if err != nil {
		log.Fatal("not founded", err)
	}
	fmt.Printf("Transaction status: %v\n", receipt.Status)
	fmt.Printf("Transaction receipt: %v\n", receipt.TxHash)
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))

}
func CallSwapTokenForTokensWithFeeMultiple(pairAddress string) {
	t0 := time.Now()

	ctx := context.Background()
	concernedPair := QuerryPair(pairAddress)
	if (concernedPair == listing.PairTokenAdvanced{}) {

	}
	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPath(concernedPair)
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	var buying bool = true

	for buying {
		auth := CreateAuth(client, path, nativeCoin, chainID)

		var amountIn *big.Int

		if path[0].String() == nativeCoin {
			amountIn = auth.Value
		} else {
			fmt.Printf("How much %s do you want to in ? ", concernedPair.TokenIn.Symbol)
			var tokenInValue float64
			fmt.Scanln(&tokenInValue)
			tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
			amountIn = big.NewInt(int64(tokenInValue))
		}
		amountOutMin := GetAmountOutMin(concernedPair, amountIn)
		// amountOutMin := big.NewInt(0)
		var tx *types.Transaction
		if path[0].String() == nativeCoin {
			tx, err = router.SwapExactETHForTokens(auth, amountOutMin, path, to, deadline)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			tx, err = router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, amountIn, amountOutMin, path, to, deadline)
			if err != nil {
				log.Fatal(err)
			}

		}

		// utils.AwaitToConfirmTx(tx)
		log.Printf("Time to process before sending : %v", time.Now().Sub(t0))

		bind.WaitMined(ctx, client, tx)
		receipt, err := client.TransactionReceipt(ctx, tx.Hash())
		if err != nil {
			log.Fatal("not founded", err)
		}
		fmt.Printf("Transaction status: %v\n", receipt.Status)
		fmt.Printf("Transaction receipt: %v\n", receipt.TxHash)

		fmt.Println("Do you want to buy more ? (y/n)")
		var answer string
		fmt.Scanln(&answer)
		if answer == "n" {
			buying = false
		}

	}
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))

}
func QuerryPair(pairAddress string) listing.PairTokenAdvanced {
	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://localhost:27017"))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	waitingForLiqCollection := clientM.Database("mydb").Collection("PairCreatedV2")
	var pair listing.PairTokenAdvanced
	filter := bson.D{{"pairaddress", pairAddress}}
	err = waitingForLiqCollection.FindOne(ctxM, filter).Decode(&pair)
	if err != nil {
		log.Printf("error finding pair: %s", err.Error())
		return listing.PairTokenAdvanced{}
	}
	return pair
}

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

func BuildPath(pair listing.PairTokenAdvanced) []common.Address {
	path := []common.Address{common.HexToAddress(pair.TokenIn.Address), common.HexToAddress(pair.TokenOut.Address)}
	return path
}

func CreateAuth(client *ethclient.Client, path []common.Address, nativeCoin string, chainID *big.Int) *bind.TransactOpts {
	auth, err := bind.NewKeyedTransactorWithChainID(commonF.GetUserInfo().PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	if path[0].String() == nativeCoin {
		// ask for eth value to send
		fmt.Println("How much ETH do you want to send?")
		var ethValue float64
		fmt.Scanln(&ethValue)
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

func GetAmountOutMin(pair listing.PairTokenAdvanced, value *big.Int) *big.Int {
	path := BuildPath(pair)
	client, _ := QuerryClient(pair)

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pair.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}

	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out: ", err.Error())
	}

	// reduce 10% to amountOutMin *big.Int
	amountOutMin := new(big.Int).Div(new(big.Int).Mul(amounts[1], big.NewInt(90)), big.NewInt(100))

	return amountOutMin

}
