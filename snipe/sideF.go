package snipe

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Pair"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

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

func CreateAuthWithNative(client *ethclient.Client, path []common.Address, nativeCoin string, chainID *big.Int) *bind.TransactOpts {
	auth, err := bind.NewKeyedTransactorWithChainID(commonF.GetUserInfo().PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	if path[0].String() == nativeCoin {
		// ask for eth value to send
		availableFunds := GetUserAvailableFundsForNativeToken(client, nativeCoin)
		fmt.Printf("Available funds: %s\n", availableFunds)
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

func AwaitToConfirmTxAndAmounts(tx *types.Transaction, client *ethclient.Client, pairInfo listing.PairTokenAdvanced) *big.Int {

	bind.WaitMined(context.Background(), client, tx)
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Fatal("not founded", err)
	}

	if receipt.Status == 1 {
		log.Printf("Transaction has been mined")
		fmt.Printf("Transaction receipt: %v\n", receipt.TxHash)
		for _, logD := range receipt.Logs {
			if logD.Address.String() == pairInfo.TokenOut.Address {
				// eventTransfer := erc20.Erc20Transfer{}
				_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(pairInfo.TokenOut.Address), client)
				if err != nil {
					log.Fatal("error creating erc20 filterer: ", err.Error())
				}
				eventTransfer, err := _Erc20.ParseTransfer(*logD)
				if err != nil {
					log.Printf("error parsing transfer event ... continue")
					continue
				}
				if eventTransfer.To == commonF.GetUserInfo().FromAddress {
					return eventTransfer.Value
				}

			}
		}

	} else {
		fmt.Println("Transaction has been rejected")
		fmt.Printf("Transaction receipt: %v\n", receipt.TxHash)
		fmt.Printf("Transaction logs: %v\n", receipt.Logs)
		return big.NewInt(0)
	}
	return big.NewInt(0)
}

func AwaitToConfirmTx(tx *types.Transaction, client *ethclient.Client) {

	bind.WaitMined(context.Background(), client, tx)
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Fatal("not founded", err)
	}

	if receipt.Status == 1 {
		log.Printf("Transaction has been mined")
		fmt.Printf("Transaction receipt: %v\n", receipt.TxHash)

	} else {
		fmt.Println("Transaction has been rejected")
		fmt.Printf("Transaction logs: %v\n", receipt.Logs)
	}
}

func ApproveSpenderToken(pairSpotted listing.PairTokenAdvanced) {

	fmt.Println("approving spender")

	client, chainID := QuerryClient(pairSpotted)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenOut.Address), client)
	if err != nil {
		log.Fatal(err)
	}

	amount := HexToInt("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")

	auth := CreateAuth(client, chainID)

	tx, err := token.Approve(auth, common.HexToAddress(pairSpotted.RouterAddress), amount)
	if err != nil {
		log.Fatal(err)
	}

	AwaitToConfirmTx(tx, client)

}

func CheckIfApproveIsNeeded(pairSpotted listing.PairTokenAdvanced, amount *big.Int) bool {

	client, _ := QuerryClient(pairSpotted)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenOut.Address), client)
	if err != nil {
		log.Fatal(err)
	}

	allowance, err := token.Allowance(nil, commonF.GetUserInfo().FromAddress, common.HexToAddress(pairSpotted.RouterAddress))
	if err != nil {
		log.Fatal(err)
	}

	if allowance.Cmp(amount) == -1 {
		return true
	}
	return false
}

func CheckLiquidty(pairSpotted listing.PairTokenAdvanced) bool {

	client, _ := QuerryClient(pairSpotted)
	defer client.Close()

	pair, err := UniswapV2Pair.NewUniswapV2Pair(common.HexToAddress(pairSpotted.PairAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	reserves, err := pair.GetReserves(nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("reserves: ", reserves)

	if reserves.Reserve0.Cmp(big.NewInt(0)) == 0 || reserves.Reserve1.Cmp(big.NewInt(0)) == 0 {
		log.Println("pair is empty")
		return false
	}
	log.Println("pair is not empty")
	return true
}
