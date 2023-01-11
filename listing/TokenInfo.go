package listing

import (
	"context"
	"log"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

func GetTokenToScan(chainName, token0, token1 string) (tokenIn Token, tokenOut string) {
	knownTokenList := GetAllKnownTokens(chainName)
	for i := 0; i < len(knownTokenList); i++ {
		basePairTokenAddress := knownTokenList[i].Address
		if token0 == basePairTokenAddress {
			tokenToScan := token1
			return knownTokenList[i], tokenToScan

		} else if token1 == basePairTokenAddress {
			tokenToScan := token0
			return knownTokenList[i], tokenToScan

		}
	}
	return Token{}, ""
}

func ExtractTokenInfo(address string, chainName string, tokenInfo chan Token) {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatalf("error getting wss: %s", err.Error())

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
			tokenDecimals = 0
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
	totalSupply = totalSupply.Div(totalSupply, big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(tokenDecimals)), nil))

	token := Token{
		Address:  address,
		Name:     tokenName,
		Symbol:   tokenSymbol,
		Decimals: commonF.Uint8ToInt(tokenDecimals),
		Supply:   totalSupply,
	}
	tokenInfo <- token

}

func GetTokenInBalanceOfUserInTokenIn(userAddress, tokenIn, chainName, nativeCoin string) *big.Int {
	ctx := context.Background()
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal(err)
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: %s", err.Error())
	}
	defer client.Close()

	if tokenIn == nativeCoin {
		balance, err := client.BalanceAt(ctx, common.HexToAddress(userAddress), nil)
		if err != nil {
			log.Fatalf("error creating balance: %s", err.Error())
		}

		return balance
	} else {
		tokenAddress := common.HexToAddress(tokenIn)
		log.Println(tokenAddress)
		tokenERC20, err := erc20.NewErc20(tokenAddress, client)
		if err != nil {
			log.Fatalf("error creating token: %s", err.Error())
		}
		userAddressHex := common.HexToAddress(userAddress)
		balance, err := tokenERC20.BalanceOf(nil, userAddressHex)
		if err != nil {
			log.Fatalf("error creating balance: %s", err.Error())
		}
		return balance
	}

}

func GetTokenBalanceOfPool(client *ethclient.Client, poolAddress, token common.Address) (*big.Int, error) {

	tokenERC20, err := erc20.NewErc20(token, client)
	if err != nil {
		return nil, err
	}

	balance, err := tokenERC20.BalanceOf(nil, poolAddress)
	if err != nil {
		return nil, err
	}
	return balance, nil

}
