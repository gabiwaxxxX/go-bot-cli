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
	baseClient, err := rpc.Dial(webSocktetURL)
	if err != nil {
		log.Fatal(err)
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

// func KeepAlive(client *ethclient.Client) {
// 	ctx := context.Background()
// 	for {
// 		time.Sleep(time.Second * 5)
// 		_, err := client.BlockNumber(context.Background())
// 		if err != nil {
// 			chainID, err := client.NetworkID(ctx)
// 			if err != nil {
// 				log.Fatal(err)
// 			}
// 			log.Println("Error getting block number:", err)
// 			client, err = Reconnect()
// 			if err != nil {
// 				log.Println("Error reconnecting to Ethereum client:", err)
// 				continue
// 			}
// 			log.Println("Successfully reconnected to Ethereum client")
// 		}
// 	}
// }
