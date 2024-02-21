package snipe

import (
	"context"
	"encoding/hex"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func GetAmountOutMinDirS(client *ethclient.Client, snipeI SnipeStructure, value *big.Int, tax int64, direction string) *big.Int {
	path := BuildPathDirS(snipeI, direction)

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}
	// log.Printf("Getting amount out for 1 %s", value.String())
	amounts, err := router.GetAmountsOut(nil, value, path)
	if err != nil {
		log.Fatal("error getting amounts out 1: ", err.Error())
	}

	// reduce tax + 5% from amountOutMin => sleepage ?
	log.Println("amounts")
	var slipage int64 = 10

	amountOutMin := new(big.Int).Div(new(big.Int).Mul(amounts[len(amounts)-1], big.NewInt(100-(tax+slipage))), big.NewInt(100))

	return amountOutMin

}
func CheckExpectedAmountOutS(snipeI SnipeStructure, direction string) *big.Int {
	path := BuildPathDirS(snipeI, direction)
	client, _ := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal("error creating router: ", err.Error())
	}

	// log.Printf("Getting amount out for 2%s", value.String())
	// log.Printf("Path: %s", path)

	amounts, err := router.GetAmountsOut(nil, snipeI.Amounts.amountOut.bigAmount, path)
	if err != nil {
		log.Fatal("error getting amounts out 2: ", err.Error())
	}

	// log.Printf("Expected amount out: %s", amounts[1].String())

	return amounts[len(amounts)-1]

}

func AwaitToConfirmTxAndAmountsS(tx *types.Transaction, client *ethclient.Client, snipeI SnipeStructure, direction string) (*big.Int, *big.Int) {

	bind.WaitMined(context.Background(), client, tx)
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Println("not founded ", err)
		transaction, p, err := client.TransactionByHash(context.Background(), tx.Hash())
		if err != nil {
			log.Println("not founded ", err)
		}
		if p {
			AwaitToConfirmTxAndAmountsS(transaction, client, snipeI, direction)
		} else {
			receipt2, err := client.TransactionReceipt(context.Background(), transaction.Hash())
			if err != nil {
				log.Println("not founded ", err)
			}
			return GetAmountsFromReceiptS(client, receipt2, snipeI, direction)

		}
	}
	return GetAmountsFromReceiptS(client, receipt, snipeI, direction)

}

func GetAmountsFromReceiptS(client *ethclient.Client, receipt *types.Receipt, snipeI SnipeStructure, direction string) (*big.Int, *big.Int) {

	tx, _, err := client.TransactionByHash(context.Background(), receipt.TxHash)
	if err != nil {
		log.Fatal("error getting transaction: ", err.Error())
	}
	if receipt.Status == 1 {

		//gas usage * gas price
		gasUsed := big.NewInt(int64(receipt.GasUsed))
		log.Printf("Gas used 1 : %s", gasUsed.String())
		gasPrice := tx.GasPrice()
		gasUsed.Mul(gasUsed, gasPrice)
		log.Printf("Gas used: %s", gasUsed.String())
		for _, logD := range receipt.Logs {
			if direction == "out" {
				nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)
				if snipeI.Tokens[0].Address == nativeCoin {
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
					if logD.Address.String() == snipeI.Tokens[0].Address {
						// eventTransfer := erc20.Erc20Transfer{}
						_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(snipeI.Tokens[0].Address), client)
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
			} else {
				if logD.Address.String() == snipeI.Tokens[len(snipeI.Tokens)-1].Address {
					// eventTransfer := erc20.Erc20Transfer{}
					_Erc20, err := erc20.NewErc20Filterer(common.HexToAddress(snipeI.Tokens[len(snipeI.Tokens)-1].Address), client)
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

		revertReason, err := GetRevertReason(client, tx)
		if err != nil {
			log.Printf("Error while fetching revert reason: %v", err)
		} else {
			log.Printf("Revert Reason: %v", revertReason)
		}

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
		log.Printf("not founded from approving", err)
		transaction, p, err := client.TransactionByHash(context.Background(), tx.Hash())
		if err != nil {
			log.Println("not founded ", err)
		}
		if p {
			AwaitToConfirmTx(transaction, client)
		} else {
			receipt, err = client.TransactionReceipt(context.Background(), transaction.Hash())
			if err != nil {
				log.Println("not founded ", err)
			}

		}

	}

	if receipt.Status == 1 {
		log.Printf("Transaction has been mined")
		log.Printf("Transaction receipt: %v\n", receipt.TxHash)

	} else {
		log.Println("Transaction has been rejected")
		revertReason, err := GetRevertReason(client, tx)
		if err != nil {
			log.Printf("Error while fetching revert reason: %v", err)
		} else {
			log.Printf("Revert Reason: %v", revertReason)
		}
		log.Fatalf("Transaction receipt: %v\n", receipt.TxHash)
	}
}

func GetRevertReason(client *ethclient.Client, tx *types.Transaction) (string, error) {
	ctx := context.Background()
	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal("NetworkID ", err)
	}
	signer := types.NewLondonSigner(chainID)

	message, err := core.TransactionToMessage(tx, signer, nil)
	if err != nil {
		log.Fatalln("AsMessage ", err)
	}

	msg := ethereum.CallMsg{
		From:     message.From,
		To:       tx.To(),
		Gas:      tx.Gas(),
		GasPrice: tx.GasPrice(),
		Value:    tx.Value(),
		Data:     tx.Data(),
	}

	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		return "", err
	}

	data, err := client.CallContract(context.Background(), msg, big.NewInt(receipt.BlockNumber.Int64()))
	if err != nil {
		return "", err
	}
	log.Println("data", data)

	// If the first four bytes equal 0x08c379a0, it's an error.
	if len(data) >= 4 && hex.EncodeToString(data[:4]) == "08c379a0" {
		var errorMsg string
		method, err := abi.JSON(strings.NewReader(abiRevertReason))
		if err != nil {
			return "", err
		}

		err = method.UnpackIntoInterface(&errorMsg, "Error", data)
		if err != nil {
			return "", err
		}
		return errorMsg, nil
	}
	return "", nil
}

const abiRevertReason = `[{"constant":true,"inputs":[{"name":"","type":"string"}],"name":"Error","outputs":[],"type":"function"}]`

func CheckBuyTokenAllowance(snipeI SnipeStructure, amount *big.Int) {
	// log.Println("Checking allowance of token ", snipeI.Tokens[0].Address, " for ", snipeI.RouterAddress)

	client, chainID := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(snipeI.Tokens[0].Address), client)
	if err != nil {
		log.Fatal(err)
	}

	auth := CreateAuthS(client, chainID, snipeI)
	auth.Value = big.NewInt(0)

	allowance, err := token.Allowance(&bind.CallOpts{}, commonF.GetUserInfo().FromAddress, common.HexToAddress(snipeI.RouterAddress))
	if err != nil {
		log.Fatal(err)
	}

	if allowance.Cmp(amount) == -1 {
		log.Println("Approving spender")
		tx, err := token.Approve(auth, common.HexToAddress(snipeI.RouterAddress), HexToInt("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"))
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Approve tx: ", tx)
		log.Println("Approve tx: ", tx.Hash().Hex())

		AwaitToConfirmTx(tx, client)

	}

}

func ApproveSpenderTokenS(snipeI SnipeStructure) {

	log.Println("approving spender")

	client, chainID := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(snipeI.Tokens[len(snipeI.Tokens)-1].Address), client)
	if err != nil {
		log.Fatal(err)
	}

	amount := HexToInt("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")

	auth := CreateAuthS(client, chainID, snipeI)
	auth.Value = big.NewInt(0)

	tx, err := token.Approve(auth, common.HexToAddress(snipeI.RouterAddress), amount)
	if err != nil {
		log.Fatal(err)
	}

	AwaitToConfirmTx(tx, client)

}

func CheckIfApproveIsNeededS(snipeI SnipeStructure, amount *big.Int) bool {

	client, _ := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	token, err := erc20.NewErc20(common.HexToAddress(snipeI.Tokens[len(snipeI.Tokens)-1].Address), client)
	if err != nil {
		log.Fatal(err)
	}

	allowance, err := token.Allowance(nil, commonF.GetUserInfo().FromAddress, common.HexToAddress(snipeI.RouterAddress))
	if err != nil {
		log.Fatal(err)
	}

	if allowance.Cmp(amount) == -1 {
		return true
	}
	return false
}

func ChekLiquidityForInTokenS(snipeI SnipeStructure) bool {

	client, _ := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	// get the balance of the pairadress in the tokenIn
	token, err := erc20.NewErc20(common.HexToAddress(snipeI.Tokens[0].Address), client)
	if err != nil {
		log.Println("error creating erc20: ", err.Error())
		return false
	}

	balance, err := token.BalanceOf(nil, common.HexToAddress(snipeI.PairAddress))
	if err != nil {
		log.Println("error getting balance of pair: ", err.Error())
		return false
	}

	//need at least 0.5 tokenIn to create a pair
	one := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil)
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

func GetUserAvailableFundsForInToken(client *ethclient.Client, snipeI SnipeStructure) float64 {
	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

	if snipeI.Tokens[0].Address == nativeCoin {
		return GetUserAvailableFundsForNativeToken(client, nativeCoin)
	} else {
		token, err := erc20.NewErc20(common.HexToAddress(snipeI.Tokens[0].Address), client)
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
}

func GetUserAvailableFundsForNativeToken(client *ethclient.Client, nativeCoin string) float64 {
	balance, err := client.BalanceAt(context.Background(), commonF.GetUserInfo().FromAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()
	return floatAmount
}
