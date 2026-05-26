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
		log.Printf("error creating client: _ extracting Token Info %s", err.Error())
		tokenInfo <- Token{}
		return
	}
	defer client.Close()

	tokenAddress := common.HexToAddress(address)

	tokenERC20, err := erc20.NewErc20(tokenAddress, client)
	if err != nil {
		log.Printf("error connections to contract: %s", err.Error())
		tokenInfo <- Token{}
		return
	}
	var tokenName string
	var tokenSymbol string
	var tokenDecimals uint8
	var totalSupplyInt *big.Int
	var totalSupply *big.Float
	wg := sync.WaitGroup{}
	wg.Add(4)
	go func() {
		defer wg.Done()
		tokenName, err = tokenERC20.Name(nil)
		if err != nil {
			log.Println("error getting token name: ", err, rpcURL, tokenAddress)
			tokenName = "unknown_name"
		}
	}()

	go func() {
		defer wg.Done()
		tokenSymbol, err = tokenERC20.Symbol(nil)
		if err != nil {
			log.Println("error getting token symbol", err, rpcURL, tokenAddress)
			tokenSymbol = "unknown_symbol"
		}
	}()

	go func() {
		defer wg.Done()
		tokenDecimals, err = tokenERC20.Decimals(nil)
		if err != nil {
			log.Println("error getting token decimals", err, rpcURL, tokenAddress)
			tokenDecimals = 0
		}

	}()

	go func() {
		defer wg.Done()
		totalSupplyInt, err = tokenERC20.TotalSupply(nil)
		if err != nil {
			log.Println("error getting token total supply", err, rpcURL, tokenAddress)
			totalSupplyInt = big.NewInt(0)
		}

	}()
	wg.Wait()

	toDivSupply := big.NewFloat(0).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(tokenDecimals)), nil))
	totalSupply = big.NewFloat(0).Quo(big.NewFloat(0).SetInt(totalSupplyInt), toDivSupply)

	token := Token{
		Address:  address,
		Name:     tokenName,
		Symbol:   tokenSymbol,
		Decimals: commonF.Uint8ToInt(tokenDecimals),
		Supply:   totalSupply,
	}
	tokenInfo <- token

}

func GetTokenInfos(client *ethclient.Client, chainName string, address string) Token {

	tokenAddress := common.HexToAddress(address)

	tokenERC20, err := erc20.NewErc20(tokenAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var tokenSymbol string
	var tokenDecimals uint8
	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		tokenSymbol, err = tokenERC20.Symbol(nil)
		if err != nil {
			log.Println("error getting token symbol symbol  Retry", err, tokenAddress)
			tokenSymbol, err = tokenERC20.Symbol(nil)
			if err != nil {
				tokenSymbol = "unknown_symbol"
			}
		}
	}()

	go func() {
		defer wg.Done()
		tokenDecimals, err = tokenERC20.Decimals(nil)
		if err != nil {
			log.Println("error getting token decimals Retry", err, tokenAddress)
			tokenDecimals, err = tokenERC20.Decimals(nil)
			if err != nil {
				tokenDecimals = 0
			}
		}

	}()

	wg.Wait()

	token := Token{
		Address:  address,
		Symbol:   tokenSymbol,
		Decimals: commonF.Uint8ToInt(tokenDecimals),
	}
	return token

}

func GetTokenInBalanceOfUserInTokenIn(userAddress, tokenIn, chainName, nativeCoin string) *big.Int {
	ctx := context.Background()
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal("error getting wss: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Printf("error creating client: _ Getting user balance %s", err.Error())
		return big.NewInt(0)
	}
	defer client.Close()

	if tokenIn == nativeCoin {
		balance, err := client.BalanceAt(ctx, common.HexToAddress(userAddress), nil)
		if err != nil {
			log.Println("error getting balance: ", err)
			return big.NewInt(0)
		}

		return balance
	} else {
		tokenAddress := common.HexToAddress(tokenIn)
		log.Println(tokenAddress)
		// if token in USDC => 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48 will retrun <nil> : why ?
		tokenERC20, err := erc20.NewErc20(tokenAddress, client)
		if err != nil {
			log.Println("error connecting to contract: ", err)
			return big.NewInt(0)
		}
		balance, err := tokenERC20.BalanceOf(nil, common.HexToAddress(userAddress))
		if err != nil {
			log.Println("error getting balance: ", err)
			return big.NewInt(0)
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
