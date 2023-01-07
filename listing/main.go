package listing

import (
	"log"
	"sync"
)

func ActiveListing() {
	activeListingChainList := GetActiveListingChainList()
	wg := sync.WaitGroup{}
	wg.Add(1)
	for _, chain := range activeListingChainList {
		rpcURL, err := GetWSConnection(chain)
		if err != nil {
			log.Fatal(err)
		}
		listOfFactory := GetDexFactoryAddressFromChain(chain)
		for _, factory := range listOfFactory {
			go NewLPListingTokenUniV2(rpcURL, factory)
		}
	}
	wg.Wait()

}
