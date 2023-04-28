package snipe

import (
	"context"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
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

func SellTokenS(snipeI *SnipeStructure, percentage int64) {
	t0 := time.Now()

	// check if pair is HP and simulate taxes
	_, sellTax := GetOnlyBuyTaxesAndSellTaxes(*snipeI)
	if sellTax > 100 {
		sellTax = 15
	}

	client, chainID := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	path := BuildPathDirS(*snipeI, "out")
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

	auth := CreateAuthS(client, chainID, *snipeI)
	auth.Value = big.NewInt(0)

	// get gas limit //

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// auth.GasLimit = 0

	// log.Printf("Auth:", auth)
	bigFloatPercentatge := new(big.Float).Quo(new(big.Float).SetInt(big.NewInt(percentage)), new(big.Float).SetInt(big.NewInt(100)))
	amountInFloat := new(big.Float).Mul(new(big.Float).SetInt(snipeI.Amounts.amountOut.bigAmount), bigFloatPercentatge)
	amountIn, _ := amountInFloat.Int(nil)
	amountOutMin := GetAmountOutMinDirS(client, *snipeI, amountIn, sellTax, "out")

	var input []byte
	if path[len(path)-1].String() == nativeCoin {
		input = PrepareRawData("SwapExactTokensForETHSupportingFeeOnTransferTokens", snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
	} else {
		input = PrepareRawData("swapExactTokensForTokensSupportingFeeOnTransferTokens", snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
	}
	to1 := common.HexToAddress(snipeI.RouterAddress)

	var msg ethereum.CallMsg
	if path[len(path)-1].String() == nativeCoin {

		msg = ethereum.CallMsg{
			From:     auth.From,
			To:       &to1,
			Gas:      0,
			GasPrice: gasPrice,
			Value:    big.NewInt(0),
			Data:     input,
		}
	} else {
		msg = ethereum.CallMsg{
			From:     auth.From,
			To:       &to1,
			Gas:      0,
			GasPrice: gasPrice,
			Value:    big.NewInt(0),
			Data:     input,
		}
	}

	estimatedGas, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		log.Fatalf("Failed to estimate gas: %v", err)
	}
	log.Printf("Estimated gas: %d", estimatedGas)

	auth.GasLimit = estimatedGas
	auth.GasLimit = auth.GasLimit * 110 / 100

	// fmt.Println("SELLING : ", amounts.amountOut.bigAmount)

	// half of my token

	// not working return 0

	// amountIn := amounts.amountIn.bigAmount

	//floatAmount should be the percentage of amounts.amountIn.floatAmount

	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[len(path)-1].String() == nativeCoin {
		tx, err = router.SwapExactTokensForETHSupportingFeeOnTransferTokens(auth, amountIn, amountOutMin, path, to, deadline)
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
	log.Printf("Time to process before sending : %v", time.Since(t0))

	// fmt.Println("BEFORE", amounts.amountIn.bigAmount, amounts.amountIn.floatAmount)

	gotAmountOut, _ := AwaitToConfirmTxAndAmountsS(tx, client, *snipeI, "out")

	// log.Println("you just received", gotAmountOut, "of", pairInfoToken.TokenIn.Symbol, "for", amountIn, "of", pairInfoToken.TokenOut.Symbol, "(", percentage, "% of your tokens)")

	if gotAmountOut.Cmp(big.NewInt(0)) != 0 {
		snipeI.Amounts.amountIn.bigAmount = new(big.Int).Sub(snipeI.Amounts.amountIn.bigAmount, gotAmountOut)
		floatAmountIn, _ := new(big.Float).Quo(new(big.Float).SetInt(gotAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil))).Float64()
		snipeI.Amounts.amountIn.floatAmount -= floatAmountIn
		snipeI.Amounts.amountOut.bigAmount = new(big.Int).Sub(snipeI.Amounts.amountOut.bigAmount, amountIn)
		floatAmount := snipeI.Amounts.amountOut.floatAmount * (float64(percentage) / 100)
		snipeI.Amounts.amountOut.floatAmount -= floatAmount
	} else {
		log.Fatal("You got an error selling")
	}

	// fmt.Println("AFTER", amounts.amountIn.bigAmount, amounts.amountIn.floatAmount)

	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	// if percentage != 100 {
	// 	TrackGains(amounts, pairInfoToken)
	// }

}

func BuyS(snipeI *SnipeStructure, amountIn float64) {
	// t0 := time.Now()

	// check if pair is HP and simulate taxes
	buyTax, _ := GetOnlyBuyTaxesAndSellTaxes(*snipeI)
	if buyTax > 100 {
		buyTax = 15
	}

	client, chainID := QuerryClientS(snipeI.ChainName)
	defer client.Close()

	path := BuildPathDirS(*snipeI, "in")
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

	auth := CreateAuthS(client, chainID, *snipeI)

	// fmt.Println("BUYING : ", amounts.amountIn.bigAmount)

	// half of my token

	amountInFloat := new(big.Float).Mul(new(big.Float).SetFloat64(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil)))
	amountInBig, _ := amountInFloat.Int(nil)

	// not working return 0

	// amountIn := amounts.amountIn.bigAmount

	//floatAmount should be the percentage of amounts.amountIn.floatAmount

	amountOutMin := GetAmountOutMinDirS(client, *snipeI, amountInBig, buyTax, "in")
	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[0].String() == nativeCoin {
		auth.Value = amountInBig
		tx, err = router.SwapExactETHForTokensSupportingFeeOnTransferTokens(auth, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		tx, err = router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, amountInBig, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
	}

	// utils.AwaitToConfirmTx(tx)

	gotAmountOut, _ := AwaitToConfirmTxAndAmountsS(tx, client, *snipeI, "in")

	// log.Println("you just received", gotAmountOut, "of", pairInfoToken.TokenIn.Symbol, "for", amountIn, "of", pairInfoToken.TokenOut.Symbol, "(", percentage, "% of your tokens)")

	if gotAmountOut.Cmp(big.NewInt(0)) != 0 {
		snipeI.Amounts.amountIn.bigAmount = new(big.Int).Add(snipeI.Amounts.amountIn.bigAmount, amountInBig)
		floatAmountIn, _ := new(big.Float).Quo(new(big.Float).SetInt(amountInBig), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil))).Float64()
		snipeI.Amounts.amountIn.floatAmount += floatAmountIn
		snipeI.Amounts.amountOut.bigAmount = new(big.Int).Add(snipeI.Amounts.amountOut.bigAmount, gotAmountOut)
		floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(snipeI.Amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil))).Float64()

		snipeI.Amounts.amountOut.floatAmount += floatAmount
	} else {
		log.Fatal("You got an error buying")
	}

	// t1 := time.Now()
	// log.Printf("Time to process: %v", t1.Sub(t0))
}
