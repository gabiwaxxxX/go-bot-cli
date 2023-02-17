package listing

import (
	"context"
	"log"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Pair"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV3Pool"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/Vault"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

type PairInfo struct {
	Token0Address common.Address
	Token1Address common.Address
	Reserve0      *big.Int
	Reserve1      *big.Int
}

type PairInfoL struct {
	Token0Address common.Address
	Token1Address common.Address
}

type PoolInfo struct {
	Token0Address common.Address
	Token1Address common.Address
	Reserve0      *big.Int
	Reserve1      *big.Int
	Fee           *big.Int
}

// ExtractPairInfo extract pair info

func ExtractPairInfo(address, chainName string, pairInfo chan PairInfo) {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: _ extracting Pair Info %s,%s,%s", address, rpcURL, err.Error())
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
			// log.Println("error getting token0 from pair", err, pairAddress)
			token0Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		token1Address, err = pair.Token1(nil)
		if err != nil {
			// log.Println("error getting token1 from pair ", err, pairAddress)
			token1Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		reserves, err := pair.GetReserves(nil)
		if err != nil {
			// log.Println("error getting reserves from pair", err, pairAddress)
			reserve0 = big.NewInt(0)
			reserve1 = big.NewInt(0)
		} else {
			reserve0 = reserves.Reserve0
			reserve1 = reserves.Reserve1
		}

	}()
	wg.Wait()

	pairI := PairInfo{
		Token0Address: token0Address,
		Token1Address: token1Address,
		Reserve0:      reserve0,
		Reserve1:      reserve1,
	}
	pairInfo <- pairI

}

func ExtractPairInfoL(address, chainName string, pairInfo chan PairInfoL) {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: _ extracting Pair L Info %s,%s,%s", address, rpcURL, err.Error())
	}
	defer client.Close()
	pairAddress := common.HexToAddress(address)
	pair, err := UniswapV2Pair.NewUniswapV2Pair(pairAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var token0Address common.Address
	var token1Address common.Address
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		token0Address, err = pair.Token0(nil)
		if err != nil {
			// log.Println("error getting token0 from pair", err, pairAddress)
			token0Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		token1Address, err = pair.Token1(nil)
		if err != nil {
			// log.Println("error getting token1 from pair ", err, pairAddress)
			token1Address = common.Address{}
		}
	}()
	wg.Wait()

	pairIL := PairInfoL{
		Token0Address: token0Address,
		Token1Address: token1Address,
	}
	pairInfo <- pairIL

}

func ExtractPoolInfo(address, chainName string, poolInfo chan PoolInfo) {
	rpcURL, err := GetWSConnection(chainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: _ extracting Pool info %s", err.Error())
	}
	defer client.Close()
	poolAddress := common.HexToAddress(address)
	pool, err := UniswapV3Pool.NewUniswapV3Pool(poolAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var token0Address common.Address
	var token1Address common.Address
	var reserve0 *big.Int
	var reserve1 *big.Int
	var fee *big.Int
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		token0Address, err = pool.Token0(nil)
		if err != nil {
			// log.Println("error getting token0 from pair", err, poolAddress)
			token0Address = common.Address{}
		}
	}()
	go func() {
		defer wg.Done()
		token1Address, err = pool.Token1(nil)
		if err != nil {
			// log.Println("error getting token1 from pair ", err, poolAddress)
			token1Address = common.Address{}
		}
	}()
	wg.Wait()
	wg.Add(3)
	go func() {
		defer wg.Done()
		fee, err = pool.Fee(nil)
		if err != nil {
			// log.Println("error getting fee from pool", err, poolAddress)
			fee = big.NewInt(0)
		}
	}()
	go func() {
		defer wg.Done()
		reserve0, err = GetTokenBalanceOfPool(client, poolAddress, token0Address)
		if err != nil {
			// log.Println("error getting reserve0 from pool", err, poolAddress)
			reserve0 = big.NewInt(0)
		}
	}()
	go func() {
		defer wg.Done()
		reserve1, err = GetTokenBalanceOfPool(client, poolAddress, token1Address)
		if err != nil {
			// log.Println("error getting reserve0 from pool", err, poolAddress)
			reserve1 = big.NewInt(0)
		}
	}()

	wg.Wait()

	poolI := PoolInfo{
		Token0Address: token0Address,
		Token1Address: token1Address,
		Reserve0:      reserve0,
		Reserve1:      reserve1,
		Fee:           fee,
	}
	poolInfo <- poolI

}

func IsLiqAdded(pairToken PairTokenAdvanced) bool {
	rpcURL, err := GetWSConnection(pairToken.ChainName)
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: _ extracting is Liquid Info %s,%s,%s", pairToken.PairAddress, rpcURL, err.Error())
	}
	defer client.Close()
	pairAddress := common.HexToAddress(pairToken.PairAddress)
	pair, err := UniswapV2Pair.NewUniswapV2Pair(pairAddress, client)
	if err != nil {
		log.Fatalf("error connections to contract: %s", err.Error())
	}
	var reserve0 *big.Int
	var reserve1 *big.Int
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		reserves, err := pair.GetReserves(nil)
		if err != nil {
			// log.Println("error getting reserves from pair", err, pairAddress)
			reserve0 = big.NewInt(0)
			reserve1 = big.NewInt(0)
		} else {
			reserve0 = reserves.Reserve0
			reserve1 = reserves.Reserve1
		}

	}()
	wg.Wait()

	if (reserve0.Cmp(big.NewInt(0)) == 1) || (reserve1.Cmp(big.NewInt(0)) == 1) {
		return true
	} else {
		return false
	}

}

func GetLPBPoolBalance(txHash string) *Vault.VaultPoolBalanceChanged {

	rpcURL, err := GetWSConnection("ethereum")
	if err != nil {
		log.Fatal("error getting rpc url: ", err.Error())
	}

	_vaultFilter, err := Vault.NewVaultFilterer(common.HexToAddress("0x5f18C75AbDAe578b483E5F43f12a39cF75b973a9"), nil)
	if err != nil {
		log.Println("error creating filterer: ", err.Error())
	}

	client, err := commonF.GetClient(rpcURL)
	if err != nil {
		log.Fatalf("error creating client: _ extracting Pool Balance Info %s,%s", rpcURL, err.Error())
	}
	defer client.Close()
	tx, err := client.TransactionReceipt(context.Background(), common.HexToHash(txHash))
	if err != nil {
		log.Fatalf("error getting tx: %s", err.Error())
	}

	for _, v := range tx.Logs {
		if v.Topics[0] == common.HexToHash("0xe5ce249087ce04f05a957192435400fd97868dba0e6a4b4c049abf8af80dae78") {
			vaultPoolBalanceChanged, err := _vaultFilter.ParsePoolBalanceChanged(*v)
			if err != nil {
				log.Println("error parsing pool balance changed: ", err.Error())
			}
			return vaultPoolBalanceChanged
		}
	}
	return nil
}
