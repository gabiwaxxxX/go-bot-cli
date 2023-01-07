package listing

import (
	"bufio"
	"encoding/json"
	"io/ioutil"
	"log"
	"os"
)

type KnownTokenList struct {
	Tokens []struct {
		Address  string `json:"address"`
		Name     string `json:"name"`
		Symbol   string `json:"symbol"`
		Decimals int    `json:"decimals"`
	} `json:"tokens"`
}

type WSConnection []struct {
	ChainName string   `json:"chainName"`
	RPCUrls   []string `json:"rpcUrls"`
}

func GetAllKnownTokens() []struct {
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
} {

	//open json file
	pathFile := "./listing/data/ETH/tokenWL.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	//decode json file
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var knownTokenList KnownTokenList
	json.Unmarshal([]byte(byteValue), &knownTokenList)
	return knownTokenList.Tokens

}

func getTokenToScan(token0 string, token1 string) {
	knownTokenList := GetAllKnownTokens()
	for i := 0; i < len(knownTokenList); i++ {
		basePairTokenAddress := knownTokenList[i].Address
		if token0 == basePairTokenAddress {
			tokenToScan := token1
			log.Printf("New token :        %v", tokenToScan)
			log.Printf("Founded :        %v", knownTokenList[i].Name)
		} else if token1 == basePairTokenAddress {
			tokenToScan := token0
			log.Printf("New token :        %v", tokenToScan)
			log.Printf("Founded :        %v", knownTokenList[i].Symbol)

		}
	}
}

func GetActiveListingChainList() []string {
	//open json file
	pathFile := "./listing/data/activeListing.txt"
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

func GetWSConnection(chainName string) (string, error) {
	//open json file
	pathFile := "./listing/data/wsConnection.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	//decode json file
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var wsConnection WSConnection
	json.Unmarshal([]byte(byteValue), &wsConnection)

	for i := 0; i < len(wsConnection); i++ {
		if wsConnection[i].ChainName == chainName {
			return wsConnection[i].RPCUrls[0], nil
		}
	}
	// if not found return empty string and error "not found RPC"
	return "", err

}

func GetDexFactoryAddressFromChain(chainName string) []string {
	//open json file
	pathFile := "./listing/data/" + chainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	//decode json file
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var dexData DexData
	json.Unmarshal([]byte(byteValue), &dexData)

	var factoryAddress []string
	for i := 0; i < len(dexData); i++ {
		factoryAddress = append(factoryAddress, dexData[i].Factory)
	}
	return factoryAddress
}
