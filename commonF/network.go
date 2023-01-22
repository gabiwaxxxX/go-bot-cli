package commonF

import (
	"fmt"
	"log"
	"net"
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

func HandleError(err error, rpcURL string, client *ethclient.Client) {
	if err != nil {
		if neterr, ok := err.(*net.OpError); ok {
			fmt.Println("OpError:", neterr)
			if neterr.Err.Error() == "websocket: close 1006 (abnormal closure): unexpected EOF" {
				log.Println("Abnormal closure error:", neterr)
				client, err = Reconnect(rpcURL)
				if err != nil {
					log.Println("Error reconnecting to Ethereum client:", err)
				} else {
					log.Println("Successfully reconnected to Ethereum client")
				}
			} else {
				log.Println("Error:", neterr)
			}
		} else {
			fmt.Println("OpError:", neterr)
			log.Println("Error:", err)
		}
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
