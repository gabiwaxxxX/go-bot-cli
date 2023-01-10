package listing

import (
	"log"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

func GetTokenToScan(chainName, token0, token1 string) string {
	knownTokenList := GetAllKnownTokens(chainName)
	for i := 0; i < len(knownTokenList); i++ {
		basePairTokenAddress := knownTokenList[i].Address
		if token0 == basePairTokenAddress {
			tokenToScan := token1
			log.Printf("New token :        %v", tokenToScan)
			log.Printf("Founded :        %v", knownTokenList[i].Name)
			return tokenToScan

		} else if token1 == basePairTokenAddress {
			tokenToScan := token0
			log.Printf("New token :        %v", tokenToScan)
			log.Printf("Founded :        %v", knownTokenList[i].Symbol)
			return tokenToScan

		}
	}
	return ""
}

func ExtractTokenInfo(address string, chainName string) Token {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal(err)
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: %s", err.Error())
	}
	defer client.Close()

	tokenAddress := common.HexToAddress(address)
	tokenERC20, err := erc20.NewErc20(tokenAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var tokenName string
	var tokenSymbol string
	var tokenDecimals uint8
	var totalSupply *big.Int
	wg := sync.WaitGroup{}
	wg.Add(4)
	go func() {
		defer wg.Done()
		tokenName, err = tokenERC20.Name(nil)
		if err != nil {
			log.Println("error getting token name: ")
			tokenName = "unknown_name"
		}
	}()

	go func() {
		defer wg.Done()
		tokenSymbol, err = tokenERC20.Symbol(nil)
		if err != nil {
			log.Println("error getting token symbol")
			tokenSymbol = "unknown_symbol"
		}
	}()

	go func() {
		defer wg.Done()
		tokenDecimals, err = tokenERC20.Decimals(nil)
		if err != nil {
			log.Println("error getting token decimals")
			tokenDecimals = 18
		}

	}()

	go func() {
		defer wg.Done()
		totalSupply, err = tokenERC20.TotalSupply(nil)
		if err != nil {
			log.Println("error getting token total supply")
			totalSupply = big.NewInt(0)
		}

	}()
	wg.Wait()

	token := Token{
		Address:  address,
		Name:     tokenName,
		Symbol:   tokenSymbol,
		Decimals: commonF.Uint8ToInt(tokenDecimals),
		Supply:   totalSupply,
	}
	log.Printf("Token info :        %v", token)
	return token

}
