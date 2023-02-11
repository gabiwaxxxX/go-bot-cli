package snipe

import (
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func GetAmountOutMinDir(pair listing.PairTokenAdvanced, value *big.Int, tax int64, direction string) *big.Int {
	path := BuildPathDir(pair, direction)
	client, _ := QuerryClient(pair)
	defer client.Close()

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pair.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}
	// log.Printf("Getting amount out for 1 %s", value.String())
	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out 1: ", err.Error())
	}

	// reduce tax + 5% from amountOutMin

	amountOutMin := new(big.Int).Div(new(big.Int).Mul(amounts[1], big.NewInt(100-(tax+5))), big.NewInt(100))

	return amountOutMin

}

func CheckExpectedAmountOut(pair listing.PairTokenAdvanced, value *big.Int, direction string) *big.Int {
	path := BuildPathDir(pair, direction)
	client, _ := QuerryClient(pair)
	defer client.Close()

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pair.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}

	// log.Printf("Getting amount out for 2%s", value.String())
	// log.Printf("Path: %s", path)

	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out 2: ", err.Error())
	}

	// log.Printf("Expected amount out: %s", amounts[1].String())

	return amounts[1]

}

func AwaitToConfirmTxAndAmounts(tx *types.Transaction, client *ethclient.Client, pairInfo listing.PairTokenAdvanced, direction string) (*big.Int, *big.Int) {

	bind.WaitMined(context.Background(), client, tx)
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Println("not founded ", err)
		transaction, p, err := client.TransactionByHash(context.Background(), tx.Hash())
		if err != nil {
			log.Println("not founded ", err)
		}
		if p {
			AwaitToConfirmTxAndAmounts(transaction, client, pairInfo, direction)
		} else {
			receipt2, err := client.TransactionReceipt(context.Background(), transaction.Hash())
			if err != nil {
				log.Println("not founded ", err)
			}
			return GetAmountsFromReceipt(client, receipt2, pairInfo, direction)

		}
	}
	return GetAmountsFromReceipt(client, receipt, pairInfo, direction)

}

func GetAmountsFromReceipt(client *ethclient.Client, receipt *types.Receipt, pairInfo listing.PairTokenAdvanced, direction string) (*big.Int, *big.Int) {

	if receipt.Status == 1 {

		//gas usage * gas price
		gasUsed := big.NewInt(int64(receipt.GasUsed))
		log.Printf("Gas used 1 : %s", gasUsed.String())
		tx, _, err := client.TransactionByHash(context.Background(), receipt.TxHash)
		if err != nil {
			log.Fatal("error getting transaction: ", err.Error())
		}
		gasPrice := tx.GasPrice()
		gasUsed.Mul(gasUsed, gasPrice)
		log.Printf("Gas used: %s", gasUsed.String())
		for _, logD := range receipt.Logs {
			if direction == "out" {
				nativeCoin := listing.GetNativeTokenForChain(pairInfo.ChainName)
				if logD.Address.String() == nativeCoin {
					// eventTransfer := erc20.Erc20Transfer{}
					_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(nativeCoin), client)
					if err != nil {
						log.Fatal("error creating erc20 filterer: ", err.Error())
					}
					eventTransfer, err := _Erc20.ParseTransfer(*logD)
					if err != nil {
						log.Printf("error parsing transfer event ... continue")
						continue
					}
					if eventTransfer.To.String() == "0x0000000000000000000000000000000000000000" {
						return eventTransfer.Value, gasUsed
					}

				}
			} else {
				if logD.Address.String() == pairInfo.TokenOut.Address {
					// eventTransfer := erc20.Erc20Transfer{}
					_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(pairInfo.TokenOut.Address), client)
					if err != nil {
						log.Fatal("error creating erc20 filterer: ", err.Error())
					}
					eventTransfer, err := _Erc20.ParseTransfer(*logD)
					if err != nil {
						log.Printf("error parsing transfer event ... continue")
						continue
					}
					if eventTransfer.To == commonF.GetUserInfo().FromAddress {
						return eventTransfer.Value, gasUsed
					}

				}
			}

		}
	} else {
		log.Println("Transaction has been rejected")
		log.Printf("Transaction receipt: %v\n", receipt.TxHash)
		log.Printf("Transaction logs: %v\n", receipt.Logs)

		return big.NewInt(0), big.NewInt(0)
	}
	return big.NewInt(0), big.NewInt(0)
}

func AwaitToConfirmTx(tx *types.Transaction, client *ethclient.Client) {

	bind.WaitMined(context.Background(), client, tx)
	// log.Printf("Transaction has been mined", tx.Hash())
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	// var txT
	if err != nil {
		log.Printf("not founded", err)
		receipt = nil
		// txT,_, err = client.TransactionByHash(context.Background(), tx.Hash())
		// if err != nil {
		// 	log.Fatal("not founded", err)
		// }
	}

	if receipt.Status == 1 {
		log.Printf("Transaction has been mined")
		log.Printf("Transaction receipt: %v\n", receipt.TxHash)

	} else {
		log.Println("Transaction has been rejected")
		log.Printf("Transaction logs: %v\n", receipt.Logs)
	}
}

func ApproveSpenderToken(pairSpotted listing.PairTokenAdvanced) {

	log.Println("approving spender")

	client, chainID := QuerryClient(pairSpotted)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenOut.Address), client)
	if err != nil {
		log.Fatal(err)
	}

	amount := HexToInt("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")

	auth := CreateAuth(client, chainID)

	tx, err := token.Approve(auth, common.HexToAddress(pairSpotted.RouterAddress), amount)
	if err != nil {
		log.Fatal(err)
	}

	AwaitToConfirmTx(tx, client)

}

func CheckIfApproveIsNeeded(pairSpotted listing.PairTokenAdvanced, amount *big.Int) bool {

	client, _ := QuerryClient(pairSpotted)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenOut.Address), client)
	if err != nil {
		log.Fatal(err)
	}

	allowance, err := token.Allowance(nil, commonF.GetUserInfo().FromAddress, common.HexToAddress(pairSpotted.RouterAddress))
	if err != nil {
		log.Fatal(err)
	}

	if allowance.Cmp(amount) == -1 {
		return true
	}
	return false
}

func ChekLiquidityForInToken(pairSpotted listing.PairTokenAdvanced) bool {

	client, _ := QuerryClient(pairSpotted)
	defer client.Close()

	// get the balance of the pairadress in the tokenIn
	token, err := erc20.NewErc20(common.HexToAddress(pairSpotted.TokenIn.Address), client)
	if err != nil {
		log.Println("error creating erc20: ", err.Error())
		return false
	}

	balance, err := token.BalanceOf(nil, common.HexToAddress(pairSpotted.PairAddress))
	if err != nil {
		log.Println("error getting balance of pair: ", err.Error())
		return false
	}

	//need at least 0.5 tokenIn to create a pair
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(pairSpotted.TokenIn.Decimals)), nil)
	one = new(big.Int).Div(one, big.NewInt(10))
	return balance.Cmp(one) != 1

}

func GetUserAvailableFundsForSpecificToken(client *ethclient.Client, path []common.Address) float64 {
	token, err := erc20.NewErc20(path[0], client)
	if err != nil {
		log.Fatal(err)
	}
	balance, err := token.BalanceOf(nil, commonF.GetUserInfo().FromAddress)
	if err != nil {
		log.Fatal(err)
	}

	tokenDecimals, err := token.Decimals(nil)
	if err != nil {
		log.Fatal(err)
		tokenDecimals = 0
	}

	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(tokenDecimals)), nil))).Float64()
	return floatAmount
}

func GetUserAvailableFundsForNativeToken(client *ethclient.Client, nativeCoin string) float64 {
	balance, err := client.BalanceAt(context.Background(), commonF.GetUserInfo().FromAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()
	return floatAmount
}
