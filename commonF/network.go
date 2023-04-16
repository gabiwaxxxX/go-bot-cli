package commonF

import (
	"log"
	"time"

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
	log.Println("Connecting to Ethereum client : ", webSocktetURL)
	baseClient, err := rpc.Dial(webSocktetURL)
	if err != nil {
		log.Fatal("Failed to connect to the Ethereum client:", err)
	}
	return baseClient, nil
}

func Reconnect(rpcURL string) (*ethclient.Client, error) {
	for {
		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Println("Failed to connect:", err)
			time.Sleep(time.Second * 5)
			continue
		}
		log.Println("Connected to Ethereum client")
		return client, nil
	}
}
