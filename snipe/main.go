package snipe

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/erc20"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func CallSwapTokenForTokensWithFee(pairAddress string) {
	t0 := time.Now()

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
	} else {
		fmt.Printf("How much %s do you want to in ? ", concernedPair.TokenIn.Symbol)
		var tokenInValue float64
		fmt.Scanln(&tokenInValue)
		tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
		amountIn = big.NewInt(int64(tokenInValue))
	}
	amountOutMin := GetAmountOutMin(concernedPair, amountIn)
	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[0].String() == nativeCoin {
		tx, err = router.SwapExactETHForTokens(auth, amountOutMin, path, to, deadline)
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
	AwaitToConfirmTx(tx, client)
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	ApproveSpenderToken(concernedPair)

}
func CallSwapTokenForTokensWithFeeMultiple(pairAddress string) {
	t0 := time.Now()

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
		} else {
			fmt.Printf("How much %s do you want to in ? ", concernedPair.TokenIn.Symbol)
			var tokenInValue float64
			fmt.Scanln(&tokenInValue)
			tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
			amountIn = big.NewInt(int64(tokenInValue))
		}
		amountOutMin := GetAmountOutMin(concernedPair, amountIn)
		// amountOutMin := big.NewInt(0)
		var tx *types.Transaction
		if path[0].String() == nativeCoin {
			tx, err = router.SwapExactETHForTokens(auth, amountOutMin, path, to, deadline)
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

		AwaitToConfirmTx(tx, client)

		fmt.Println("Do you want to buy more ? (y/n)")
		var answer string
		fmt.Scanln(&answer)
		if answer == "n" {
			buying = false
		}

	}
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	ApproveSpenderToken(concernedPair)

}

func ApproveSpenderToken(pairSpotted listing.PairTokenAdvanced) {

	fmt.Println("approving spender")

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
