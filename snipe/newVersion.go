package snipe

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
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

	router, err := UniswapV2Router.NewUniswapV2Router(common.HexToAddress(snipeI.RouterAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	auth.GasLimit = 0

	log.Printf("Auth:", auth)

	var input []byte
	if path[0].String() == nativeCoin {
		tx1, err := router.SwapExactETHForTokensSupportingFeeOnTransferTokens(auth, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
		input = tx1.Data()
	} else {
		tx1, err := router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(auth, snipeI.Amounts.amountIn.bigAmount, amountOutMin, path, to, deadline)
		if err != nil {
			log.Fatal(err)
		}
		input = tx1.Data()
	}
	to1 := common.HexToAddress(snipeI.RouterAddress)

	msg := ethereum.CallMsg{
		From:     auth.From,
		To:       &to1,
		Gas:      0,
		GasPrice: gasPrice,
		Value:    snipeI.Amounts.amountIn.bigAmount,
		Data:     input,
	}

	estimatedGas, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		log.Fatalf("Failed to estimate gas: %v", err)
	}
	log.Fatalf("Just testing ")

	auth.GasLimit = estimatedGas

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
	// Define the input parameter types for both functions
	// inputParams := abi.Arguments{
	// 	{
	// 		Type: abi.Uint256Ty,
	// 	},
	// 	{
	// 		Type: abi.SliceTy,
	// 	},
	// 	{
	// 		Type: abi.AddressTy,
	// 	},
	// 	{
	// 		Type: abi.Uint256Ty,
	// 	},
	// }

	var packedData []byte
	var err error

	switch functionName {
	case "swapExactETHForTokensSupportingFeeOnTransferTokens":
		// Pack data for the swapExactETHForTokensSupportingFeeOnTransferTokens function
		packedData, err = inputParams.Pack(amountOutMin, path, to, deadline)
	case "swapExactTokensForTokensSupportingFeeOnTransferTokens":
		// Pack data for the swapExactTokensForTokensSupportingFeeOnTransferTokens function
		packedData, err = inputParams.Pack(amountIn, amountOutMin, path, to, deadline)
	default:
		log.Fatalf("Unsupported function name: %s", functionName)
	}

	if err != nil {
		fmt.Println("Error packing data")
		log.Fatal(err)
	}

	return packedData
}
