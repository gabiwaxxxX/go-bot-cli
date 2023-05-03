package snipe

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gabiwaxxxX/bot-cli/commonData/SC/UniswapV2Router"
	"github.com/gabiwaxxxX/bot-cli/commonF"
	"github.com/gabiwaxxxX/bot-cli/listing"
)

type SnipeStructure struct {
	Tokens        []listing.Token
	Amounts       Amounts
	RouterAddress string
	ChainName     string
	Taxes         Taxes
	PairAddress   string
	FeeTier       int
}

type Taxes struct {
	BuyTax  int64
	SellTax int64
}

func BuyFromStart(pairAddress string) {
	t0 := time.Now()

	snipeInstance := QuerryPairS(pairAddress, "V2")

	client, chainID := QuerryClientS(snipeInstance.ChainName)
	defer client.Close()

	log.Printf("============%s=======%s======================\n", snipeInstance.Tokens[len(snipeInstance.Tokens)-1].Symbol, snipeInstance.ChainName)

	// checkj if pair is rug
	isRugged := ChekLiquidityForInTokenS(snipeInstance)
	if isRugged {
		log.Printf("Pair %s is rugged", snipeInstance.PairAddress)
		return
	}

	snipeInstance.Taxes.BuyTax, snipeInstance.Taxes.SellTax = GetOnlyBuyTaxesAndSellTaxes(snipeInstance)
	if snipeInstance.Taxes.BuyTax < 0 {
		snipeInstance.Taxes.BuyTax = 10
	}

	// check whether the user wants to In with the already Inputed token or another one ?
	GetInputTokensFromUser(client, &snipeInstance)

	auth := CreateAuthS(client, chainID, snipeInstance)
	opt := FindingOptimalInS(client, snipeInstance.Amounts.amountIn.bigAmount, snipeInstance.Taxes.BuyTax, snipeInstance, auth)
	log.Printf("optimal amountIn : %v \n", opt)
	if opt != snipeInstance.Amounts.amountIn.bigAmount {
		snipeInstance.Amounts.amountIn.bigAmount = opt
		snipeInstance.Amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(snipeInstance.Amounts.amountIn.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeInstance.Tokens[0].Decimals)), nil))).Float64()
	}

	amountOutMin := GetAmountOutMinDirS(client, snipeInstance, snipeInstance.Amounts.amountIn.bigAmount, snipeInstance.Taxes.BuyTax, "in")
	tx := CreateTxBuy(client, snipeInstance, auth, amountOutMin)

	// utils.AwaitToConfirmTx(tx)
	log.Printf("Time to process before sending : %v", time.Now().Sub(t0))
	var gasTax *big.Int
	snipeInstance.Amounts.amountOut.bigAmount, gasTax = AwaitToConfirmTxAndAmountsS(tx, client, snipeInstance, "in")

	snipeInstance.Amounts.amountOut.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(snipeInstance.Amounts.amountOut.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeInstance.Tokens[len(snipeInstance.Tokens)-1].Decimals)), nil))).Float64()
	log.Printf("You used a total amount of %s : %.5f | You bought  %.5f of %s \n", snipeInstance.Tokens[0].Symbol, snipeInstance.Amounts.amountIn.floatAmount, snipeInstance.Amounts.amountOut.floatAmount, snipeInstance.Tokens[len(snipeInstance.Tokens)-1].Symbol)
	log.Printf("Gas tax paid : %s \n", gasTax)

	t1 := time.Now()
	log.Printf("Time to process: %v", t1.Sub(t0))
	if CheckIfApproveIsNeededS(snipeInstance, snipeInstance.Amounts.amountOut.bigAmount) {
		ApproveSpenderTokenS(snipeInstance)
	}
	// wg := sync.WaitGroup{}
	// wg.Add(1)
	TrackGainsS(&snipeInstance)
	// wg.Wait()
}

func GetInputTokensFromUser(client *ethclient.Client, snipeI *SnipeStructure) {

	availableFunds := GetUserAvailableFundsForInToken(client, *snipeI)

	log.Printf("You have %s of %.5f \n", snipeI.Tokens[0].Symbol, availableFunds)
	log.Println("Do you want to buy with this token ? (y/n)")
	var answer string
	fmt.Scanln(&answer)
	if answer == "n" {
		GetUserNewTokenIn(client, snipeI)
	} else {
		GetAmountIn(snipeI)
	}

}

func GetUserNewTokenIn(client *ethclient.Client, snipeI *SnipeStructure) {

	log.Println("Give me the Symbol of the token you want to buy with")
	var tokenSymbol string
	fmt.Scanln(&tokenSymbol)
	tokenAddress := listing.GetUniqueToken(snipeI.ChainName, tokenSymbol)
	newTokenInfo := listing.GetTokenInfos(client, snipeI.ChainName, tokenAddress)

	//set newTokenInfo in snipeI.Tokens[0] and keep
	snipeI.Tokens = AddNewTokenInToTokens(snipeI.Tokens, newTokenInfo)

	availableFunds := GetUserAvailableFundsForInToken(client, *snipeI)
	log.Printf("You have %s of %.5f \n", snipeI.Tokens[0].Symbol, availableFunds)
	GetAmountIn(snipeI)

}

func GetAmountIn(snipeI *SnipeStructure) {
	log.Printf("How much %s do you want to use ? \n", snipeI.Tokens[0].Symbol)
	var tokenInValue float64
	fmt.Scanln(&tokenInValue)
	tokenInValue = tokenInValue * math.Pow10(snipeI.Tokens[0].Decimals)
	amountIn := big.NewInt(int64(tokenInValue))
	snipeI.Amounts.amountIn.bigAmount = amountIn
	snipeI.Amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(amountIn), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeI.Tokens[0].Decimals)), nil))).Float64()
}

func CreateTxBuy(client *ethclient.Client, snipeI SnipeStructure, auth *bind.TransactOpts, amountOutMin *big.Int) *types.Transaction {
	to := commonF.GetUserInfo().FromAddress
	deadline := big.NewInt(time.Now().Add(5 * time.Minute).Unix())
	path := BuildPathDirS(snipeI, "in")
	nativeCoin := listing.GetNativeTokenForChain(snipeI.ChainName)

	CheckBuyTokenAllowance(snipeI, snipeI.Amounts.amountIn.bigAmount)

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// auth.GasLimit = 0

	// log.Printf("Auth:", auth)

	var input []byte
	if path[0].String() == nativeCoin {
		input = PrepareRawData("swapExactETHForTokensSupportingFeeOnTransferTokens", snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
	} else {
		input = PrepareRawData("swapExactTokensForTokensSupportingFeeOnTransferTokens", snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
	}
	to1 := common.HexToAddress(snipeI.RouterAddress)

	var msg ethereum.CallMsg
	if path[0].String() == nativeCoin {

		msg = ethereum.CallMsg{
			From:     auth.From,
			To:       &to1,
			Gas:      0,
			GasPrice: gasPrice,
			Value:    snipeI.Amounts.amountIn.bigAmount,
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
	// log.Fatalf("Just testing ")

	auth.GasLimit = estimatedGas
	auth.GasLimit = auth.GasLimit * 110 / 100

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}
	if path[0].String() == nativeCoin {
		tx, err := router.SwapExactETHForTokensSupportingFeeOnTransferTokens(auth, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
		return tx
	} else {
		tx, err := router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
		return tx

	}

}

//

func PrepareRawData(functionName string, amountIn *big.Int, amountOutMin *big.Int, path []common.Address, to common.Address, deadline *big.Int) []byte {

	UniswapV2RouterABI, err := abi.JSON(strings.NewReader(UniswapV2Router.UniswapV2RouterABI))
	if err != nil {
		log.Fatal(err)
	}

	var packedData []byte
	method, ok := UniswapV2RouterABI.Methods[functionName]
	if !ok {
		fmt.Println("Error packing data")
	}

	switch functionName {
	case "swapExactETHForTokensSupportingFeeOnTransferTokens":
		// Pack data for the swapExactETHForTokensSupportingFeeOnTransferTokens function

		packedData, err = UniswapV2RouterABI.Pack(method.Name, amountOutMin, path, to, deadline)
	case "swapExactTokensForTokensSupportingFeeOnTransferTokens":
		// Pack data for the swapExactTokensForTokensSupportingFeeOnTransferTokens function
		packedData, err = UniswapV2RouterABI.Pack(method.Name, amountIn, amountOutMin, path, to, deadline)
	case "SwapExactTokensForETHSupportingFeeOnTransferTokens":
		// Pack data for the swapExactTokensForTokensSupportingFeeOnTransferTokens function
		packedData, err = UniswapV2RouterABI.Pack(method.Name, amountIn, amountOutMin, path, to, deadline)
	default:
		log.Fatalf("Unsupported function name: %s", functionName)
	}

	if err != nil {
		fmt.Println("Error packing data")
		log.Fatal(err)
	}

	return packedData
}
