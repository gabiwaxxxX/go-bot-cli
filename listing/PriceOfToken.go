package listing

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

type PriceOfToken struct {
	Price *big.Float
}

type StableCoin struct {
	ChainName string `json:"chainName"`
	Address   string `json:"address"`
}

func ExtractStableCoin(chainName string) (Token, error) {
	knownTokenList := GetAllKnownTokens(chainName)

	pathFile := "commonData/listing/data/stableCoin.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Printf("error opening file: %s", err.Error())
		return Token{}, err
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var stableCoin []StableCoin
	json.Unmarshal([]byte(byteValue), &stableCoin)
	var stableAddress string
	for i := 0; i < len(stableCoin); i++ {
		if stableCoin[i].ChainName == chainName {
			stableAddress = stableCoin[i].Address
		}
	}
	for i := 0; i < len(knownTokenList); i++ {
		// compare two strings
		if strings.EqualFold(knownTokenList[i].Address, stableAddress) {
			return knownTokenList[i], nil
		}
	}
	// error not found stable coin
	return Token{}, err

}

func GetPriceOfInTokenV2(pairToken PairTokenAdvanced, priceTokenInChan chan float64) {

	rpcURL, err := GetWSConnection(pairToken.ChainName)
	if err != nil {
		log.Printf("error getting wss: %s", err.Error())
		priceTokenInChan <- 0
		return
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Printf("error creating client: _ Getting Price of Token In %s", err.Error())
		priceTokenInChan <- 0
		return
	}

	stable, err := ExtractStableCoin(pairToken.ChainName)
	if err != nil {
		log.Printf("error getting stable coin: %s", err.Error())
		priceTokenInChan <- 0
		return
	}
	if pairToken.TokenIn.Address == stable.Address {
		priceTokenInChan <- 1
		return
	}

	routerContractInstance, err := UniswapV2Router.NewUniswapV2RouterCaller(common.HexToAddress(pairToken.RouterAddress), client)
	if err != nil {
		log.Printf("error connections to contract: %s", err.Error())
		priceTokenInChan <- 0
		return
	}

	tokenInAddress := common.HexToAddress(pairToken.TokenIn.Address)
	tokenOutAddress := common.HexToAddress(stable.Address)

	amountIn := big.NewInt(1000000000000000000) // 1 tokenIn
	amountOut, err := routerContractInstance.GetAmountsOut(nil, amountIn, []common.Address{tokenInAddress, tokenOutAddress})
	if err != nil {
		log.Println("amountIn ", amountIn)
		log.Println("[]common.Address{tokenInAddress, tokenOutAddress}", []common.Address{tokenInAddress, tokenOutAddress})
		// log.Fatalf("error getting price: %s", err.Error())
		amountOut = []*big.Int{big.NewInt(0), big.NewInt(0)}

	}

	// amountIn div by 10 ^ decimals
	amountIn = amountIn.Div(amountIn, big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairToken.TokenIn.Decimals)), nil))
	// amountOut div by 10 ^ decimals
	amountOut[1] = amountOut[1].Div(amountOut[1], big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(stable.Decimals)), nil))

	price := new(big.Float).Quo(new(big.Float).SetInt(amountOut[1]), new(big.Float).SetInt(amountIn))
	priceF, _ := price.Float64()
	priceTokenInChan <- priceF

}
