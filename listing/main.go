package listing

import (
	"fmt"
	"log"
	"sync"
)

func ActiveListing() {
	// go mongodb.Main()

	go StartForOldPairs()
	activeListingChainList := GetActiveListingChainList()
	wg := sync.WaitGroup{}
	wg.Add(1)
	log.Println("Listening for new Tokens Created ...")
	pairTokens := make(chan PairTokenAdvanced)
	go WaitingForLiquidityAdded(pairTokens)
	for _, chain := range activeListingChainList {
		fmt.Println("Active listing for chain: ", chain)
		rpcURL, err := GetWSConnection(chain)
		if err != nil {
			log.Fatal("Error get rpc url: ", err)
		}
		listOfFactory := GetDexFactoryAddressFromChain(chain)
		factoryV2, factoryV3 := ExctractFactoryV2V3(listOfFactory)
		for _, factory := range factoryV2 {
			go NewLPListingTokenUniV2(chain, rpcURL, factory, pairTokens)
		}
		for _, factory := range factoryV3 {
			go NewLPListingTokenUniV3(chain, rpcURL, factory)
		}
	}

	lpbActive := ExtractLPBInfo()
	for _, lpb := range lpbActive {
		rpcURL, err := GetWSConnection(lpb.ChainName)
		if err != nil {
			log.Fatal("Error get rpc url: ", err)
		}
		go NewLBP(lpb.ChainName, rpcURL, lpb.BalancerPoolAddress)

	}

	wg.Wait()

}
