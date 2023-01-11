package listing

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/fatih/color"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Factory"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV3Factory"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

func NewLPListingTokenUniV2(chainName, wss, contractAddressString string) {

	contractAddress := common.HexToAddress(contractAddressString)

	nativeCoinAddress := GetNativeTokenForChain(chainName)

	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		fmt.Println(wss)
		log.Fatalf("error creating client: %s", err.Error())
	}
	defer client.Close()

	filter, err := UniswapV2Factory.NewUniswapV2FactoryFilterer(contractAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}

	pairCreated := make(chan *UniswapV2Factory.UniswapV2FactoryPairCreated)
	sub, err := filter.WatchPairCreated(nil, pairCreated, nil, nil)
	if err != nil {
		fmt.Println(contractAddressString)
		log.Fatalf("error subcribe to event: %s", err.Error())
	}

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal(err)
	}
	signer := types.NewLondonSigner(chainID)

	for {
		select {
		case err := <-sub.Err():
			log.Fatalf(": %s", err.Error())
		case t := <-pairCreated:
			t0 := time.Now()

			tx, _, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
			if err != nil {
				log.Fatal("TxHash ", err)
			}

			message, err := tx.AsMessage(signer, nil)
			if err != nil {
				log.Fatalln(err)
			}
			// ** RECOVER THE TOKEN TO SCAN
			token0String := t.Token0.String()
			token1String := t.Token1.String()

			var newPairSpotted PairTokenAdvanced

			tokenIn, tokenToScan := GetTokenToScan(chainName, token0String, token1String)
			newPairSpotted.TokenIn = tokenIn

			tokenOutChan := make(chan Token, 1)
			if tokenToScan == "" {
				log.Println("Not founded token to scan")

			} else {
				go ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan
			}

			pairIChan := make(chan PairInfo, 1)
			go ExtractPairInfo(t.Pair.String(), chainName, pairIChan)
			pairInfo := <-pairIChan

			if newPairSpotted.TokenOut.Address == pairInfo.Token0Address.String() {

				newPairSpotted.TokenOutReserve = pairInfo.Reserve0
				newPairSpotted.TokenInReserve = pairInfo.Reserve1
			} else {
				newPairSpotted.TokenOutReserve = pairInfo.Reserve1
				newPairSpotted.TokenInReserve = pairInfo.Reserve0
			}

			if (newPairSpotted.TokenOutReserve.Cmp(big.NewInt(0)) == 1) || (newPairSpotted.TokenInReserve.Cmp(big.NewInt(0)) == 1) {
				if newPairSpotted.TokenIn.Decimals != 0 {
					toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil)
					newPairSpotted.TokenInReserve = big.NewInt(0).Div(newPairSpotted.TokenInReserve, toDivIn)
				}
				if newPairSpotted.TokenOut.Decimals != 0 {
					toDivOut := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenOut.Decimals)), nil)
					newPairSpotted.TokenOutReserve = big.NewInt(0).Div(newPairSpotted.TokenOutReserve, toDivOut)
				}
			}

			newPairSpotted.RouterAddress = contractAddressString
			newPairSpotted.PairAddress = t.Pair.String()
			newPairSpotted.ChainName = chainName
			var userBalanceFin *big.Float
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From().Hex(), newPairSpotted.TokenIn.Address, chainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && newPairSpotted.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil)
				// 4 digit after the comma
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
			}
			t1 := time.Now()
			log.Printf("Time to process: %v", t1.Sub(t0))
			log.Println("=======================" + chainName + "============================")
			log.Printf("From:            %v | %s => %.5f |", message.From().Hex(), newPairSpotted.TokenIn.Symbol, userBalanceFin)
			log.Printf("Pair:            %s", newPairSpotted.PairAddress)
			log.Printf("TokenIn:         %s | %s | %s", newPairSpotted.TokenIn.Address, newPairSpotted.TokenIn.Symbol, newPairSpotted.TokenInReserve)
			log.Printf("TokenOut:        %s | %s | %s | %s", newPairSpotted.TokenOut.Address, newPairSpotted.TokenOut.Name, newPairSpotted.TokenOut.Symbol, newPairSpotted.TokenOutReserve)
			log.Printf("Router:          %s", newPairSpotted.RouterAddress)

			if tx.To() != nil {
				liquidity := tx.To().String()
				color.Set(color.FgGreen, color.Bold)
				log.Printf("ADD LIQUIDITY DETECTED ON ROUTER : %s\n", liquidity) // router used
				color.Unset()
			}
		}
	}

}

func NewLPListingTokenUniV3(chainName, wss, contractAddressString string) {
	// watch PoolCreated event

	contractAddress := common.HexToAddress(contractAddressString)

	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		log.Fatalf("error creating client: %s", err.Error())
	}

	defer client.Close()

	filter, err := UniswapV3Factory.NewUniswapV3FactoryFilterer(contractAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	poolCreated := make(chan *UniswapV3Factory.UniswapV3FactoryPoolCreated)
	sub, err := filter.WatchPoolCreated(nil, poolCreated, nil, nil, nil)
	if err != nil {
		log.Fatalf("error subcribe to event: %s", err.Error())
	}

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal(err)
	}
	signer := types.NewLondonSigner(chainID)

	for {
		select {
		case err := <-sub.Err():
			log.Fatalf(": %s", err.Error())
		case t := <-poolCreated:

			tx, _, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
			if err != nil {
				log.Fatal("TxHash ", err)
			}
			// log.Printf("TX Hash: %s\n", tx.Hash().Hex())
			// log.Printf("Pending?: %v\n", isPending)
			// log.Printf("ChainId: %v\n", tx.ChainId()) // 1

			message, err := tx.AsMessage(signer, nil)
			if err != nil {
				log.Fatalln(err)
			}
			log.Println("=======================" + chainName + "==V3========================")
			log.Printf("From:        %v\n", message.From().Hex())
			// ** RECOVER THE TOKEN TO SCAN

			log.Printf("Pool:        %s", t.Pool)

			var newPairSpotted PairTokenAdvanced

			tokenIn, tokenToScan := GetTokenToScan(chainName, t.Token0.String(), t.Token1.String())
			newPairSpotted.TokenIn = tokenIn

			tokenOutChan := make(chan Token, 1)

			if tokenToScan == "" {
				log.Println("Not founded token to scan")
				go ExtractTokenInfo(t.Token0.String(), chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan
				go ExtractTokenInfo(t.Token1.String(), chainName, tokenOutChan)
				newPairSpotted.TokenIn = <-tokenOutChan

			} else {
				go ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan

			}
			// go ExtractPairInfo(t.Pool.String(), chainName)

			if tx.To() != nil {
				liquidity := tx.To().String()
				color.Set(color.FgGreen, color.Bold)
				log.Printf("ADD LIQUIDITY DETECTED ON ROUTER : %s\n", liquidity) // router used
				color.Unset()

			}

		}
	}

}

func WaitingForLiquidityAdded(pairTokens chan []string, chainName string) {}
