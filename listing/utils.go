package listing

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/gabiwaxxxX/bot-cli/manageListing"
)

type ChartInfo struct {
	Chart string `json:"chart"`
}

type Token struct {
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
	Supply   *big.Float
}

type PairTokenAdvanced struct {
	TokenIn         Token
	PriceTokenIn    float64
	TokenOut        Token
	PairAddress     string
	TokenInReserve  *big.Float
	TokenOutReserve *big.Float
	ValueReserveIn  float64
	FactoryAddress  string
	RouterAddress   string
	ChainName       string
	From            string
	FeeTier         int
}

type KnownTokenList struct {
	Tokens []Token `json:"tokens"`
}

// chainNameToID maps project chain names to EVM chain IDs for Uniswap-format token lists.
var chainNameToID = map[string]int64{
	"ETH":      1,
	"ARBITRUM": 42161,
	"BASE":     8453,
	"OPTIMISM": 10,
	"ZKSYNC":   324,
	"MATIC":    137,
	"AVAX":     43114,
	"BSC":      56,
	"FTM":      250,
	"HARMONY":  1666600000,
	"METIS":    1088,
	"MOONBEAM": 1284,
	"CANTO":    7700,
	"EVMOS":    9001,
	"SONIC":    146,
	"INK":      57073,
}

type uniswapRankingToken struct {
	Address     *string `json:"address"`
	Name        string  `json:"name"`
	Symbol      string  `json:"symbol"`
	Decimals    int     `json:"decimals"`
	ChainTokens []struct {
		ChainID  int64  `json:"chainId"`
		Address  string `json:"address"`
		Decimals int    `json:"decimals"`
	} `json:"chainTokens"`
}

type uniswapTokenList struct {
	TokenRankings struct {
		TotalValueLocked struct {
			Tokens []uniswapRankingToken `json:"tokens"`
		} `json:"TOTAL_VALUE_LOCKED"`
	} `json:"tokenRankings"`
}

func parseTokenFile(filePath, chainName string) []Token {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer file.Close()
	byteValue, _ := ioutil.ReadAll(file)

	var standard KnownTokenList
	json.Unmarshal(byteValue, &standard)
	if len(standard.Tokens) > 0 {
		return standard.Tokens
	}

	var uniswap uniswapTokenList
	json.Unmarshal(byteValue, &uniswap)
	rankingTokens := uniswap.TokenRankings.TotalValueLocked.Tokens
	if len(rankingTokens) == 0 {
		return nil
	}

	chainID, ok := chainNameToID[chainName]
	if !ok {
		return nil
	}

	const zeroAddr = "0x0000000000000000000000000000000000000000"
	var tokens []Token
	for _, rt := range rankingTokens {
		for _, ct := range rt.ChainTokens {
			if ct.ChainID == chainID && ct.Address != "" && ct.Address != zeroAddr {
				tokens = append(tokens, Token{
					Address:  ct.Address,
					Name:     rt.Name,
					Symbol:   rt.Symbol,
					Decimals: ct.Decimals,
				})
				break
			}
		}
	}
	return tokens
}

type WSConnection []struct {
	ChainName string   `json:"chainName"`
	RPCUrls   []string `json:"rpcUrls"`
}

type BlockExplorer struct {
	Address string `json:"address"`
	Token   string `json:"token"`
	Code    string `json:"code"`
	Txs     string `json:"txs"`
}

type ChainToNative []struct {
	ChainName  string `json:"chainName"`
	NativeCoin string `json:"nativeCoin"`
}

func GetAllKnownTokens(chainName string) []Token {
	pathFolder := "./commonData/listing/data/" + chainName + "/token.list/"
	files, err := ioutil.ReadDir(pathFolder)
	if err != nil {
		log.Fatal("error reading folder: ", err.Error())
	}
	var tokenList []Token
	for _, f := range files {
		tokenList = append(tokenList, parseTokenFile(pathFolder+f.Name(), chainName)...)
	}
	return tokenList
}

func GetUniqueToken(chainName, tokenName string) string {
	for _, token := range GetAllKnownTokens(chainName) {
		if strings.ToLower(token.Symbol) == strings.ToLower(tokenName) {
			return token.Address
		}
	}
	return ""
}

func GetNativeTokenForChain(chainName string) string {
	//open json file
	pathFile := "./commonData/listing/data/" + "/ChainToNative.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var chainToNative ChainToNative
	json.Unmarshal([]byte(byteValue), &chainToNative)
	for i := 0; i < len(chainToNative); i++ {
		if chainToNative[i].ChainName == chainName {
			return chainToNative[i].NativeCoin
		}
	}

	return ""

}

func GetActiveListingChainList() []string {
	//open json file
	pathFile := "./commonData/listing/data/activeListing.txt"
	activeListing, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer activeListing.Close()
	scanner := bufio.NewScanner(activeListing)
	var activeListingChainList []string
	for scanner.Scan() {
		line := scanner.Text()
		activeListingChainList = append(activeListingChainList, line)
	}
	return activeListingChainList
}

func GetBannedAddress() []string {
	//open json file
	pathFile := "./commonData/listing/scammer.txt"
	bannedAddressFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer bannedAddressFile.Close()
	scanner := bufio.NewScanner(bannedAddressFile)
	var bannedAddress []string
	for scanner.Scan() {
		line := scanner.Text()
		bannedAddress = append(bannedAddress, line)
	}
	return bannedAddress
}

func GetWSConnection(chainName string) (string, error) {
	urls, err := GetAllWSConnections(chainName)
	if err != nil {
		return "", err
	}
	if len(urls) == 0 {
		return "", fmt.Errorf("no RPC URL found for chain %s", chainName)
	}
	return urls[0], nil
}

// GetAllWSConnections returns every configured RPC URL for the chain so
// callers can round-robin across providers instead of hammering a single one.
func GetAllWSConnections(chainName string) ([]string, error) {
	pathFile := "./commonData/listing/data/wsConnection.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		return nil, err
	}
	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)
	var wsConnection WSConnection
	if err := json.Unmarshal(byteValue, &wsConnection); err != nil {
		return nil, err
	}

	for i := 0; i < len(wsConnection); i++ {
		if wsConnection[i].ChainName == chainName {
			return wsConnection[i].RPCUrls, nil
		}
	}
	return nil, fmt.Errorf("no RPC entry for chain %s", chainName)
}

func GetDexFactoryAddressFromChain(chainName string) []struct {
	Factory string
	V3      bool
	V4      bool
} {
	//open json file
	pathFile := "./commonData/listing/data/" + chainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	//decode json file
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var dexData manageListing.DexData
	json.Unmarshal([]byte(byteValue), &dexData)

	var DexFactory []struct {
		Factory string
		V3      bool
		V4      bool
	}

	for i := 0; i < len(dexData); i++ {
		DexFactory = append(DexFactory, struct {
			Factory string
			V3      bool
			V4      bool
		}{
			Factory: dexData[i].Factory,
			V3:      dexData[i].V3,
			V4:      dexData[i].V4,
		})
	}

	return DexFactory

}

func ExctractFactoryV2V3V4(DexData []struct {
	Factory string
	V3      bool
	V4      bool
}) ([]string, []string, []string) {
	var factoryV2 []string
	var factoryV3 []string
	var factoryV4 []string
	for i := 0; i < len(DexData); i++ {
		if DexData[i].V3 {
			factoryV3 = append(factoryV3, DexData[i].Factory)
		}
		if DexData[i].V4 {
			factoryV4 = append(factoryV4, DexData[i].Factory)
		} else {
			factoryV2 = append(factoryV2, DexData[i].Factory)
		}
	}

	return factoryV2, factoryV3, factoryV4
}

type Links struct {
	SwapLink  string
	Chart     string
	TokenInfo string
}

func GetSwapLinkChartAndInfo(pairToken PairTokenAdvanced) Links {

	// get swap link
	swapLink := GetSwapLink(pairToken)
	// get swap chart
	swapChart := GetSwapChart(pairToken)
	// get swap info
	swapInfo := GetSwapInfo(pairToken)
	// get swap volume
	return Links{swapLink, swapChart, swapInfo}
}

func GetSwapLink(pairToken PairTokenAdvanced) string {

	pathFile := "./commonData/listing/data/" + pairToken.ChainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)

	var dexData manageListing.DexData
	json.Unmarshal([]byte(byteValue), &dexData)
	for i := 0; i < len(dexData); i++ {

		if strings.Compare(dexData[i].Factory, pairToken.FactoryAddress) == 0 {
			swapLink := strings.Replace(dexData[i].Amm, "0xinput", pairToken.TokenIn.Address, -1)
			swapLink = strings.Replace(swapLink, "0xoutput", pairToken.TokenOut.Address, -1)
			return swapLink
		}
	}
	return ""

}

func GetSwapChart(pairToken PairTokenAdvanced) string {

	pathFile := "./commonData/listing/data/" + pairToken.ChainName + "/dexScreener.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var chart ChartInfo
	json.Unmarshal([]byte(byteValue), &chart)
	chartLink := strings.Replace(chart.Chart, "0xpair", pairToken.PairAddress, -1)
	return chartLink
}

func GetSwapInfo(pairToken PairTokenAdvanced) string {
	pathFile := "./commonData/listing/data/" + pairToken.ChainName + "/blockExplorer.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var blockExplorer BlockExplorer
	json.Unmarshal([]byte(byteValue), &blockExplorer)
	tokenInfo := strings.Replace(blockExplorer.Address, "0x", pairToken.TokenOut.Address, -1)
	return tokenInfo
}

func GetRouterFromFactory(factory string, chainName string) string {

	pathFile := "./commonData/listing/data/" + chainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)

	var dexData manageListing.DexData
	json.Unmarshal([]byte(byteValue), &dexData)
	for i := 0; i < len(dexData); i++ {

		if strings.Compare(dexData[i].Factory, factory) == 0 {
			return dexData[i].Router
		}
	}
	return ""
}

func GetDexNameFromFactory(factory string, chainName string) string {

	pathFile := "./commonData/listing/data/" + chainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)

	var dexData manageListing.DexData
	json.Unmarshal([]byte(byteValue), &dexData)
	for i := 0; i < len(dexData); i++ {

		if strings.Compare(dexData[i].Factory, factory) == 0 {
			return dexData[i].Name
		}
	}
	return ""
}

func RemovePairTokenAdvanced(s []PairTokenAdvanced, e PairTokenAdvanced) []PairTokenAdvanced {
	for i, a := range s {
		if a == e {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}
