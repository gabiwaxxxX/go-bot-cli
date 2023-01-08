package listing

import (
	"log"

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
		log.Fatal(err)
	}

	name, err := tokenERC20.Name(nil)
	if err != nil {
		log.Fatal(err)
	}

	symbol, err := tokenERC20.Symbol(nil)
	if err != nil {
		log.Fatal(err)
	}

	decimals, err := tokenERC20.Decimals(nil)
	if err != nil {
		log.Fatal(err)
	}

	token := Token{
		Address:  address,
		Name:     name,
		Symbol:   symbol,
		Decimals: commonF.Uint8ToInt(decimals),
	}
	log.Printf("Token info :        %v", token)
	return token

}
