package snipe

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func TrackGains(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced, sellTax int64) {
	log.Println("tracking gains")
	go readInput(amounts, pairInfoToken)
	bigFloatPercentatge := new(big.Float).Quo(new(big.Float).SetInt(big.NewInt(sellTax)), new(big.Float).SetInt(big.NewInt(100)))

	for ok := true; ok; ok = true {
		if amounts.amountOut.bigAmount.Cmp(big.NewInt(0)) == 0 {
			log.Println("amount out is 0")
			break
		}
		if amounts.amountIn.floatAmount > 0 {
			expectedAmountOut := CheckExpectedAmountOut(pairInfoToken, amounts.amountOut.bigAmount, "out")
			// expectedAmountOut - sellTax %
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(sellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil)))
			// expectedAmountOutFloat - sellTax %
			// fmt.Println("expectedAmountOutFloat", expectedAmountOutFloat)
			expectedAmountOutFloat = new(big.Float).Sub(expectedAmountOutFloat, new(big.Float).Mul(expectedAmountOutFloat, bigFloatPercentatge))
			// fmt.Println("expectedAmountOutFloat - sellTax %", expectedAmountOutFloat)
			gain_not_string := new(big.Float).Mul(new(big.Float).Sub(new(big.Float).Quo(big.NewFloat(0).SetInt(expectedAmountOut), big.NewFloat(0).SetInt(amounts.amountIn.bigAmount)), big.NewFloat(1)), big.NewFloat(100))
			// log.Println(amounts.amountIn.floatAmount, "========>", expectedAmountOutFloat.String(), " ======  gains ", gainPercentage, "%")
			log.Printf("%.5f ========> %.5f ======  gains %.2f %%\n", amounts.amountIn.floatAmount, expectedAmountOutFloat, gain_not_string)

			// if gain_not_string.Cmp(big.NewFloat(10)) == 1 {
			// 	log.Println("gains are more than 10 %, selling half ... testing ")
			// 	SellToken(amounts, pairInfoToken, 50)
			// }
			if gain_not_string.Cmp(big.NewFloat(100)) == 1 {
				log.Println("gains are more than 100%, selling half")
				SellToken(amounts, pairInfoToken, 50)
			}
			if gain_not_string.Cmp(big.NewFloat(-98)) == -1 {
				isRugged := ChekLiquidityForInToken(pairInfoToken)
				if isRugged {
					log.Printf("Got rugged sorry sir ...")
					break
				}

			}
			time.Sleep(time.Second * 1)
		}
		if amounts.amountIn.floatAmount < 0 {
			realisedGains := -amounts.amountIn.floatAmount

			expectedAmountOut := CheckExpectedAmountOut(pairInfoToken, amounts.amountOut.bigAmount, "out")
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(sellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(pairInfoToken.TokenIn.Decimals)), nil)))
			expectedAmountOutFloat = new(big.Float).Sub(expectedAmountOutFloat, new(big.Float).Mul(expectedAmountOutFloat, bigFloatPercentatge))

			log.Printf("Realised gains : %.5f of %v \n", realisedGains, pairInfoToken.TokenIn.Symbol)
			log.Printf("Unrealised gains : %.5f ======  gains\n", expectedAmountOutFloat)
			time.Sleep(time.Second * 1)
		}

	}
}
func readInput(amounts *Amounts, pairInfoToken listing.PairTokenAdvanced) {
	reader := bufio.NewReader(os.Stdin)
	for {
		input, _, err := reader.ReadLine()
		if err != nil {
			fmt.Printf("could not process input %v\n", input)
		}
		var amountIn float64
		if strings.Contains(string(input), "buy") {
			amountIn, _ = strconv.ParseFloat(strings.Split(string(input), " ")[1], 64)
			Buy(amounts, pairInfoToken, amountIn)
		}
		switch string(input) {
		case "sell":
			fmt.Println("selling your amount of tokens")
			SellToken(amounts, pairInfoToken, 100)
		// case "s":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		// case "S":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		case "half":
			fmt.Println("half your amount of tokens")
			SellToken(amounts, pairInfoToken, 50)

		}
	}
}

func FindingOptimalIn(amountIn *big.Int, buyTax int64, concernedPair listing.PairTokenAdvanced, auth *bind.TransactOpts, path []common.Address, to common.Address, deadline *big.Int) *big.Int {
	ctx := context.Background()
	client, _ := QuerryClient(concernedPair)
	defer client.Close()

	abiRouter, err := abi.JSON(strings.NewReader(UniswapV2Router.UniswapV2RouterABI))
	if err != nil {
		log.Printf("could not parse abi %v", err)
	}

	method1, err := abiRouter.MethodById(common.Hex2Bytes("b6f9de95"))
	if err != nil {
		log.Printf("could not parse method %v", err)
	}
	method2, err := abiRouter.MethodById(common.Hex2Bytes("5c11d795"))
	if err != nil {
		log.Printf("could not parse method %v", err)
	}
	nativeCoin := listing.GetNativeTokenForChain(concernedPair.ChainName)

	// Lower and upper bounds for binary search
	lowerBound := big.NewInt(0)
	upperBound := amountIn

	amountOutMin := GetAmountOutMinDir(concernedPair, amountIn, buyTax, "in")

	if path[0].String() == nativeCoin {
		//test if the amountIn is enough to buy the token
		value := amountIn
		data, err := method1.Inputs.Pack(amountOutMin, path, to, deadline)
		if err != nil {
			log.Printf("could not pack data %v", err)
		}

		_, err = client.EstimateGas(ctx, ethereum.CallMsg{
			From:  auth.From,
			To:    &to,
			Value: value,
			Data:  data,
		})
		if err == nil {
			return amountIn
		}
		for lowerBound.Cmp(upperBound) < 0 {
			// Calculate the middle value of lowerBound and upperBound
			mid := new(big.Int).Add(lowerBound, upperBound)
			mid.Div(mid, big.NewInt(2))

			amountOutMin := GetAmountOutMinDir(concernedPair, mid, buyTax, "in")
			value := mid
			data, err := method1.Inputs.Pack(amountOutMin, path, to, deadline)
			if err != nil {
				log.Printf("could not pack data %v", err)
			}

			estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
				From:  auth.From,
				To:    &to,
				Value: value,
				Data:  data,
			})
			if err != nil {
				log.Printf("could not estimate gas %v", err)
				upperBound = mid
				continue
			}
			log.Printf("estimated gas %v", estimatedGas)
			lowerBound = mid
		}
	} else {

		//test if the amountIn is enough to buy the token
		data, err := method2.Inputs.Pack(amountIn, amountOutMin, path, to, deadline)
		if err != nil {
			log.Printf("could not pack data %v", err)
		}

		_, err = client.EstimateGas(ctx, ethereum.CallMsg{
			From: auth.From,
			To:   &to,
			Data: data,
		})
		if err == nil {
			return amountIn
		}
		for lowerBound.Cmp(upperBound) < 0 {
			// Calculate the middle value of lowerBound and upperBound
			mid := new(big.Int).Add(lowerBound, upperBound)
			mid.Div(mid, big.NewInt(2))

			amountOutMin := GetAmountOutMinDir(concernedPair, mid, buyTax, "in")
			data, err := method2.Inputs.Pack(mid, amountOutMin, path, to, deadline)

			if err != nil {
				log.Printf("could not pack data %v", err)
			}

			estimatedGas, err := client.EstimateGas(ctx, ethereum.CallMsg{
				From: auth.From,
				To:   &to,
				Data: data,
			})
			if err != nil {
				log.Printf("could not estimate gas %v", err)
				upperBound = mid
				continue
			}
			log.Printf("estimated gas %v", estimatedGas)
			lowerBound = mid
		}

	}

	return lowerBound
}
