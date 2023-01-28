package snipe

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

type Amounts struct {
	amountIn struct {
		bigAmount   *big.Int
		floatAmount float64
	}
	amountOut struct {
		bigAmount   *big.Int
		floatAmount float64
	}
}

func CallSwapTokenForTokensWithFee(pairAddress string) {
	t0 := time.Now()
	var amounts Amounts

	concernedPair := QuerryPair(pairAddress)
	if (concernedPair == listing.PairTokenAdvanced{}) {

	}
	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPath(concernedPair)
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	auth := CreateAuthWithNative(client, path, nativeCoin, chainID)

	var amountIn *big.Int

	if path[0].String() == nativeCoin {
		amountIn = auth.Value
		amounts.amountIn.bigAmount = auth.Value
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(auth.Value), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()

	} else {
		availableFunds := GetUserAvailableFundsForSpecificToken(client, concernedPair)
		fmt.Printf("You have %s of %.5f \n", concernedPair.TokenIn.Symbol, availableFunds)
		fmt.Printf("How much %s do you want to use ? \n", concernedPair.TokenIn.Symbol)
		var tokenInValue float64
		fmt.Scanln(&tokenInValue)
		tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
		amountIn = big.NewInt(int64(tokenInValue))
		amounts.amountIn.bigAmount = amountIn
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()

	}
	amountOutMin := GetAmountOutMin(concernedPair, amountIn)
	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[0].String() == nativeCoin {
		tx, err = router.SwapExactETHForTokensSupportingFeeOnTransferTokens(auth, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		tx, err = router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, amountIn, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}

	}

	// utils.AwaitToConfirmTx(tx)
	log.Printf("Time to process before sending : %v", time.Now().Sub(t0))
	amounts.amountOut.bigAmount = AwaitToConfirmTxAndAmounts(tx, client, concernedPair)
	amounts.amountOut.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenOut.Decimals)), nil))).Float64()
	fmt.Printf("You used a total amount of %s : %.5f | You bought %s of %.5f \n", concernedPair.TokenIn.Symbol, amounts.amountIn.floatAmount, concernedPair.TokenOut.Symbol, amounts.amountOut.floatAmount)

	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeeded(concernedPair, amounts.amountOut.bigAmount) {
		ApproveSpenderToken(concernedPair)
	}

}
func CallSwapTokenForTokensWithFeeMultiple(pairAddress string) {
	t0 := time.Now()
	var amounts Amounts
	amounts.amountIn.bigAmount = big.NewInt(0)
	amounts.amountIn.floatAmount = 0
	amounts.amountOut.bigAmount = big.NewInt(0)
	amounts.amountOut.floatAmount = 0

	concernedPair := QuerryPair(pairAddress)
	if (concernedPair == listing.PairTokenAdvanced{}) {

	}
	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPath(concernedPair)
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	var buying bool = true

	for buying {
		auth := CreateAuthWithNative(client, path, nativeCoin, chainID)

		var amountIn *big.Int

		if path[0].String() == nativeCoin {
			amountIn = auth.Value
			amounts.amountIn.bigAmount = new(big.Int).Add(amounts.amountIn.bigAmount, auth.Value)
			floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(auth.Value), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()
			amounts.amountIn.floatAmount += floatAmount
		} else {
			availableFunds := GetUserAvailableFundsForSpecificToken(client, concernedPair)
			fmt.Printf("You have %s of %.5f \n", concernedPair.TokenIn.Symbol, availableFunds)
			fmt.Printf("How much %s do you want to use ? \n", concernedPair.TokenIn.Symbol)
			var tokenInValue float64
			fmt.Scanln(&tokenInValue)
			tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
			amountIn = big.NewInt(int64(tokenInValue))

			amounts.amountIn.bigAmount = new(big.Int).Add(amounts.amountIn.bigAmount, amountIn)
			floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()
			amounts.amountIn.floatAmount += floatAmount
		}
		amountOutMin := GetAmountOutMin(concernedPair, amountIn)
		// amountOutMin := big.NewInt(0)
		var tx *types.Transaction
		if path[0].String() == nativeCoin {
			tx, err = router.SwapExactETHForTokensSupportingFeeOnTransferTokens(auth, amountOutMin, path, to, deadline)
			if err != nil {
				log.Fatal(err)
			}
		} else {
			tx, err = router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, amountIn, amountOutMin, path, to, deadline)
			if err != nil {
				log.Fatal(err)
			}

		}

		// utils.AwaitToConfirmTx(tx)
		log.Printf("Time to process before sending : %v", time.Now().Sub(t0))
		amounts.amountOut.bigAmount = new(big.Int).Add(amounts.amountOut.bigAmount, AwaitToConfirmTxAndAmounts(tx, client, concernedPair))
		floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenOut.Decimals)), nil))).Float64()
		amounts.amountOut.floatAmount += floatAmount

		fmt.Println("Do you want to buy more ? (y/n)")
		var answer string
		fmt.Scanln(&answer)
		if answer == "n" {
			buying = false
		}

	}
	fmt.Printf("You used a total amount of %s : %.5f | You bought %s of %.5f \n", concernedPair.TokenIn.Symbol, amounts.amountIn.floatAmount, concernedPair.TokenOut.Symbol, amounts.amountOut.floatAmount)
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeeded(concernedPair, amounts.amountOut.bigAmount) {
		ApproveSpenderToken(concernedPair)
	}

}

func GetUserAvailableFundsForSpecificToken(client *ethclient.Client, pairInfo listing.PairTokenAdvanced) float64 {
	token, err := erc20.NewErc20(common.HexToAddress(pairInfo.TokenIn.Address), client)
	if err != nil {
		log.Fatal(err)
	}
	balance, err := token.BalanceOf(nil, commonF.GetUserInfo().FromAddress)
	if err != nil {
		log.Fatal(err)
	}
	floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(balance), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfo.TokenIn.Decimals)), nil))).Float64()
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

// func CheckAmountOutReceived
