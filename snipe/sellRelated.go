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
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

func TrackGainsS(snipeI *SnipeStructure) {
	log.Println("tracking gains")
	go readInputS(snipeI)
	counter := 0

	for ok := true; ok; ok = true {
		if snipeI.Amounts.amountOut.bigAmount.Cmp(big.NewInt(0)) == 0 {
			log.Println("amount out is 0")
			break
		}
		if snipeI.Amounts.amountIn.floatAmount > 0 {
			expectedAmountOut := CheckExpectedAmountOutS(*snipeI, "out")
			// expectedAmountOut - sellTax %
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(snipeI.Taxes.SellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil)))
			gain_not_string := new(big.Float).Mul(new(big.Float).Sub(new(big.Float).Quo(big.NewFloat(0).SetInt(expectedAmountOut), big.NewFloat(0).SetInt(snipeI.Amounts.amountIn.bigAmount)), big.NewFloat(1)), big.NewFloat(100))
			// log.Println(amounts.amountIn.floatAmount, "========>", expectedAmountOutFloat.String(), " ======  gains ", gainPercentage, "%")
			log.Printf("%.5f ========> %.5f ======  gains %.2f %%\n", snipeI.Amounts.amountIn.floatAmount, expectedAmountOutFloat, gain_not_string)

			if gain_not_string.Cmp(big.NewFloat(100)) == 1 {
				log.Println("gains are more than 100%, selling half")
				SellTokenS(snipeI, 50)
			}
			if gain_not_string.Cmp(big.NewFloat(-98)) == -1 {
				isRugged := ChekLiquidityForInTokenS(*snipeI)
				if isRugged {
					log.Printf("Got rugged sorry sir ...")
					log.Printf("Trying to rescue you ....")
					SellTokenS(snipeI, 100)
					break
				}

			}
			time.Sleep(time.Second * 1)
		}
		if snipeI.Amounts.amountIn.floatAmount < 0 {
			realisedGains := -snipeI.Amounts.amountIn.floatAmount

			expectedAmountOut := CheckExpectedAmountOutS(*snipeI, "out")
			expectedAmountOut = new(big.Int).Sub(expectedAmountOut, new(big.Int).Div(new(big.Int).Mul(expectedAmountOut, big.NewInt(snipeI.Taxes.SellTax)), big.NewInt(100)))
			expectedAmountOutFloat := new(big.Float).Quo(new(big.Float).SetInt(expectedAmountOut), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil)))

			log.Printf("Realised gains : %.5f of %v \n", realisedGains, snipeI.Tokens[0].Symbol)
			log.Printf("Unrealised gains : %.5f ======  gains\n", expectedAmountOutFloat)
			time.Sleep(time.Second * 1)
		}
		counter++
		if counter%60 == 0 {
			log.Println("checking liquidity")
			isRugged := ChekLiquidityForInTokenS(*snipeI)
			if isRugged {
				log.Printf("Got rugged sorry sir ...")
				log.Printf("Trying to rescue you ....")
				SellTokenS(snipeI, 100)

				break
			}
			snipeI.Taxes.BuyTax, snipeI.Taxes.SellTax = GetOnlyBuyTaxesAndSellTaxes(*snipeI)

		}
	}
}
func readInputS(snipeI *SnipeStructure) {
	reader := bufio.NewReader(os.Stdin)
	for {
		input, _, err := reader.ReadLine()
		if err != nil {
			fmt.Printf("could not process input %v\n", input)
		}
		var amountIn float64
		if strings.Contains(string(input), "buy") {
			amountIn, _ = strconv.ParseFloat(strings.Split(string(input), " ")[1], 64)
			BuyS(snipeI, amountIn)
		}
		switch string(input) {
		case "sell":
			fmt.Println("selling your amount of tokens")
			SellTokenS(snipeI, 100)
		// case "s":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		// case "S":
		// 	fmt.Println("selling your amount of tokens fast ")
		// 	SellTokensExpress(path)
		case "half":
			fmt.Println("half your amount of tokens")
			SellTokenS(snipeI, 50)

		}
	}
}

func FindingOptimalInS(client *ethclient.Client, amountIn *big.Int, buyTax int64, snipeI SnipeStructure, auth *bind.TransactOpts) *big.Int {
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())
	path := BuildPathDirS(snipeI, "in")

	ctx := context.Background()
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
	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

	// Lower and upper bounds for binary search
	lowerBound := big.NewInt(0)
	upperBound := amountIn

	amountOutMin := GetAmountOutMinDirS(client, snipeI, amountIn, buyTax, "in")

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

			amountOutMin := GetAmountOutMinDirS(client, snipeI, mid, buyTax, "in")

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

			amountOutMin := GetAmountOutMinDirS(client, snipeI, mid, buyTax, "in")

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
