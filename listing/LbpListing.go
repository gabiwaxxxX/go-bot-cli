package listing

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/fatih/color"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/CopperProxyV2"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// polygon, arbitrum and mainnet

type LBP struct {
	ChainName           string `json:"chainName"`
	ChainID             int    `json:"chainId"`
	BalacerURL          string `json:"balacerURL"`
	BalancerPoolAddress string `json:"balancerPoolAddress"`
	BalancerChart       string `json:"chart"`
}

func NewLBP(wss string, lpbInfo LBP) {

	ctxM, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientM, err := mongo.Connect(ctxM, options.Client().ApplyURI("mongodb://mongodb:27017"))

	defer func() {
		if err = clientM.Disconnect(ctxM); err != nil {
			panic(err)
		}
	}()

	if err := clientM.Ping(context.TODO(), nil); err != nil {
		log.Fatal("Error connecting to MongoDB", err)
	}

	contractAddress := common.HexToAddress(lpbInfo.BalancerPoolAddress)

	nativeCoinAddress := GetNativeTokenForChain(lpbInfo.ChainName)

	ctx := context.Background()
	client, err := commonF.GetClient(wss)
	if err != nil {
		log.Println(wss)
		log.Fatalf("error creating client _ LBP: %s", err.Error())
	}
	defer client.Close()

	filterInstance, err := CopperProxyV2.NewCopperProxyV2Filterer(contractAddress, client)
	if err != nil {
		log.Fatalf("error creating filterer _ LBP: %s", err.Error())
	}

	poolCreated := make(chan *CopperProxyV2.CopperProxyV2PoolCreated)
	sub, err := filterInstance.WatchPoolCreated(nil, poolCreated, nil)
	if err != nil {
		log.Println(lpbInfo.BalancerPoolAddress)
		log.Fatalf("error subcribe to event: %s", err.Error())
	}
	defer sub.Unsubscribe()

	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal("NetworkID ", err)
	}
	signer := types.NewLondonSigner(chainID)

	LpbCollection := clientM.Database("mydb").Collection("LPB")

	for {
		select {
		case err := <-sub.Err():
			log.Printf("error in subcription: %s", err.Error())
			NewLBP(wss, lpbInfo)
		case event := <-poolCreated:
			t0 := time.Now()

			tx, _, err := client.TransactionByHash(context.Background(), event.Raw.TxHash)
			if err != nil {
				log.Fatal("TxHash ", wss, " ", contractAddress, " ", err)
			}

			message, err := core.TransactionToMessage(tx, signer, nil)

			if err != nil {
				log.Fatalln("AsMessage ", err)
			}

			var newLPBSpotted PairTokenAdvanced
			newLPBSpotted.ChainName = lpbInfo.ChainName
			newLPBSpotted.FactoryAddress = lpbInfo.BalancerPoolAddress
			newLPBSpotted.PairAddress = event.Pool.String()

			tokenIn, tokenToScan := GetTokenToScan(lpbInfo.ChainName, event.Tokens[0].String(), event.Tokens[1].String())
			newLPBSpotted.TokenIn = tokenIn

			tokenOutChan := make(chan Token, 1)

			if tokenToScan == "" {
				log.Println("Not founded token to scan")
				continue

			} else {
				go ExtractTokenInfo(tokenToScan, lpbInfo.ChainName, tokenOutChan)
				newLPBSpotted.TokenOut = <-tokenOutChan
			}

			// get pool balance

			poolInitBalance := GetLPBPoolBalance(event.Raw.TxHash.String())

			if newLPBSpotted.TokenOut.Address == poolInitBalance.Tokens[0].String() {
				newLPBSpotted.TokenOutReserve = big.NewFloat(0).SetInt(poolInitBalance.Deltas[0])
				newLPBSpotted.TokenInReserve = big.NewFloat(0).SetInt(poolInitBalance.Deltas[1])
			} else {
				newLPBSpotted.TokenOutReserve = big.NewFloat(0).SetInt(poolInitBalance.Deltas[1])
				newLPBSpotted.TokenInReserve = big.NewFloat(0).SetInt(poolInitBalance.Deltas[0])
			}

			if (newLPBSpotted.TokenOutReserve.Cmp(big.NewFloat(0)) == 1) || (newLPBSpotted.TokenInReserve.Cmp(big.NewFloat(0)) == 1) {
				if newLPBSpotted.TokenIn.Decimals != 0 {
					toDivIn := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newLPBSpotted.TokenIn.Decimals)), nil))
					newLPBSpotted.TokenInReserve = big.NewFloat(0).Quo(newLPBSpotted.TokenInReserve, toDivIn)
					newLPBSpotted.ValueReserveIn, _ = big.NewFloat(0).Mul(newLPBSpotted.TokenInReserve, big.NewFloat(newLPBSpotted.PriceTokenIn)).Float64()
				}
				if newLPBSpotted.TokenOut.Decimals != 0 {
					toDivOut := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newLPBSpotted.TokenOut.Decimals)), nil))
					newLPBSpotted.TokenOutReserve = big.NewFloat(0).Quo(newLPBSpotted.TokenOutReserve, toDivOut)
				}
			}

			var userBalanceFin *big.Float
			var valueUserBalace *big.Float
			userBalace := GetTokenInBalanceOfUserInTokenIn(message.From.Hex(), newLPBSpotted.TokenIn.Address, lpbInfo.ChainName, nativeCoinAddress)
			if userBalace.Cmp(big.NewInt(0)) == 1 && newLPBSpotted.TokenIn.Decimals != 0 {
				toDivIn := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(newLPBSpotted.TokenIn.Decimals)), nil)
				userBalanceFin = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(userBalace), big.NewFloat(0).SetInt(toDivIn))
				valueUserBalace = big.NewFloat(0).Mul(userBalanceFin, big.NewFloat(newLPBSpotted.PriceTokenIn))
			}

			t1 := time.Now()

			// in yellow
			color.Set(color.BgHiYellow, color.Bold)

			log.Println("=================================NEW LPB SPOTTED===========" + lpbInfo.ChainName + "====================")
			log.Printf("From:            %v | %s => %.5f (%.2f $)|", message.From.Hex(), newLPBSpotted.TokenIn.Symbol, userBalanceFin, valueUserBalace)
			log.Println("Pool Address : ", newLPBSpotted.PairAddress)
			log.Println("Token In :", newLPBSpotted.TokenIn.Name, "(", newLPBSpotted.TokenIn.Symbol, ")")
			log.Println("Token Out :", newLPBSpotted.TokenOut.Name, "(", newLPBSpotted.TokenOut.Symbol, ")", "(", newLPBSpotted.TokenOut.Address, ")")
			log.Println("Token In Reserve :", newLPBSpotted.TokenInReserve)
			log.Println("Token Out Reserve :", newLPBSpotted.TokenOutReserve)
			log.Println("Chart :", lpbInfo.BalancerChart, newLPBSpotted.PairAddress)

			log.Printf("Time to process: %v", t1.Sub(t0))
			color.Unset()

			LpbCollection.InsertOne(context.TODO(), newLPBSpotted)

		}
	}

}

func ExtractLPBInfo() []LBP {

	pathFile := "commonData/listing/CopperLaunch.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Println(err)
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var lbpList []LBP
	json.Unmarshal(byteValue, &lbpList)

	return lbpList
}
