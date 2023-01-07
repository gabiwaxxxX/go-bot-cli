package commonF

import (
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

func GetClient(rpcURL string) (*ethclient.Client, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func BaseClient(webSocktetURL string) (*rpc.Client, error) {
	baseClient, err := rpc.Dial(webSocktetURL)
	if err != nil {
		log.Fatal(err)
	}
	return baseClient, nil
}
