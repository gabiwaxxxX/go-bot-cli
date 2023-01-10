package listing

import (
	"context"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/fatih/color"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Factory"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

func NewLPListingTokenUniV2(chainName, wss, contractAddressString string) {

	contractAddress := common.HexToAddress(contractAddressString)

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
			log.Println("=======================" + chainName + "============================")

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
			log.Printf("From:            %v", message.From().Hex())
			// ** RECOVER THE TOKEN TO SCAN
			token0String := t.Token0.String()
			token1String := t.Token1.String()

			// log.Printf("Pair:        %s", t.Pair)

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

			newPairSpotted.RouterAddress = contractAddressString
			newPairSpotted.PairAddress = t.Pair.String()
			newPairSpotted.ChainName = chainName

			// make a presentation of the new Pair Spotted

			log.Printf("TokenIn:         %s", newPairSpotted.TokenIn.Name)
			log.Printf("TokenInAddress:  %s", newPairSpotted.TokenIn.Address)
			log.Printf("TokenOut:        %s", newPairSpotted.TokenOut.Name)
			log.Printf("TokenOutAddress: %s", newPairSpotted.TokenOut.Address)
			log.Printf("TokenInReserve:  %s", newPairSpotted.TokenInReserve)
			log.Printf("TokenOutReserve: %s", newPairSpotted.TokenOutReserve)
			log.Printf("Router:          %s", newPairSpotted.RouterAddress)
			log.Printf("Pair:            %s", newPairSpotted.PairAddress)
			log.Printf("Chain:           %s", newPairSpotted.ChainName)

			if tx.To() != nil {
				liquidity := tx.To().String()
				color.Set(color.FgGreen, color.Bold)
				log.Printf("ADD LIQUIDITY DETECTED ON ROUTER : %s\n", liquidity) // router used
				color.Unset()

			}

		}
	}

}

// func NewLPListingTokenUniV3(chainName, wss, contractAddressString string) {
// 	// watch PoolCreated event

// 	contractAddress := common.HexToAddress(contractAddressString)

// 	ctx := context.Background()
// 	client, err := commonF.GetClient(wss)
// 	if err != nil {
// 		log.Fatalf("error creating client: %s", err.Error())
// 	}

// 	defer client.Close()

// 	filter, err := UniswapV3Factory.NewUniswapV3FactoryFilterer(contractAddress, client)
// 	if err != nil {
// 		log.Fatalf("error connections to contract: %s", err.Error())
// 	}
// 	poolCreated := make(chan *UniswapV3Factory.UniswapV3FactoryPoolCreated)
// 	sub, err := filter.WatchPoolCreated(nil, poolCreated, nil, nil, nil)
// 	if err != nil {
// 		log.Fatalf("error subcribe to event: %s", err.Error())
// 	}

// 	chainID, err := client.NetworkID(ctx)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	signer := types.NewLondonSigner(chainID)

// 	for {
// 		select {
// 		case err := <-sub.Err():
// 			log.Fatalf(": %s", err.Error())
// 		case t := <-poolCreated:
// 			log.Println("=======================" + chainName + "== V3 ========================")

// 			tx, _, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
// 			if err != nil {
// 				log.Fatal("TxHash ", err)
// 			}
// 			// log.Printf("TX Hash: %s\n", tx.Hash().Hex())
// 			// log.Printf("Pending?: %v\n", isPending)
// 			// log.Printf("ChainId: %v\n", tx.ChainId()) // 1

// 			message, err := tx.AsMessage(signer, nil)
// 			if err != nil {
// 				log.Fatalln(err)
// 			}
// 			log.Printf("From:        %v\n", message.From().Hex())
// 			// ** RECOVER THE TOKEN TO SCAN

// 			log.Printf("Pool:        %s", t.Pool)

// 			tokenToScan := GetTokenToScan(chainName, t.Token0.String(), t.Token1.String())

// 			if tokenToScan == "" {
// 				log.Println("Not founded token to scan")
// 				go ExtractTokenInfo(t.Token0.String(), chainName)
// 				go ExtractTokenInfo(t.Token1.String(), chainName)

// 			} else {
// 				go ExtractTokenInfo(tokenToScan, chainName)
// 			}
// 			// go ExtractPairInfo(t.Pool.String(), chainName)

// 			if tx.To() != nil {
// 				liquidity := tx.To().String()
// 				color.Set(color.FgGreen, color.Bold)
// 				log.Printf("ADD LIQUIDITY DETECTED ON ROUTER : %s\n", liquidity) // router used
// 				color.Unset()

// 			}

// 		}
// 	}

// }
