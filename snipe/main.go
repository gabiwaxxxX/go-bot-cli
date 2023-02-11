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

// In Part

func CallSwapTokenForTokensWithFee(pairAddress string) {
	t0 := time.Now()
	var amounts Amounts

	concernedPair := QuerryPair(pairAddress)
	log.Printf("============%s=======%s======================\n", concernedPair.TokenOut.Symbol, concernedPair.ChainName)

	// checkj if pair is rug
	isRugged := ChekLiquidityForInToken(concernedPair)
	if isRugged {
		log.Printf("Pair %s is rugged", concernedPair.PairAddress)
		return
	}

	// check if pair is HP and simulate taxes
	buyTax, sellTax := GetOnlyBuyTaxesAndSellTaxes(concernedPair)
	if buyTax < -1 {
		buyTax = 15
	}

	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPathDir(concernedPair, "in")
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	log.Printf("Elipse time before auth : %v \n", time.Now().Sub(t0))
	auth := CreateAuthWithNative(client, path, nativeCoin, chainID)

	var amountIn *big.Int

	if path[0].String() == nativeCoin {
		amountIn = auth.Value
		amounts.amountIn.bigAmount = auth.Value
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(auth.Value), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()

	} else {
		availableFunds := GetUserAvailableFundsForSpecificToken(client, path)

		log.Printf("You have %s of %.5f \n", concernedPair.TokenIn.Symbol, availableFunds)
		log.Printf("How much %s do you want to use ? \n", concernedPair.TokenIn.Symbol)
		var tokenInValue float64
		fmt.Scanln(&tokenInValue)
		tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
		amountIn = big.NewInt(int64(tokenInValue))
		amounts.amountIn.bigAmount = amountIn
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()

	}
	opt := FindingOptimalIn(amountIn, buyTax, concernedPair, auth, path, to, deadline)
	log.Printf("optimal amountIn : %v \n", opt)
	if opt != amountIn {
		amountIn = opt
		amounts.amountIn.bigAmount = amountIn
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()
	}

	amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")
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
	var gasTax *big.Int
	amounts.amountOut.bigAmount, gasTax = AwaitToConfirmTxAndAmounts(tx, client, concernedPair, "in")
	// if tokenIn != nativeCoin {
	// gets the equivalent amount of tokenIn used to pay gas
	// add it to the amountIn
	// amountIn = amountIn.Add(amountIn, gasPaid)
	// } else {
	// amountIn = amountIn.Add(amountIn, gasPaid)
	// }
	amounts.amountOut.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenOut.Decimals)), nil))).Float64()
	log.Printf("You used a total amount of %s : %.5f | You bought  %.5f of %s \n", concernedPair.TokenIn.Symbol, amounts.amountIn.floatAmount, amounts.amountOut.floatAmount, concernedPair.TokenOut.Symbol)
	log.Printf("Gas tax paid : %s \n", gasTax)

	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeeded(concernedPair, amounts.amountOut.bigAmount) {
		ApproveSpenderToken(concernedPair)
	}
	// wg := sync.WaitGroup{}
	// wg.Add(1)
	TrackGains(&amounts, concernedPair, sellTax)
	// wg.Wait()

}
func CallSwapTokenForTokensWithFeeMultiple(pairAddress string) {
	t0 := time.Now()
	var amounts Amounts
	amounts.amountIn.bigAmount = big.NewInt(0)
	amounts.amountIn.floatAmount = 0
	amounts.amountOut.bigAmount = big.NewInt(0)
	amounts.amountOut.floatAmount = 0

	concernedPair := QuerryPair(pairAddress)

	log.Printf("============%s=======%s======================\n", concernedPair.TokenOut.Symbol, concernedPair.ChainName)
	// if (concernedPair == listing.PairTokenAdvanced{}) {

	// }

	// checkj if pair is rug
	isRugged := ChekLiquidityForInToken(concernedPair)
	if isRugged {
		log.Printf("Pair %s is rugged", concernedPair.PairAddress)
		return
	}

	// check if pair is HP and simulate taxes
	buyTax, sellTax := GetOnlyBuyTaxesAndSellTaxes(concernedPair)
	if buyTax < -1 {
		buyTax = 15
	}

	client, chainID := QuerryClient(concernedPair)
	defer client.Close()

	path := BuildPathDir(concernedPair, "in")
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
			availableFunds := GetUserAvailableFundsForSpecificToken(client, path)

			log.Printf("You have %s of %.5f \n", concernedPair.TokenIn.Symbol, availableFunds)
			log.Printf("How much %s do you want to use ? \n", concernedPair.TokenIn.Symbol)
			var tokenInValue float64
			fmt.Scanln(&tokenInValue)
			tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
			amountIn = big.NewInt(int64(tokenInValue))

			amounts.amountIn.bigAmount = new(big.Int).Add(amounts.amountIn.bigAmount, amountIn)
			floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()
			amounts.amountIn.floatAmount += floatAmount
		}
		amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")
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
		var gasPaid *big.Int
		amountsOut, gasPaid := AwaitToConfirmTxAndAmounts(tx, client, concernedPair, "in")
		amounts.amountOut.bigAmount = new(big.Int).Add(amounts.amountOut.bigAmount, amountsOut)
		floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenOut.Decimals)), nil))).Float64()
		amounts.amountOut.floatAmount += floatAmount
		log.Printf("You bought %s of %.5f \n", concernedPair.TokenOut.Symbol, floatAmount)
		log.Printf("You paid %s of %.5f \n", concernedPair.TokenIn.Symbol, amounts.amountIn.floatAmount)
		log.Printf("Gas tax paid : %s \n", gasPaid)

		log.Println("Do you want to buy more ? (y/n)")
		var answer string
		fmt.Scanln(&answer)
		if answer == "n" {
			buying = false
		}

	}
	log.Printf("You used a total amount of %s : %.5f | You bought %s of %.5f \n", concernedPair.TokenIn.Symbol, amounts.amountIn.floatAmount, concernedPair.TokenOut.Symbol, amounts.amountOut.floatAmount)
	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeeded(concernedPair, amounts.amountOut.bigAmount) {
		ApproveSpenderToken(concernedPair)
	}

	go TrackGains(&amounts, concernedPair, sellTax)

}

func SellToken(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced, percentage int64) {
	t0 := time.Now()

	// check if pair is HP and simulate taxes
	_, sellTax := GetOnlyBuyTaxesAndSellTaxes(pairInfoToken)
	if sellTax > 100 {
		sellTax = 15
	}

	client, chainID := QuerryClient(pairInfoToken)
	defer client.Close()

	path := BuildPathDir(pairInfoToken, "out")
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pairInfoToken.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(pairInfoToken.ChainName)

	auth := CreateAuth(client, chainID)

	// fmt.Println("SELLING : ", amounts.amountOut.bigAmount)

	// half of my token

	bigFloatPercentatge := new(big.Float).Quo(new(big.Float).SetInt(big.NewInt(percentage)), new(big.Float).SetInt(big.NewInt(100)))
	amountInFloat := new(big.Float).Mul(new(big.Float).SetInt(amounts.amountOut.bigAmount), bigFloatPercentatge)
	amountIn, _ := amountInFloat.Int(nil)

	// not working return 0

	// amountIn := amounts.amountIn.bigAmount

	//floatAmount should be the percentage of amounts.amountIn.floatAmount

	amountOutMin := GetAmountOutMinDir(pairInfoToken, amountIn, sellTax, "out")
	// amountOutMin := big.NewInt(0)
	var tx *types.Transaction
	if path[1].String() == nativeCoin {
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

	gotAmountOut, _ := AwaitToConfirmTxAndAmounts(tx, client, pairInfoToken, "out")

	// log.Println("you just received", gotAmountOut, "of", pairInfoToken.TokenIn.Symbol, "for", amountIn, "of", pairInfoToken.TokenOut.Symbol, "(", percentage, "% of your tokens)")

	if gotAmountOut.Cmp(big.NewInt(0)) != 0 {
		amounts.amountIn.bigAmount = new(big.Int).Sub(amounts.amountIn.bigAmount, gotAmountOut)
		floatAmountIn, _ := new(big.Float).Quo(new(big.Float).SetInt(gotAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil))).Float64()
		amounts.amountIn.floatAmount -= floatAmountIn
		amounts.amountOut.bigAmount = new(big.Int).Sub(amounts.amountOut.bigAmount, amountIn)
		floatAmount := amounts.amountOut.floatAmount * (float64(percentage) / 100)
		amounts.amountOut.floatAmount -= floatAmount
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

func Buy(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced, amountIn float64) {
	// t0 := time.Now()

	// check if pair is HP and simulate taxes
	buyTax, _ := GetOnlyBuyTaxesAndSellTaxes(pairInfoToken)
	if buyTax > 100 {
		buyTax = 15
	}

	client, chainID := QuerryClient(pairInfoToken)
	defer client.Close()

	path := BuildPathDir(pairInfoToken, "in")
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(pairInfoToken.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(pairInfoToken.ChainName)

	auth := CreateAuth(client, chainID)

	// fmt.Println("BUYING : ", amounts.amountIn.bigAmount)

	// half of my token

	amountInFloat := new(big.Float).Mul(new(big.Float).SetFloat64(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil)))
	amountInBig, _ := amountInFloat.Int(nil)

	// not working return 0

	// amountIn := amounts.amountIn.bigAmount

	//floatAmount should be the percentage of amounts.amountIn.floatAmount

	amountOutMin := GetAmountOutMinDir(pairInfoToken, amountInBig, buyTax, "in")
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

	gotAmountOut, _ := AwaitToConfirmTxAndAmounts(tx, client, pairInfoToken, "in")

	// log.Println("you just received", gotAmountOut, "of", pairInfoToken.TokenIn.Symbol, "for", amountIn, "of", pairInfoToken.TokenOut.Symbol, "(", percentage, "% of your tokens)")

	if gotAmountOut.Cmp(big.NewInt(0)) != 0 {
		amounts.amountIn.bigAmount = new(big.Int).Add(amounts.amountIn.bigAmount, amountInBig)
		floatAmountIn, _ := new(big.Float).Quo(new(big.Float).SetInt(amountInBig), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil))).Float64()
		amounts.amountIn.floatAmount += floatAmountIn
		amounts.amountOut.bigAmount = new(big.Int).Add(amounts.amountOut.bigAmount, gotAmountOut)
		floatAmount, _ := new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenOut.Decimals)), nil))).Float64()

		amounts.amountOut.floatAmount += floatAmount
	} else {
		log.Fatal("You got an error buying")
	}

	// t1 := time.Now()
	// log.Printf("Time to process: %v", t1.Sub(t0))
}

func CallSwapTokenForTokensWithFeeSpe(pairAddress, tokenIn string) {
	t0 := time.Now()
	var amounts Amounts

	concernedPair := QuerryPair(pairAddress)
	log.Printf("============%s=======%s======================\n", concernedPair.TokenOut.Symbol, concernedPair.ChainName)

	isRugged := ChekLiquidityForInToken(concernedPair)
	if isRugged {
		log.Printf("Pair %s is rugged", concernedPair.PairAddress)
		return
	}

	// check if pair is HP and simulate taxes
	buyTax, sellTax := GetOnlyBuyTaxesAndSellTaxes(concernedPair)
	if buyTax < -1 {
		buyTax = 15
	}

	client, chainID := QuerryClient(concernedPair)
	defer client.Close()
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())

	path := BuildPathDirWithIn(concernedPair, tokenIn, "in")
	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(concernedPair.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	log.Printf("Elipse time before auth : %v \n", time.Now().Sub(t0))
	auth := CreateAuthWithNative(client, path, nativeCoin, chainID)
	var amountIn *big.Int

	if path[0].String() == nativeCoin {
		amountIn = auth.Value
		amounts.amountIn.bigAmount = auth.Value
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(auth.Value), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(18)), nil))).Float64()

	} else {
		availableFunds := GetUserAvailableFundsForSpecificToken(client, path)
		log.Printf("You have %s of %.5f \n", tokenIn, availableFunds)
		log.Printf("How much %s do you want to use ? \n", tokenIn)
		var tokenInValue float64
		fmt.Scanln(&tokenInValue)
		tokenInValue = tokenInValue * math.Pow10(concernedPair.TokenIn.Decimals)
		amountIn = big.NewInt(int64(tokenInValue))
		amounts.amountIn.bigAmount = amountIn
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()

	}
	opt := FindingOptimalIn(amountIn, buyTax, concernedPair, auth, path, to, deadline)
	log.Printf("optimal amountIn : %v \n", opt)
	if opt != amountIn {
		amountIn = opt
		amounts.amountIn.bigAmount = amountIn
		amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenIn.Decimals)), nil))).Float64()
	}

	amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")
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
	var gasTax *big.Int
	amounts.amountOut.bigAmount, gasTax = AwaitToConfirmTxAndAmounts(tx, client, concernedPair, "in")
	// if tokenIn != nativeCoin {
	// gets the equivalent amount of tokenIn used to pay gas
	// add it to the amountIn
	// amountIn = amountIn.Add(amountIn, gasPaid)
	// } else {
	// amountIn = amountIn.Add(amountIn, gasPaid)
	// }
	amounts.amountOut.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(concernedPair.TokenOut.Decimals)), nil))).Float64()
	log.Printf("You used a total amount of %s : %.5f | You bought  %.5f of %s \n", tokenIn, amounts.amountIn.floatAmount, amounts.amountOut.floatAmount, concernedPair.TokenOut.Symbol)
	log.Printf("Gas tax paid : %s \n", gasTax)

	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeeded(concernedPair, amounts.amountOut.bigAmount) {
		ApproveSpenderToken(concernedPair)
	}
	// wg := sync.WaitGroup{}
	// wg.Add(1)
	TrackGains(&amounts, concernedPair, sellTax)
	// wg.Wait()

}
