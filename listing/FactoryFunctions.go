package listing

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/fatih/color"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/PoolManager"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Factory"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Pair"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV3Factory"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func mongoURI() string {
	if uri := os.Getenv("MONGODB_URI"); uri != "" {
		return uri
	}
	return "mongodb://localhost:27017"
}

func NewLPListingTokenUniV2(chainName, wss, contractAddressString string, pairTokens chan PairTokenAdvanced, bannedAddy []string) {
	fmt.Println("1. START Waiting for Liq: V2", chainName, contractAddressString)

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI(mongoURI()))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}

	contractAddress := common.HexToAddress(contractAddressString)

	nativeCoinAddress := GetNativeTokenForChain(chainName)
	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		log.Printf("error creating client _ listing V2, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV2(chainName, wss, contractAddressString, pairTokens, bannedAddy)
		return
	}
	defer client.Close()

	filter, err := UniswapV2Factory.NewUniswapV2FactoryFilterer(contractAddress, client)
	if err != nil {
		log.Printf("error connections to contract, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV2(chainName, wss, contractAddressString, pairTokens, bannedAddy)
		return
	}

	pairCreated := make(chan *UniswapV2Factory.UniswapV2FactoryPairCreated)
	sub, err := filter.WatchPairCreated(nil, pairCreated, nil, nil)

	if err != nil {
		log.Printf("error subcribe to event, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV2(chainName, wss, contractAddressString, pairTokens, bannedAddy)
		return
	}
	defer sub.Unsubscribe()

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Printf("Can't get chain ID, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV2(chainName, wss, contractAddressString, pairTokens, bannedAddy)
		return
	}
	signer := types.NewLondonSigner(chainID)

	pairCreatedCollection := clientM.Database("mydb").Collection("PairCreatedV2")
	waitingForLiqCollection := clientM.Database("mydb").Collection("WaitingForLiq")
	fmt.Println("END Waiting for Liq: V2", chainName, contractAddressString)

	for {
		select {
		case t := <-pairCreated:
			t0 := time.Now()

			tx, p, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
			if err != nil {
				// log.Println("not founded ", err)
				if p {
					log.Println("Pending transaction")
				}
				time.Sleep(time.Second * 1)
				tx, p, err = client.TransactionByHash(context.Background(), t.Raw.TxHash)
				if p {
					log.Println("Pending transaction")
				}
				if err != nil {
					log.Println(t.Raw.TxHash, " err ", err)
					continue
				}
				log.Println("Founded after sleeping")

			}

			message, err := core.TransactionToMessage(tx, signer, nil)
			if err != nil {
				log.Fatalln("AsMessage ", err)
			}
			// Check if the address is in the banned list
			fromAddress := message.From.Hex()
			isBanned := false
			for _, banned := range bannedAddy {
				if banned == fromAddress {
					isBanned = true
					break
				}
			}

			// Check if the address matches the regex pattern
			matched, err := regexp.MatchString(`^0x4337[0-9a-fA-F]{36}$`, fromAddress)
			if err != nil {
				log.Printf("Error while matching regex: %v", err)
				continue
			}

			// Skip if the address is banned or does not match the pattern
			if isBanned || matched {
				// log.Printf("Skipping token as address %s is either banned or does not match the pattern\n", fromAddress)
				continue
			}
			// firstTxOfOwner := ScrapFirstTxOfOwnerWallet(chainName, message.From.Hex())
			// ScrapFirstTxOfOwnerWallet(chainName, message.From.Hex())
			nmbrOfTx, txsUniqueMethod := ScrapEtherscanOwnerWallet(chainName, message.From.Hex())
			hasRemovedLiq := false
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" || (key == "0x60a06040" && f == 2) {
					// log.Println("Remove Liquidity...")
					hasRemovedLiq = true
					break
				}
			}
			if hasRemovedLiq {
				continue
			}

			// ** RECOVER THE TOKEN TO SCAN
			token0String := t.Token0.String()
			token1String := t.Token1.String()

			var newPairSpotted PairTokenAdvanced
			newPairSpotted.FactoryAddress = contractAddressString
			newPairSpotted.RouterAddress = GetRouterFromFactory(contractAddressString, chainName)
			dexName := GetDexNameFromFactory(contractAddressString, chainName)

			newPairSpotted.PairAddress = t.Pair.String()
			newPairSpotted.ChainName = chainName

			tokenIn, tokenToScan := GetTokenToScan(chainName, token0String, token1String)
			newPairSpotted.TokenIn = tokenIn

			tokenOutChan := make(chan Token, 1)
			if tokenToScan == "" {
				log.Println("Not founded token to scan", token0String, token1String)
				// pass
				continue

			} else {
				go ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan
			}

			priceTokenInChan := make(chan float64, 1)
			go GetPriceOfInTokenV2(newPairSpotted, priceTokenInChan)
			newPairSpotted.PriceTokenIn = <-priceTokenInChan

			pairIChan := make(chan PairInfo, 1)
			go ExtractPairInfo(t.Pair.String(), chainName, pairIChan)
			pairInfo := <-pairIChan

			if newPairSpotted.TokenOut.Address == pairInfo.Token0Address.String() {
				newPairSpotted.TokenOutReserve = big.NewFloat(0).SetInt(pairInfo.Reserve0)
				newPairSpotted.TokenInReserve = big.NewFloat(0).SetInt(pairInfo.Reserve1)
			} else {
				newPairSpotted.TokenOutReserve = big.NewFloat(0).SetInt(pairInfo.Reserve1)
				newPairSpotted.TokenInReserve = big.NewFloat(0).SetInt(pairInfo.Reserve0)
			}

			if (newPairSpotted.TokenOutReserve.Cmp(big.NewFloat(0)) == 1) || (newPairSpotted.TokenInReserve.Cmp(big.NewFloat(0)) == 1) {
				if newPairSpotted.TokenIn.Decimals != 0 {
					toDivIn := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil))
					newPairSpotted.TokenInReserve = big.NewFloat(0).Quo(newPairSpotted.TokenInReserve, toDivIn)
					newPairSpotted.ValueReserveIn, _ = big.NewFloat(0).Mul(newPairSpotted.TokenInReserve, big.NewFloat(newPairSpotted.PriceTokenIn)).Float64()
				}
				if newPairSpotted.TokenOut.Decimals != 0 {
					toDivOut := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenOut.Decimals)), nil))
					newPairSpotted.TokenOutReserve = big.NewFloat(0).Quo(newPairSpotted.TokenOutReserve, toDivOut)
				}
			}
			newPairSpotted.From = message.From.Hex()

			userBalanceFin := big.NewFloat(0)
			valueUserBalace := big.NewFloat(0)
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From.Hex(), newPairSpotted.TokenIn.Address, chainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && newPairSpotted.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil)
				// 4 digit after the comma
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
				valueUserBalace = big.NewFloat(0).Mul(userBalanceFin, big.NewFloat(newPairSpotted.PriceTokenIn))
			}
			t1 := time.Now()

			links := GetSwapLinkChartAndInfo(newPairSpotted)

			nameContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Name)
			symbolContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Symbol)
			if nameContainsEmojiBool || symbolContainsEmojiBool {
				// log.Printf(" %s contains emoji", newPairSpotted.TokenOut.Name)
				continue
			}

			if (newPairSpotted.TokenOutReserve.Cmp(big.NewFloat(0)) == 0) || (newPairSpotted.TokenInReserve.Cmp(big.NewFloat(0)) == 0) {
				log.Println("\n=======================" + chainName + "====" + dexName + "========================")
				log.Printf("From:            %v | %s => %.5f (%.2f $)|", message.From.Hex(), newPairSpotted.TokenIn.Symbol, userBalanceFin, valueUserBalace)
				log.Printf("Pair address:    %s", newPairSpotted.PairAddress)
				log.Printf("TokenIn:         %s", newPairSpotted.TokenIn.Symbol)
				log.Printf("TokenOut:        %s | %s | %v holders", newPairSpotted.TokenOut.Name, newPairSpotted.TokenOut.Symbol, ScrapNbrOfHolders(chainName, newPairSpotted.TokenOut.Address))

				log.Printf("TokenOut Info :  %s", links.TokenInfo)
				QuerrySmartContract(chainName, newPairSpotted.TokenOut.Address)
				color.Set(color.FgRed, color.Bold)
				log.Println("Waiting for liquidity to be added")
				color.Unset()
				pairTokens <- newPairSpotted
				waitingForLiqCollection.InsertOne(context.TODO(), newPairSpotted)

			} else {
				log.Println("\n=======================" + chainName + "====" + dexName + "========================")
				log.Printf("From:            %v | %s => %.5f (%.2f $)|", message.From.Hex(), newPairSpotted.TokenIn.Symbol, userBalanceFin, valueUserBalace)
				log.Printf("Pair address:    %s", newPairSpotted.PairAddress)
				log.Printf("TokenIn:         %s | %.5f (%.2f $)", newPairSpotted.TokenIn.Symbol, newPairSpotted.TokenInReserve, newPairSpotted.ValueReserveIn)
				log.Printf("TokenOut:        %s | %s | %.5f | %v holders", newPairSpotted.TokenOut.Name, newPairSpotted.TokenOut.Symbol, newPairSpotted.TokenOutReserve, ScrapNbrOfHolders(chainName, newPairSpotted.TokenOut.Address))
				log.Printf("TokenOut Info :  %s", links.TokenInfo)
				log.Printf("Swap :           %s", links.SwapLink)
				log.Printf("Chart :          %s", links.Chart)
				QuerrySmartContract(chainName, newPairSpotted.TokenOut.Address)

			}
			if tx.To() != nil {
				// liquidity := tx.To().String()
				color.Set(color.FgGreen, color.Bold)
				// log.Printf("ADD LIQUIDITY DETECTED ON Factory : %s\n", liquidity) // Factory used
				color.Unset()
			}
			pairCreatedCollection.InsertOne(context.TODO(), newPairSpotted)
			fmt.Println()
			fmt.Println("Tx done => ", nmbrOfTx)
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" {
					//print in red
					if key == "XNC" {
						log.Println("XNC")
					}
					color.Set(color.FgRed, color.Bold)
					fmt.Print("| ", key)
					color.Unset()
				} else {
					if f > 1 {
						fmt.Print("| ", key, " (", f, ")")
					} else {
						fmt.Print("| ", key)
					}
				}
			}
			fmt.Println()
			fmt.Println()
			log.Printf("Time to process: %v \n", t1.Sub(t0))
		}
	}
}

func NewLPListingTokenUniV3(chainName, wss, contractAddressString string, bannedAddy []string) {
	// watch PoolCreated event
	fmt.Println("1. START Waiting for Liq: V3", chainName, contractAddressString)

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI(mongoURI()))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}

	pairCreatedCollectionV3 := clientM.Database("mydb").Collection("PairCreatedV3")

	contractAddress := common.HexToAddress(contractAddressString)
	nativeCoinAddress := GetNativeTokenForChain(chainName)

	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		log.Printf("error creating client V3, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV3(chainName, wss, contractAddressString, bannedAddy)
		return
	}

	defer client.Close()

	filter, err := UniswapV3Factory.NewUniswapV3FactoryFilterer(contractAddress, client)
	if err != nil {
		log.Printf("error connections to contract V3, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV3(chainName, wss, contractAddressString, bannedAddy)
		return
	}
	poolCreated := make(chan *UniswapV3Factory.UniswapV3FactoryPoolCreated)
	sub, err := filter.WatchPoolCreated(nil, poolCreated, nil, nil, nil)
	if err != nil {
		log.Printf("error subcribe to event V3, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV3(chainName, wss, contractAddressString, bannedAddy)
		return
	}
	defer sub.Unsubscribe()

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal("NetworkID ", err)
	}
	signer := types.NewLondonSigner(chainID)
	fmt.Println("END Waiting for Liq: V3", chainName, contractAddressString)

	for {
		select {
		case err := <-sub.Err():
			if err == nil {
				return
			}
			log.Printf("error in sub V3 : %s", err.Error())
			NewLPListingTokenUniV3(chainName, wss, contractAddressString, bannedAddy)
			return

		case t := <-poolCreated:
			t0 := time.Now()

			tx, p, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
			if err != nil {
				if p {
					log.Println("Pending transaction")
				}
				time.Sleep(time.Second * 1)
				tx, p, err = client.TransactionByHash(context.Background(), t.Raw.TxHash)
				if p {
					log.Println("Pending transaction")
				}
				if err != nil {
					log.Println(t.Raw.TxHash, " err ", err)
					continue
				}
				log.Println("Founded after sleeping")
			}
			// log.Printf("TX Hash: %s\n", tx.Hash().Hex())
			// log.Printf("Pending?: %v\n", isPending)
			// log.Printf("ChainId: %v\n", tx.ChainId()) // 1

			message, err := core.TransactionToMessage(tx, signer, nil)
			if err != nil {
				log.Fatalln("AsMessage ", err)
			}
			// Check if the address is in the banned list
			fromAddress := message.From.Hex()
			isBanned := false
			for _, banned := range bannedAddy {
				if banned == fromAddress {
					isBanned = true
					break
				}
			}

			// Check if the address matches the regex pattern
			matched, err := regexp.MatchString(`^0x4337[0-9a-fA-F]{36}$`, fromAddress)
			if err != nil {
				log.Printf("Error while matching regex: %v", err)
				continue
			}

			// Skip if the address is banned or does not match the pattern
			if isBanned || matched {
				// log.Printf("Skipping token as address %s is either banned or does not match the pattern\n", fromAddress)
				continue
			}
			// ScrapFirstTxOfOwnerWallet(chainName, message.From.Hex())
			nmbrOfTx, txsUniqueMethod := ScrapEtherscanOwnerWallet(chainName, message.From.Hex())
			fmt.Println()

			hasRemovedLiq := false
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" || (key == "0x60a06040" && f == 2) {
					// log.Println("Remove Liquidity...")
					hasRemovedLiq = true
					break
				}
			}
			if hasRemovedLiq {
				continue
			}
			// ** RECOVER THE TOKEN TO SCAN

			var newPairSpotted PairTokenAdvanced
			dexName := GetDexNameFromFactory(contractAddressString, chainName)

			tokenIn, tokenToScan := GetTokenToScan(chainName, t.Token0.String(), t.Token1.String())
			newPairSpotted.TokenIn = tokenIn
			FeeTierS := t.Fee.String()
			newPairSpotted.FeeTier, _ = strconv.Atoi(FeeTierS)

			tokenOutChan := make(chan Token, 1)

			if tokenToScan == "" {
				log.Println("Not founded token to scan", t.Token0.String(), t.Token1.String())
				continue

			} else {
				go ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan

			}
			poolIChan := make(chan PoolInfo, 1)
			go ExtractPoolInfo(t.Pool.String(), chainName, poolIChan)
			poolInfo := <-poolIChan
			if newPairSpotted.TokenOut.Address == poolInfo.Token0Address.String() {
				newPairSpotted.TokenOutReserve = big.NewFloat(0).SetInt(poolInfo.Reserve0)
				newPairSpotted.TokenInReserve = big.NewFloat(0).SetInt(poolInfo.Reserve1)
			} else {
				newPairSpotted.TokenOutReserve = big.NewFloat(0).SetInt(poolInfo.Reserve1)
				newPairSpotted.TokenInReserve = big.NewFloat(0).SetInt(poolInfo.Reserve0)
			}

			if (newPairSpotted.TokenOutReserve.Cmp(big.NewFloat(0)) == 1) || (newPairSpotted.TokenInReserve.Cmp(big.NewFloat(0)) == 1) {
				if newPairSpotted.TokenIn.Decimals != 0 {
					toDivIn := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil))
					newPairSpotted.TokenInReserve = big.NewFloat(0).Quo(newPairSpotted.TokenInReserve, toDivIn)
				}
				if newPairSpotted.TokenOut.Decimals != 0 {
					toDivOut := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenOut.Decimals)), nil))
					newPairSpotted.TokenOutReserve = big.NewFloat(0).Quo(newPairSpotted.TokenOutReserve, toDivOut)
				}
			}

			newPairSpotted.FactoryAddress = contractAddressString
			newPairSpotted.RouterAddress = GetRouterFromFactory(contractAddressString, chainName)

			newPairSpotted.PairAddress = t.Pool.String()
			newPairSpotted.ChainName = chainName
			userBalanceFin := big.NewFloat(0)
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From.Hex(), newPairSpotted.TokenIn.Address, chainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && newPairSpotted.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil)
				// 4 digit after the comma
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
			}
			t1 := time.Now()
			links := GetSwapLinkChartAndInfo(newPairSpotted)
			newPairSpotted.From = message.From.Hex()

			nameContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Name)
			symbolContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Symbol)
			if nameContainsEmojiBool || symbolContainsEmojiBool {
				// log.Printf(" %s contains emoji", newPairSpotted.TokenOut.Name)
				continue
			}

			log.Printf("Time to process: %v \n", t1.Sub(t0))
			log.Println("\n=======================" + chainName + "==V3========" + dexName + "================")
			if message.From.Hex() == "0x8da62A828b0D9f1B33F75652605e12ee4E5e4F06" {
				log.Printf("From:            %v | %s => %.5f |", "CLANKER BOT", newPairSpotted.TokenIn.Symbol, userBalanceFin)
			} else if message.From.Hex() == "0xDecAFC622524Ab744Ca76e12c89aD16db338b3B1" {
				log.Printf("From:            %v | %s => %.5f |", "Simulacrum AI", newPairSpotted.TokenIn.Symbol, userBalanceFin)
			} else {
				log.Printf("From:            %v | %s => %.5f |", message.From.Hex(), newPairSpotted.TokenIn.Symbol, userBalanceFin)
			}
			log.Printf("Pair address:    %s", newPairSpotted.PairAddress)
			log.Printf("TokenIn:         %s | %.5f", newPairSpotted.TokenIn.Symbol, newPairSpotted.TokenInReserve)
			log.Printf("TokenOut:        %s | %s | %.5f | %v holders", newPairSpotted.TokenOut.Name, newPairSpotted.TokenOut.Symbol, newPairSpotted.TokenOutReserve, ScrapNbrOfHolders(chainName, newPairSpotted.TokenOut.Address))

			log.Printf("TokenOut Info :  %s", links.TokenInfo)
			log.Printf("Swap :           %s", links.SwapLink)
			log.Printf("Chart :          %s", links.Chart)
			QuerrySmartContract(chainName, newPairSpotted.TokenOut.Address)
			fmt.Println()
			fmt.Println("Tx done => ", nmbrOfTx)
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" {
					//print in red
					if key == "XNC" {
						log.Println("XNC")
					}
					color.Set(color.FgRed, color.Bold)
					fmt.Print("| ", key)
					color.Unset()
				} else {
					if f > 1 {
						fmt.Print("| ", key, " (", f, ")")
					} else {
						fmt.Print("| ", key)
					}
				}
			}
			fmt.Println()
			fmt.Println()

			pairCreatedCollectionV3.InsertOne(context.TODO(), newPairSpotted)

			if tx.To() != nil {
				// liquidity := tx.To().String()
				color.Set(color.FgGreen, color.Bold)
				// log.Printf("ADD LIQUIDITY DETECTED ON Factory : %s\n", liquidity) // Factory used
				color.Unset()

			}

		}
	}

}

func NewLPListingTokenUniV4(chainName, wss, contractAddressString string, bannedAddy []string) {
	// Watch PoolCreated event
	fmt.Println("1. START Waiting for Liq: V4", chainName, contractAddressString)

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI(mongoURI()))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}

	pairCreatedCollectionV4 := clientM.Database("mydb").Collection("PairCreatedV4")

	contractAddress := common.HexToAddress(contractAddressString)
	// log.Println("contractAddress ", contractAddress)
	nativeCoinAddress := GetNativeTokenForChain(chainName)

	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		log.Printf("error creating client V4, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV4(chainName, wss, contractAddressString, bannedAddy)
		return
	}

	defer client.Close()

	filter, err := PoolManager.NewPoolManagerFilterer(contractAddress, client)
	if err != nil {
		log.Printf("error connecting to contract V4, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV4(chainName, wss, contractAddressString, bannedAddy)
		return
	}

	poolCreated := make(chan *PoolManager.PoolManagerInitialize)
	sub, err := filter.WatchInitialize(nil, poolCreated, nil, nil, nil)
	if err != nil {
		log.Printf("error subscribing to event V4, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		NewLPListingTokenUniV4(chainName, wss, contractAddressString, bannedAddy)
		return
	}
	defer sub.Unsubscribe()

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal("NetworkID ", err)
	}
	signer := types.NewLondonSigner(chainID)
	fmt.Println("END Waiting for Liq: V4", chainName, contractAddressString)

	for {
		select {
		case t := <-poolCreated:
			// log.Printf("PoolCreated event detected: %s\n", t.Id)
			t0 := time.Now()

			tx, p, err := client.TransactionByHash(context.Background(), t.Raw.TxHash)
			if err != nil {
				if p {
					log.Println("Pending transaction")
				}
				time.Sleep(time.Second * 1)
				tx, p, err = client.TransactionByHash(context.Background(), t.Raw.TxHash)
				if p {
					log.Println("Pending transaction")
				}
				if err != nil {
					log.Println(t.Raw.TxHash, " err ", err)
					continue
				}
				log.Println("Found after sleeping")
			}

			message, err := core.TransactionToMessage(tx, signer, nil)
			if err != nil {
				log.Fatalln("AsMessage ", err)
			}

			// Check if the address is in the banned list
			fromAddress := message.From.Hex()
			isBanned := false
			for _, banned := range bannedAddy {
				if banned == fromAddress {
					isBanned = true
					break
				}
			}

			// Check if the address matches the regex pattern
			matched, err := regexp.MatchString(`^0x4337[0-9a-fA-F]{36}$`, fromAddress)
			if err != nil {
				log.Printf("Error while matching regex: %v", err)
				continue
			}

			// Skip if the address is banned or does not match the pattern
			if isBanned || matched {
				continue
			}

			nmbrOfTx, txsUniqueMethod := ScrapEtherscanOwnerWallet(chainName, message.From.Hex())
			fmt.Println()

			hasRemovedLiq := false
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" || (key == "0x60a06040" && f == 2) {
					hasRemovedLiq = true
					break
				}
			}
			if hasRemovedLiq {
				continue
			}

			var newPairSpotted PairTokenAdvanced
			dexName := GetDexNameFromFactory(contractAddressString, chainName)

			// Extract token information from the PoolCreated event
			tokenIn, tokenToScan := GetTokenToScan(chainName, t.Currency0.String(), t.Currency1.String())
			newPairSpotted.TokenIn = tokenIn

			tokenOutChan := make(chan Token, 1)
			if tokenToScan == "" {
				log.Println("Token to scan not found", t.Currency0.String(), t.Currency1.String())
				continue
			} else {
				go ExtractTokenInfo(tokenToScan, chainName, tokenOutChan)
				newPairSpotted.TokenOut = <-tokenOutChan
			}

			newPairSpotted.FactoryAddress = contractAddressString
			newPairSpotted.RouterAddress = GetRouterFromFactory(contractAddressString, chainName)
			newPairSpotted.PairAddress = hex.EncodeToString(t.Id[:]) // Use PoolId as the pair identifier
			newPairSpotted.ChainName = chainName

			userBalanceFin := big.NewFloat(0)
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From.Hex(), newPairSpotted.TokenIn.Address, chainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && newPairSpotted.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newPairSpotted.TokenIn.Decimals)), nil)
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
			}

			t1 := time.Now()
			links := GetSwapLinkChartAndInfo(newPairSpotted)
			newPairSpotted.From = message.From.Hex()

			nameContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Name)
			symbolContainsEmojiBool := containsEmoji(newPairSpotted.TokenOut.Symbol)
			if nameContainsEmojiBool || symbolContainsEmojiBool {
				continue
			}

			log.Printf("Time to process: %v\n", t1.Sub(t0))
			log.Println("\n=======================" + chainName + "==V4========" + dexName + "================")
			if message.From.Hex() == "0x8da62A828b0D9f1B33F75652605e12ee4E5e4F06" {
				log.Printf("From:            %v | %s => %.5f |", "CLANKER BOT", newPairSpotted.TokenIn.Symbol, userBalanceFin)
			} else if message.From.Hex() == "0xDecAFC622524Ab744Ca76e12c89aD16db338b3B1" {
				log.Printf("From:            %v | %s => %.5f |", "Simulacrum AI", newPairSpotted.TokenIn.Symbol, userBalanceFin)
			} else {
				log.Printf("From:            %v | %s => %.5f |", message.From.Hex(), newPairSpotted.TokenIn.Symbol, userBalanceFin)
			}
			log.Printf("Pair address:    %s", newPairSpotted.PairAddress)
			log.Printf("TokenIn:         %s", newPairSpotted.TokenIn.Symbol)
			log.Printf("TokenOut:        %s | %s | %v holders", newPairSpotted.TokenOut.Name, newPairSpotted.TokenOut.Symbol, ScrapNbrOfHolders(chainName, newPairSpotted.TokenOut.Address))
			log.Printf("TokenOut Info :  %s", links.TokenInfo)
			log.Printf("Swap :           %s", links.SwapLink)
			log.Printf("Chart :          %s", links.Chart)
			QuerrySmartContract(chainName, newPairSpotted.TokenOut.Address)
			fmt.Println()
			fmt.Println("Tx done => ", nmbrOfTx)
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" {
					color.Set(color.FgRed, color.Bold)
					fmt.Print("| ", key)
					color.Unset()
				} else {
					if f > 1 {
						fmt.Print("| ", key, " (", f, ")")
					} else {
						fmt.Print("| ", key)
					}
				}
			}
			fmt.Println()
			fmt.Println()

			pairCreatedCollectionV4.InsertOne(context.TODO(), newPairSpotted)

			if tx.To() != nil {
				color.Set(color.FgGreen, color.Bold)
				color.Unset()
			}

		case err := <-sub.Err():
			if err == nil {
				return
			}
			log.Printf("error in sub V4 : %s", err.Error())
			NewLPListingTokenUniV4(chainName, wss, contractAddressString, bannedAddy)
			return
		}
	}
}

func WaitingForLiquidityAdded(pairTokens chan PairTokenAdvanced) {
	for {
		// log.Println("Waiting for liquidity added")
		select {
		case pairToken := <-pairTokens:
			go WatchLiquidityAddedV2(pairToken)

		}
	}
}

func StartForOldPairs() {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI(mongoURI()))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}
	activeListingChainList := GetActiveListingChainList()

	waitingForLiqCollection := clientM.Database("mydb").Collection("WaitingForLiq")

	cursor, err := waitingForLiqCollection.Find(context.TODO(), bson.D{})

	var results []PairTokenAdvanced
	if err = cursor.All(context.TODO(), &results); err != nil {
		log.Fatal("Error on decoding the document", err)
	}

	for _, result := range results {
		if !commonF.ContainsString(activeListingChainList, result.ChainName) {
			// Delete from results array
			// log.Println("Not watching chain", result.ChainName)
			results = RemovePairTokenAdvanced(results, result)

		}
	}

	wg := sync.WaitGroup{}
	wg.Add(len(results))
	for _, result := range results {
		result := result
		go func() {
			defer wg.Done()

			isAdded := IsLiqAdded(result)
			if isAdded {
				log.Println("Liquidity added for pair : " + result.PairAddress)
				_, err = waitingForLiqCollection.DeleteOne(context.TODO(), bson.D{{"pairaddress", result.PairAddress}})
				log.Println("They putted liquidity in the token !", result.PairAddress)

			} else {
				go WatchLiquidityAddedV2(result)
			}
		}()
	}
	wg.Wait()
	log.Println(" FLUSHING DONE !")

}

func WatchLiquidityAddedV2(pairToken PairTokenAdvanced) {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI(mongoURI()))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}

	waitingForLiqCollection := clientM.Database("mydb").Collection("WaitingForLiq")

	contractAddress := common.HexToAddress(pairToken.PairAddress)
	nativeCoinAddress := GetNativeTokenForChain(pairToken.ChainName)

	ctx := context.Background()
	client, release, err := LeaseChainClient(pairToken.ChainName)
	if err != nil {
		log.Printf("error leasing client for %s, retrying: %s", pairToken.ChainName, err.Error())
		time.Sleep(5 * time.Second)
		WatchLiquidityAddedV2(pairToken)
		return
	}
	defer release()

	// Create a filter query
	filter, err := UniswapV2Pair.NewUniswapV2PairFilterer(contractAddress, client)
	if err != nil {
		log.Printf("error creating filter, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		WatchLiquidityAddedV2(pairToken)
		return
	}
	uniV2PairMint := make(chan *UniswapV2Pair.UniswapV2PairMint)

	sub, err := filter.WatchMint(&bind.WatchOpts{Context: ctx}, uniV2PairMint, nil)
	if err != nil {
		log.Printf("error creating sub, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		WatchLiquidityAddedV2(pairToken)
		return
	}
	defer sub.Unsubscribe()

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Printf("NetworkID error, retrying: %s", err.Error())
		time.Sleep(5 * time.Second)
		WatchLiquidityAddedV2(pairToken)
		return
	}
	signer := types.NewLondonSigner(chainID)

	for {
		select {
		case mint := <-uniV2PairMint:
			_, err = waitingForLiqCollection.DeleteOne(context.TODO(), bson.D{{"pairaddress", pairToken.PairAddress}})

			t0 := time.Now()

			tx, p, err := client.TransactionByHash(context.Background(), mint.Raw.TxHash)
			if err != nil {
				if p {
					log.Println("Pending transaction")
				}
				time.Sleep(time.Second * 1)
				tx, p, err = client.TransactionByHash(context.Background(), mint.Raw.TxHash)
				if p {
					log.Println("Pending transaction")
				}
				if err != nil {
					log.Println(mint.Raw.TxHash, " err ", err)
					continue
				}
				log.Println("Founded after sleeping")

			}
			message, err := core.TransactionToMessage(tx, signer, nil)
			if err != nil {
				log.Fatalln("AsMessage ", err)
			}
			dexName := GetDexNameFromFactory(pairToken.FactoryAddress, pairToken.ChainName)

			pairILChan := make(chan PairInfoL, 1)
			go ExtractPairInfoL(pairToken.PairAddress, pairToken.ChainName, pairILChan)
			pairInfoL := <-pairILChan

			if pairToken.TokenOut.Address == pairInfoL.Token0Address.String() {
				pairToken.TokenOutReserve = big.NewFloat(0).SetInt(mint.Amount0)
				pairToken.TokenInReserve = big.NewFloat(0).SetInt(mint.Amount1)
			} else {
				pairToken.TokenOutReserve = big.NewFloat(0).SetInt(mint.Amount1)
				pairToken.TokenInReserve = big.NewFloat(0).SetInt(mint.Amount0)
			}

			if (pairToken.TokenOutReserve.Cmp(big.NewFloat(0)) == 1) || (pairToken.TokenInReserve.Cmp(big.NewFloat(0)) == 1) {
				if pairToken.TokenIn.Decimals != 0 {
					toDivIn := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairToken.TokenIn.Decimals)), nil))
					pairToken.TokenInReserve = big.NewFloat(0).Quo(pairToken.TokenInReserve, toDivIn)
					pairToken.ValueReserveIn, _ = big.NewFloat(0).Mul(pairToken.TokenInReserve, big.NewFloat(pairToken.PriceTokenIn)).Float64()

				}
				if pairToken.TokenOut.Decimals != 0 {
					toDivOut := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairToken.TokenOut.Decimals)), nil))
					pairToken.TokenOutReserve = big.NewFloat(0).Quo(pairToken.TokenOutReserve, toDivOut)
				}
			}

			if (pairToken.TokenOut.Symbol == "unknown_symbol") || (pairToken.TokenOut.Name == "unknown_name") || (pairToken.TokenOut.Decimals == 0) || (pairToken.TokenOut.Supply.Cmp(big.NewFloat(0)) == 0) {
				tokenOutChan := make(chan Token, 1)
				ExtractTokenInfo(pairToken.TokenOut.Address, pairToken.ChainName, tokenOutChan)
				pairToken.TokenOut = <-tokenOutChan
			}

			userBalanceFin := big.NewFloat(0)
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From.Hex(), pairToken.TokenIn.Address, pairToken.ChainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && pairToken.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairToken.TokenIn.Decimals)), nil)
				// 4 digit after the comma
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
			}
			t1 := time.Now()

			nameContainsEmojiBool := containsEmoji(pairToken.TokenOut.Name)
			symbolContainsEmojiBool := containsEmoji(pairToken.TokenOut.Symbol)
			if nameContainsEmojiBool || symbolContainsEmojiBool {
				// log.Printf(" %s contains emoji", pairToken.TokenOut.Name)
				continue
			}
			links := GetSwapLinkChartAndInfo(pairToken)
			log.Println("\n=======================" + pairToken.ChainName + "======" + dexName + "======================")
			log.Printf("From:            %v | %s => %.5f |", message.From.Hex(), pairToken.TokenIn.Symbol, userBalanceFin)
			log.Printf("Pair address:    %s", pairToken.PairAddress)
			log.Printf("TokenIn:         %s | %.5f (%.2f $)", pairToken.TokenIn.Symbol, pairToken.TokenInReserve, pairToken.ValueReserveIn)
			log.Printf("TokenOut:        %s | %s | %.5f | %v holders", pairToken.TokenOut.Name, pairToken.TokenOut.Symbol, pairToken.TokenOutReserve, ScrapNbrOfHolders(pairToken.ChainName, pairToken.TokenOut.Address))
			log.Printf("TokenOut Info :  %s", links.TokenInfo)
			log.Printf("Swap :           %s", links.SwapLink)
			log.Printf("Chart :          %s", links.Chart)
			QuerrySmartContract(pairToken.ChainName, pairToken.TokenOut.Address)
			// log.Printf("Watch liq added v2 => BEFORE SCRAPING etherscan wallet")
			nmbrOfTx, txsUniqueMethod := ScrapEtherscanOwnerWallet(pairToken.ChainName, message.From.Hex())
			fmt.Println()
			fmt.Println("Tx done => ", nmbrOfTx)
			for key, f := range txsUniqueMethod {
				if key == "Remove Liquidity..." || key == "Remove Liquidity" || key == "XNC" {
					//print in red
					if key == "XNC" {
						log.Println("XNC")
					}
					color.Set(color.FgRed, color.Bold)
					fmt.Print("| ", key)
					color.Unset()
				} else {
					if f > 1 {
						fmt.Print("| ", key, " (", f, ")")
					} else {
						fmt.Print("| ", key)
					}
				}
			}
			fmt.Println()
			fmt.Println()
			log.Printf("Time to process: %v \n", t1.Sub(t0))
		case err := <-sub.Err():
			if err == nil {
				return
			}
			log.Printf("error in sub V2 add liquidity : %s", err.Error())
			InvalidateChainClient(pairToken.ChainName, client)
			time.Sleep(5 * time.Second)
			WatchLiquidityAddedV2(pairToken)
		}
		break
	}

}

func containsEmoji(input string) bool {
	// Regular expression to detect emojis
	emojiRegex := regexp.MustCompile(`[\x{1F300}-\x{1F6FF}\x{1F900}-\x{1F9FF}\x{2600}-\x{26FF}\x{2700}-\x{27BF}\x{1F680}-\x{1F6FF}\p{So}]`)
	return emojiRegex.MatchString(input)
}

func printStackTrace(err error) {
	if err != nil {
		// Capture the stack trace
		stackTrace := debug.Stack()

		// Get the file and line number where the error occurred
		_, file, line, _ := runtime.Caller(1)

		// Print the error and stack trace
		log.Printf("Error: %v\n", err)
		log.Printf("File: %s, Line: %d\n", file, line)
		log.Printf("Stack Trace:\n%s\n", stackTrace)
	}
}
