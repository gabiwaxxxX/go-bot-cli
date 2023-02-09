package snipe

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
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
		pairFounded := FindYourLPOnChain(pairAddress)
		if pairFounded.PairAddress != "" {
			_, err := waitingForLiqCollection.InsertOne(ctxM, pairFounded)
			if err != nil {
				log.Printf("error inserting pair: %s", err.Error())
			}
		}
		return pairFounded
	}

	return pair
}

func FindYourLPOnChain(lpAddress string) listing.PairTokenAdvanced {
	var wg sync.WaitGroup
	// wg.Add(1)
	// t1 := time.Now()

	activeListingChainList := listing.GetActiveListingChainList()

	for _, chain := range activeListingChainList {
		// wg := wg
		gotPairs := getCodeAt(&wg, chain, lpAddress)
		if gotPairs.PairAddress != "" {
			return gotPairs
		}
	}

	return listing.PairTokenAdvanced{}

	// wg.Wait()
}

func getCodeAt(wg *sync.WaitGroup, chainName, lpAddress string) listing.PairTokenAdvanced {

	rpcURL, err := listing.GetWSConnection(chainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}
	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Printf("error creating client Swap: %s", err.Error())
	}

	// test := curlPost(chain, lpAddress)
	// fmt.Println(test)

	CodeAt, err := client.CodeAt(context.Background(), common.HexToAddress(lpAddress), nil)

	if err != nil {
		fmt.Println("err: ", err)
		fmt.Println(err)
		// defer wg.Done()
		FindYourLPOnChain(lpAddress)
	}
	if len(CodeAt) > 0 {
		fmt.Println("Found LP on chain", chainName)
		return QuerryFactoryOf(client, chainName, lpAddress)
		// defer wg.Done()

	}

	return listing.PairTokenAdvanced{}
}

func QuerryFactoryOf(client *ethclient.Client, chainName, lpAddress string) listing.PairTokenAdvanced {

	log.Println("QuerryFactoryOf", chainName, lpAddress)

	lpContract, err := UniswapV2Pair.NewUniswapV2PairCaller(common.HexToAddress(lpAddress), client)
	if err != nil {
		fmt.Println(err)
	}

	factoryAddress, err := lpContract.Factory(nil)
	if err != nil {
		fmt.Println("err 1", err)

	}

	token0Address, err := lpContract.Token0(nil)
	if err != nil {
		fmt.Println("err 2", err)

	}

	token1Address, err := lpContract.Token1(nil)
	if err != nil {
		fmt.Println("err 3", err)

	}
	return GetLpInfo(lpAddress, chainName, factoryAddress.String(), token0Address.String(), token1Address.String())

}

func GetLpInfo(pairAddress, chainName, factoryAddress, token0Address, token1Address string) listing.PairTokenAdvanced {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://localhost:27017"))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}
	pairCreatedCollection := clientM.Database("mydb").Collection("PairCreatedV2")

	var newUnknowPair listing.PairTokenAdvanced
	newUnknowPair.FactoryAddress = factoryAddress
	newUnknowPair.RouterAddress = listing.GetRouterFromFactory(factoryAddress, chainName)

	newUnknowPair.PairAddress = pairAddress
	newUnknowPair.ChainName = chainName

	tokenIn, tokenToScan := listing.GetTokenToScan(chainName, token0Address, token1Address)
	newUnknowPair.TokenIn = tokenIn

	tokenOutChan := make(chan listing.Token, 1)
	if tokenToScan == "" {
		log.Println("Not founded token to scan")
		// pass

	} else {
		go listing.ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
		newUnknowPair.TokenOut = <-tokenOutChan
	}

	priceTokenInChan := make(chan float64, 1)
	go listing.GetPriceOfInTokenV2(newUnknowPair, priceTokenInChan)
	newUnknowPair.PriceTokenIn = <-priceTokenInChan

	pairIChan := make(chan listing.PairInfo, 1)
	go listing.ExtractPairInfo(pairAddress, chainName, pairIChan)
	pairInfo := <-pairIChan

	if newUnknowPair.TokenOut.Address == pairInfo.Token0Address.String() {
		newUnknowPair.TokenOutReserve = big.NewFloat(0).SetInt(pairInfo.Reserve0)
		newUnknowPair.TokenInReserve = big.NewFloat(0).SetInt(pairInfo.Reserve1)
	} else {
		newUnknowPair.TokenOutReserve = big.NewFloat(0).SetInt(pairInfo.Reserve1)
		newUnknowPair.TokenInReserve = big.NewFloat(0).SetInt(pairInfo.Reserve0)
	}

	if (newUnknowPair.TokenOutReserve.Cmp(big.NewFloat(0)) == 1) || (newUnknowPair.TokenInReserve.Cmp(big.NewFloat(0)) == 1) {
		if newUnknowPair.TokenIn.Decimals != 0 {
			toDivIn := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newUnknowPair.TokenIn.Decimals)), nil))
			newUnknowPair.TokenInReserve = big.NewFloat(0).Quo(newUnknowPair.TokenInReserve, toDivIn)
			newUnknowPair.ValueReserveIn, _ = big.NewFloat(0).Mul(newUnknowPair.TokenInReserve, big.NewFloat(newUnknowPair.PriceTokenIn)).Float64()
		}
		if newUnknowPair.TokenOut.Decimals != 0 {
			toDivOut := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newUnknowPair.TokenOut.Decimals)), nil))
			newUnknowPair.TokenOutReserve = big.NewFloat(0).Quo(newUnknowPair.TokenOutReserve, toDivOut)
		}
	}
	pairCreatedCollection.InsertOne(context.TODO(), newUnknowPair)

	return newUnknowPair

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

func BuildPathDir(pair listing.PairTokenAdvanced, direction string) []common.Address {
	if direction == "in" {
		return []common.Address{common.HexToAddress(pair.TokenIn.Address), common.HexToAddress(pair.TokenOut.Address)}
	} else {
		return []common.Address{common.HexToAddress(pair.TokenOut.Address), common.HexToAddress(pair.TokenIn.Address)}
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

func GetAmountOutMinDir(pair listing.PairTokenAdvanced, value *big.Int, tax int64, direction string) *big.Int {
	path := BuildPathDir(pair, direction)
	client, _ := QuerryClient(pair)
	defer client.Close()

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pair.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}
	// log.Printf("Getting amount out for 1 %s", value.String())
	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out 1: ", err.Error())
	}

	// reduce tax + 5% from amountOutMin

	amountOutMin := new(big.Int).Div(new(big.Int).Mul(amounts[1], big.NewInt(100-(tax+5))), big.NewInt(100))

	return amountOutMin

}

func CheckExpectedAmountOut(pair listing.PairTokenAdvanced, value *big.Int, direction string) *big.Int {
	path := BuildPathDir(pair, direction)
	client, _ := QuerryClient(pair)
	defer client.Close()

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pair.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}

	// log.Printf("Getting amount out for 2%s", value.String())
	// log.Printf("Path: %s", path)

	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out 2: ", err.Error())
	}

	// log.Printf("Expected amount out: %s", amounts[1].String())

	return amounts[1]

}

func AwaitToConfirmTxAndAmounts(tx *types.Transaction, client *ethclient.Client, pairInfo listing.PairTokenAdvanced, direction string) (*big.Int, *big.Int) {

	bind.WaitMined(context.Background(), client, tx)
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Println("not founded ", err)
		transaction, p, err := client.TransactionByHash(context.Background(), tx.Hash())
		if err != nil {
			log.Println("not founded ", err)
		}
		if p {
			AwaitToConfirmTxAndAmounts(transaction, client, pairInfo, direction)
		} else {
			receipt2, err := client.TransactionReceipt(context.Background(), transaction.Hash())
			if err != nil {
				log.Println("not founded ", err)
			}
			return GetAmountsFromReceipt(client, receipt2, pairInfo, direction)

		}
	}
	return GetAmountsFromReceipt(client, receipt, pairInfo, direction)

}

func GetAmountsFromReceipt(client *ethclient.Client, receipt *types.Receipt, pairInfo listing.PairTokenAdvanced, direction string) (*big.Int, *big.Int) {

	if receipt.Status == 1 {

		//gas usage * gas price
		gasUsed := big.NewInt(int64(receipt.GasUsed))
		tx, _, err := client.TransactionByHash(context.Background(), receipt.TxHash)
		if err != nil {
			log.Fatal("error getting transaction: ", err.Error())
		}
		gasPrice := tx.GasPrice()
		gasUsed.Mul(gasUsed, gasPrice)
		log.Printf("Gas used: %s", gasUsed.String())
		for _, logD := range receipt.Logs {
			if direction == "out" {
				nativeCoin := listing.GetNativeTokenForChain(pairInfo.ChainName)
				if logD.Address.String() == nativeCoin {
					// eventTransfer := erc20.Erc20Transfer{}
					_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(nativeCoin), client)
					if err != nil {
						log.Fatal("error creating erc20 filterer: ", err.Error())
					}
					eventTransfer, err := _Erc20.ParseTransfer(*logD)
					if err != nil {
						log.Printf("error parsing transfer event ... continue")
						continue
					}
					if eventTransfer.To.String() == "0x0000000000000000000000000000000000000000" {
						return eventTransfer.Value, gasUsed
					}

				}
			} else {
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
						return eventTransfer.Value, gasUsed
					}

				}
			}

		}
	} else {
		log.Println("Transaction has been rejected")
		log.Printf("Transaction receipt: %v\n", receipt.TxHash)
		log.Printf("Transaction logs: %v\n", receipt.Logs)

		return big.NewInt(0), big.NewInt(0)
	}
	return big.NewInt(0), big.NewInt(0)
}

func AwaitToConfirmTx(tx *types.Transaction, client *ethclient.Client) {

	bind.WaitMined(context.Background(), client, tx)
	log.Printf("Transaction has been mined", tx.Hash())
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	// var txT
	if err != nil {
		log.Printf("not founded", err)
		receipt = nil
		// txT,_, err = client.TransactionByHash(context.Background(), tx.Hash())
		// if err != nil {
		// 	log.Fatal("not founded", err)
		// }
	}

	if receipt.Status == 1 {
		log.Printf("Transaction has been mined")
		log.Printf("Transaction receipt: %v\n", receipt.TxHash)

	} else {
		log.Println("Transaction has been rejected")
		log.Printf("Transaction logs: %v\n", receipt.Logs)
	}
}

func ApproveSpenderToken(pairSpotted listing.PairTokenAdvanced) {

	log.Println("approving spender")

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

func ChekLiquidityForInToken(pairSpotted listing.PairTokenAdvanced) bool {

	client, _ := QuerryClient(pairSpotted)
	defer client.Close()

	// get the balance of the pairadress in the tokenIn
	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenIn.Address), client)
	if err != nil {
		log.Println("error creating erc20: ", err.Error())
		return false
	}

	balance, err := token.BalanceOf(nil, common.HexToAddress(pairSpotted.PairAddress))
	if err != nil {
		log.Println("error getting balance of pair: ", err.Error())
		return false
	}

	//need at least 0.5 tokenIn to create a pair
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(pairSpotted.TokenIn.Decimals)), nil)
	one = new(big.Int).Div(one, big.NewInt(4))
	return balance.Cmp(one) != 1

}

func GetUserAvailableFundsForSpecificToken(client *ethclient.Client, pairInfo listing.PairTokenAdvanced) float64 {
	token, err := erc20.NewErc20(common.HexToAddress(pairInfo.TokenIn.Address), client)
	if err != nil {
		log.Fatal(err)
	}
	balance, err := token.BalanceOf(nil, commonF.GetUserInfo().FromAddress)
	if err != nil {
		log.Fatal(err)
	}
	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfo.TokenIn.Decimals)), nil))).Float64()
	return floatAmount
}

func GetUserAvailableFundsForNativeToken(client *ethclient.Client, nativeCoin string) float64 {
	balance, err := client.BalanceAt(context.Background(), commonF.GetUserInfo().FromAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()
	return floatAmount
}

func TrackGains(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced, sellTax int64) {
	log.Println("tracking gains")
	go readInput(amounts, pairInfoToken)
	bigFloatPercentatge := new(big.Float).Quo(new(big.Float).SetInt(big.NewInt(sellTax)), new(big.Float).SetInt(big.NewInt(100)))

	for ok := true; ok; ok = true {
		if amounts.amountOut.bigAmount.Cmp(big.NewInt(0)) == 0 {
			log.Println("amount out is 0")
			break
		}
		if amounts.amountIn.floatAmount > 0 {
			expectedAmountOut := CheckExpectedAmountOut(pairInfoToken, amounts.amountOut.bigAmount, "out")
			// expectedAmountOut - sellTax %
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(sellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil)))
			// expectedAmountOutFloat - sellTax %
			// fmt.Println("expectedAmountOutFloat", expectedAmountOutFloat)
			expectedAmountOutFloat = new(big.Float).Sub(expectedAmountOutFloat, new(big.Float).Mul(expectedAmountOutFloat, bigFloatPercentatge))
			// fmt.Println("expectedAmountOutFloat - sellTax %", expectedAmountOutFloat)
			gain_not_string := new(big.Float).Mul(new(big.Float).Sub(new(big.Float).Quo(big.NewFloat(0).SetInt(expectedAmountOut), big.NewFloat(0).SetInt(amounts.amountIn.bigAmount)), big.NewFloat(1)), big.NewFloat(100))
			// log.Println(amounts.amountIn.floatAmount, "========>", expectedAmountOutFloat.String(), " ======  gains ", gainPercentage, "%")
			log.Printf("%.5f ========> %.5f ======  gains %.2f %%\n", amounts.amountIn.floatAmount, expectedAmountOutFloat, gain_not_string)

			// if gain_not_string.Cmp(big.NewFloat(10)) == 1 {
			// 	log.Println("gains are more than 10 %, selling half ... testing ")
			// 	SellToken(amounts, pairInfoToken, 50)
			// }
			if gain_not_string.Cmp(big.NewFloat(100)) == 1 {
				log.Println("gains are more than 100%, selling half")
				SellToken(amounts, pairInfoToken, 50)
			}
			if gain_not_string.Cmp(big.NewFloat(-98)) == -1 {
				isRugged := ChekLiquidityForInToken(pairInfoToken)
				if isRugged {
					log.Printf("Got rugged sorry sir ...")
					break
				}

			}
			time.Sleep(time.Second * 1)
		}
		if amounts.amountIn.floatAmount < 0 {
			realisedGains := -amounts.amountIn.floatAmount

			expectedAmountOut := CheckExpectedAmountOut(pairInfoToken, amounts.amountOut.bigAmount, "out")
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(sellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil)))
			expectedAmountOutFloat = new(big.Float).Sub(expectedAmountOutFloat, new(big.Float).Mul(expectedAmountOutFloat, bigFloatPercentatge))

			log.Printf("Realised gains : %.5f of %v \n", realisedGains, pairInfoToken.TokenIn.Symbol)
			log.Printf("Unrealised gains : %.5f ======  gains\n", expectedAmountOutFloat)
			time.Sleep(time.Second * 1)
		}

	}
}
func readInput(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced) {
	reader := bufio.NewReader(os.Stdin)
	for {
		input, _, err := reader.ReadLine()
		if err != nil {
			fmt.Printf("could not process input %v\n", input)
		}
		var amountIn float64
		if strings.Contains(string(input), "buy") {
			amountIn, _ = strconv.ParseFloat(strings.Split(string(input), " ")[1], 64)
			Buy(amounts, pairInfoToken, amountIn)
		}
		switch string(input) {
		case "sell":
			fmt.Println("selling your amount of tokens")
			SellToken(amounts, pairInfoToken, 100)
		// case "s":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		// case "S":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		case "half":
			fmt.Println("half your amount of tokens")
			SellToken(amounts, pairInfoToken, 50)

		}
	}
}

// func FindingOptimalIn(previousAmountIn, amountIn *big.Int, buyTax int64, concernedPair listing.PairTokenAdvanced, auth *bind.TransactOpts, path []common.Address, to common.Address, deadline *big.Int) *big.Int {
// 	// auth, amountIn, amountOutMin, path, to, deadline

// 	if previousAmountIn.Cmp(amountIn) == 1 {
// 		// check if amountIn is more than previousAmountIn - 10%
// 		prevAmountIn := new(big.Int).Sub(previousAmountIn, new(big.Int).Div(new(big.Int).Mul(previousAmountIn, big.NewInt(10)), big.NewInt(100)))
// 		if amountIn.Cmp(prevAmountIn) == 1 {
// 			return amountIn
// 		}
// 	}

// 	ctx := context.Background()
// 	client, _ := QuerryClient(concernedPair)
// 	defer client.Close()

// 	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

// 	abiRouter, err := abi.JSON(strings.NewReader(UniswapV2Router.UniswapV2RouterABI))
// 	if err != nil {
// 		log.Printf("could not parse abi %v", err)

// 	}

// 	// to := common.HexToAddress(concernedPair.RouterAddress)

// 	amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")
// 	// amountOutMin := big.NewInt(0)
// 	if path[0].String() == nativeCoin {
// 		value := amountIn
// 		method, err := abiRouter.MethodById(common.Hex2Bytes("b6f9de95"))
// 		if err != nil {
// 			log.Printf("could not parse method %v", err)
// 		}
// 		data, err := method.Inputs.Pack(amountOutMin, path, to, deadline)
// 		if err != nil {
// 			log.Printf("could not pack data %v", err)
// 		}

// 		estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
// 			From:  auth.From,
// 			To:    &to,
// 			Value: value,
// 			Data:  data,
// 		})
// 		if err != nil {
// 			log.Printf("could not estimate gas %v", err)
// 			newAmountIn := new(big.Int).Div(amountIn, big.NewInt(2))
// 			FindingOptimalIn(amountIn, newAmountIn, buyTax, concernedPair, auth, path, to, deadline)

// 		}
// 		log.Printf("estimated gas %v", estimatedGas)
// 		if previousAmountIn.Cmp(amountIn) == 0 {
// 			return amountIn
// 		} else {
// 			// amountIn = mean(amountIn, previousAmountIn)
// 			newAmountIn := new(big.Int).Div(new(big.Int).Add(amountIn, previousAmountIn), big.NewInt(2))
// 			// previousAmountIn = amountIn
// 			return FindingOptimalIn(amountIn, newAmountIn, buyTax, concernedPair, auth, path, to, deadline)
// 		}
// 	} else {
// 		method, err := abiRouter.MethodById(common.Hex2Bytes("5c11d795"))
// 		if err != nil {
// 			log.Printf("could not parse method %v", err)
// 		}
// 		data, err := method.Inputs.Pack(amountIn, amountOutMin, path, to, deadline)
// 		if err != nil {
// 			log.Printf("could not pack data %v", err)
// 		}

// 		estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
// 			From: auth.From,
// 			To:   &to,
// 			Data: data,
// 		})
// 		if err != nil {
// 			log.Printf("could not estimate gas %v", err)
// 			if previousAmountIn.Cmp(amountIn) == 0 {
// 				amountIn = new(big.Int).Div(amountIn, big.NewInt(2))
// 				FindingOptimalIn(previousAmountIn, amountIn, buyTax, concernedPair, auth, path, to, deadline)
// 			} else {
// 				newAmountIn := new(big.Int).Div(amountIn, big.NewInt(2))
// 				FindingOptimalIn(amountIn, newAmountIn, buyTax, concernedPair, auth, path, to, deadline)
// 			}
// 		}
// 		log.Printf("estimated gas %v", estimatedGas)
// 		if previousAmountIn.Cmp(amountIn) == 0 {
// 			return amountIn
// 		} else {
// 			// amountIn = mean(amountIn, previousAmountIn)
// 			newAmountIn := new(big.Int).Div(new(big.Int).Add(amountIn, previousAmountIn), big.NewInt(2))
// 			return FindingOptimalIn(previousAmountIn, newAmountIn, buyTax, concernedPair, auth, path, to, deadline)
// 		}

// 	}

// }

func FindingOptimalIn(amountIn *big.Int, buyTax int64, concernedPair listing.PairTokenAdvanced, auth *bind.TransactOpts, path []common.Address, to common.Address, deadline *big.Int) *big.Int {
	ctx := context.Background()
	client, _ := QuerryClient(concernedPair)
	defer client.Close()

	abiRouter, err := abi.JSON(strings.NewReader(UniswapV2Router.UniswapV2RouterABI))
	if err != nil {
		log.Printf("could not parse abi %v", err)
	}

	method1, err := abiRouter.MethodById(common.Hex2Bytes("b6f9de95"))
	if err != nil {
		log.Printf("could not parse method %v", err)
	}
	method2, err := abiRouter.MethodById(common.Hex2Bytes("5c11d795"))
	if err != nil {
		log.Printf("could not parse method %v", err)
	}
	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	// Lower and upper bounds for binary search
	lowerBound := big.NewInt(0)
	upperBound := amountIn

	amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")

	if path[0].String() == nativeCoin {
		//test if the amountIn is enough to buy the token
		value := amountIn
		data, err := method1.Inputs.Pack(amountOutMin, path, to, deadline)
		if err != nil {
			log.Printf("could not pack data %v", err)
		}

		_, err = client.EstimateGas(ctx, ethereum.CallMsg{
			From:  auth.From,
			To:    &to,
			Value: value,
			Data:  data,
		})
		if err == nil {
			return amountIn
		}
		for lowerBound.Cmp(upperBound) < 0 {
			// Calculate the middle value of lowerBound and upperBound
			mid := new(big.Int).Add(lowerBound, upperBound)
			mid.Div(mid, big.NewInt(2))

			amountOutMin := GetAmountOutMinDir(concernedPair, mid, buyTax, "in")
			value := mid
			data, err := method1.Inputs.Pack(amountOutMin, path, to, deadline)
			if err != nil {
				log.Printf("could not pack data %v", err)
			}

			estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
				From:  auth.From,
				To:    &to,
				Value: value,
				Data:  data,
			})
			if err != nil {
				log.Printf("could not estimate gas %v", err)
				upperBound = mid
				continue
			}
			log.Printf("estimated gas %v", estimatedGas)
			lowerBound = mid
		}
	} else {

		//test if the amountIn is enough to buy the token
		data, err := method2.Inputs.Pack(amountIn, amountOutMin, path, to, deadline)
		if err != nil {
			log.Printf("could not pack data %v", err)
		}

		_, err = client.EstimateGas(ctx, ethereum.CallMsg{
			From: auth.From,
			To:   &to,
			Data: data,
		})
		if err == nil {
			return amountIn
		}
		for lowerBound.Cmp(upperBound) < 0 {
			// Calculate the middle value of lowerBound and upperBound
			mid := new(big.Int).Add(lowerBound, upperBound)
			mid.Div(mid, big.NewInt(2))

			amountOutMin := GetAmountOutMinDir(concernedPair, mid, buyTax, "in")
			data, err := method2.Inputs.Pack(mid, amountOutMin, path, to, deadline)

			if err != nil {
				log.Printf("could not pack data %v", err)
			}

			estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
				From: auth.From,
				To:   &to,
				Data: data,
			})
			if err != nil {
				log.Printf("could not estimate gas %v", err)
				upperBound = mid
				continue
			}
			log.Printf("estimated gas %v", estimatedGas)
			lowerBound = mid
		}

	}

	return lowerBound
}
