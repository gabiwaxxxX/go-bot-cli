package listing

import (
	"fmt"
	"log"
	"sync"
)

func ActiveListing() {
	activeListingChainList := GetActiveListingChainList()
	wg := sync.WaitGroup{}
	wg.Add(1)
	log.Println("Listening for new Tokens Created ...")

	for _, chain := range activeListingChainList {
		fmt.Println("Active listing for chain: ", chain)
		rpcURL, err := GetWSConnection(chain)
		if err != nil {
			log.Fatal(err)
		}
		listOfFactory := GetDexFactoryAddressFromChain(chain)
		for _, factory := range listOfFactory {
			go NewLPListingTokenUniV2(chain, rpcURL, factory)
		}
	}
	wg.Wait()

}
