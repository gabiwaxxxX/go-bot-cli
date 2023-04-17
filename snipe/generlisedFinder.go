package snipe

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Pair"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func QuerryPairS(pairAddress, pairType string) SnipeStructure {
	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://localhost:27016"))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	waitingForLiqCollection := clientM.Database("mydb").Collection("PairCreatedV2")
	var pair listing.PairTokenAdvanced
	var snipe SnipeStructure
	filter := bson.D{{"pairaddress", pairAddress}}
	err = waitingForLiqCollection.FindOne(ctxM, filter).Decode(&pair)
	if err != nil {
		log.Printf("error finding pair: %s", err.Error())
		pairFounded := FindYourLPOnChain(pairAddress, pairType)
		if pairFounded.PairAddress != "" {
			_, err := waitingForLiqCollection.InsertOne(ctxM, pairFounded)
			if err != nil {
				log.Printf("error inserting pair: %s", err.Error())
			}
		}

		snipe.ChainName = pairFounded.ChainName
		snipe.RouterAddress = pairFounded.RouterAddress
		snipe.Tokens = []listing.Token{pairFounded.TokenIn, pairFounded.TokenOut}
		snipe.PairAddress = pairFounded.PairAddress
		if pairType == "V3" {
			snipe.FeeTier = pairFounded.FeeTier
		}
		return snipe
	}

	snipe.ChainName = pair.ChainName
	snipe.RouterAddress = pair.RouterAddress
	snipe.Tokens = []listing.Token{pair.TokenIn, pair.TokenOut}
	snipe.PairAddress = pair.PairAddress
	if pairType == "V3" {
		snipe.FeeTier = pair.FeeTier
	}
	return snipe

}

func FindYourLPOnChain(lpAddress, pairType string) listing.PairTokenAdvanced {
	var wg sync.WaitGroup
	// wg.Add(1)
	// t1 := time.Now()

	activeListingChainList := listing.GetActiveListingChainList()

	for _, chain := range activeListingChainList {
		// wg := wg
		gotPairs := getCodeAt(&wg, chain, lpAddress, pairType)
		if gotPairs.PairAddress != "" {
			return gotPairs
		}
	}

	return listing.PairTokenAdvanced{}

	// wg.Wait()
}

func getCodeAt(wg *sync.WaitGroup, chainName, lpAddress, pairType string) listing.PairTokenAdvanced {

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
		FindYourLPOnChain(lpAddress, pairType)
	}
	if len(CodeAt) > 0 {
		return QuerryFactoryOf(client, chainName, lpAddress, pairType)
		// defer wg.Done()

	}

	return listing.PairTokenAdvanced{}
}

func QuerryFactoryOf(client *ethclient.Client, chainName, lpAddress, pairType string) listing.PairTokenAdvanced {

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
	if pairType == "V3" {
		GetPoolInfo(lpAddress, chainName, factoryAddress.String(), token0Address.String(), token1Address.String())
	}
	return GetLpInfo(lpAddress, chainName, factoryAddress.String(), token0Address.String(), token1Address.String())

}

func GetPoolInfo(pairAddress, chainName, factoryAddress, token0Address, token1Address string) listing.PairTokenAdvanced {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://localhost:27016"))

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

	poolIChan := make(chan listing.PoolInfo, 1)
	go listing.ExtractPoolInfo(pairAddress, chainName, poolIChan)
	poolInfo := <-poolIChan
	FeeTier := poolInfo.Fee.String()
	newUnknowPair.FeeTier, _ = strconv.Atoi(FeeTier)
	if newUnknowPair.TokenOut.Address == poolInfo.Token0Address.String() {
		newUnknowPair.TokenOutReserve = big.NewFloat(0).SetInt(poolInfo.Reserve0)
		newUnknowPair.TokenInReserve = big.NewFloat(0).SetInt(poolInfo.Reserve1)
	} else {
		newUnknowPair.TokenOutReserve = big.NewFloat(0).SetInt(poolInfo.Reserve1)
		newUnknowPair.TokenInReserve = big.NewFloat(0).SetInt(poolInfo.Reserve0)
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

func GetLpInfo(pairAddress, chainName, factoryAddress, token0Address, token1Address string) listing.PairTokenAdvanced {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://localhost:27016"))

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
