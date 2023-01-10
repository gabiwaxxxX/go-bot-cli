package listing

import (
	"log"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Pair"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

type PairInfo struct {
	Token0Address common.Address
	Token1Address common.Address
	Reserve0      *big.Int
	Reserve1      *big.Int
}

// ExtractPairInfo extract pair info

func ExtractPairInfo(address, chainName string) PairInfo {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal(err)
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: %s", err.Error())
	}
	defer client.Close()
	pairAddress := common.HexToAddress(address)
	pair, err := UniswapV2Pair.NewUniswapV2Pair(pairAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var token0Address common.Address
	var token1Address common.Address
	var reserve0 *big.Int
	var reserve1 *big.Int
	wg := sync.WaitGroup{}
	wg.Add(3)
	go func() {
		defer wg.Done()
		token0Address, err = pair.Token0(nil)
		if err != nil {
			log.Println("error getting token0 from pair")
			token0Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		token1Address, err = pair.Token1(nil)
		if err != nil {
			log.Println("error getting token1 from pair ")
			token1Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		reserves, err := pair.GetReserves(nil)
		if err != nil {
			log.Println("error getting reserves from pair")
			reserve0 = big.NewInt(0)
			reserve1 = big.NewInt(0)
		} else {
			reserve0 = reserves.Reserve0
			reserve1 = reserves.Reserve1
		}

	}()
	wg.Wait()
	log.Printf("Token0Address: %v", token0Address)
	log.Printf("Token1Address: %v", token1Address)
	log.Printf("Reserve0: %v", reserve0)
	log.Printf("Reserve1: %v", reserve1)

	return PairInfo{
		Token0Address: token0Address,
		Token1Address: token1Address,
		Reserve0:      reserve0,
		Reserve1:      reserve1,
	}

}
