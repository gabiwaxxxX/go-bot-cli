package snipe

import (
	"context"
	"io/ioutil"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gabiwaxxxX/bot-cli/commonF"
)

type FunctionOutputsInt struct {
	BuyResult    *big.Int   "json:\"buyResult\""
	TokenBalance *big.Int   "json:\"tokenBalance\""
	SellResult   *big.Int   "json:\"sellResult\""
	BuyCost      *big.Int   "json:\"buyCost\""
	SellCost     *big.Int   "json:\"sellCost\""
	Amounts      []*big.Int "json:\"amounts\""
}

func GetOnlyBuyTaxesAndSellTaxes(snipeI SnipeStructure) (int64, int64) {
	amount := big.NewInt(10000000000000000)
	outputs, err := SimulateHoneyPotAndGetInternalTaxes3(snipeI)
	if err != nil {
		log.Fatal("Error while getting taxes", "err", err)
		return 0, 0
	}

	one := big.NewFloat(1)

	buyTaxDiv := new(big.Float).Quo(new(big.Float).SetInt(outputs.BuyResult), new(big.Float).SetInt(outputs.Amounts[len(outputs.Amounts)-1]))
	buyTaxDiv.Sub(one, buyTaxDiv)
	buyTaxDiv.Mul(buyTaxDiv, big.NewFloat(100))
	log.Printf("buyTaxDiv %.5f", buyTaxDiv)

	sellTaxDiv := new(big.Float).Quo(new(big.Float).SetInt(outputs.SellResult), new(big.Float).SetInt(amount))
	sellTaxDiv.Sub(one, sellTaxDiv)
	sellTaxDiv.Mul(sellTaxDiv, big.NewFloat(100))
	sellTaxDiv.Sub(sellTaxDiv, buyTaxDiv)
	log.Printf("sellTaxDiv %.5f", sellTaxDiv)

	buyTax, _ := buyTaxDiv.Int64()
	sellTax, _ := sellTaxDiv.Int64()

	return buyTax, sellTax

}

func SimulateHoneyPotAndGetInternalTaxes3(snipeI SnipeStructure) (FunctionOutputsInt, error) {
	amount := big.NewInt(10000000000000000)
	// time1 := time.Now()
	ctx := context.Background()
	client, _ := QuerryClientS(snipeI.ChainName)
	defer client.Close()
	routerContractAddress := common.HexToAddress(snipeI.RouterAddress)
	var targetContractAddress common.Address
	honeyPotCheckerFile, err := ioutil.ReadFile("./commonData/SC/Vyper_contract/Vyper_contract_1.json")
	if err != nil {
		log.Println("Error while reading HoneyPotCheck.json", "err", err)
		return FunctionOutputsInt{}, err
	}
	switch snipeI.ChainName {
	case "BSC":
		targetContractAddress = common.HexToAddress("0x5834cC0D87Ac7FeCE6eB28c4a881A7EFa08c5A22")
	case "ETH":
		targetContractAddress = common.HexToAddress("0x5a9fa3ab3f0747830a8b1b8813514bf5ca5dd97d")
	case "MATIC":
		targetContractAddress = common.HexToAddress("0x11786b639431778FaC0D5eBF4Db727C77519d8f3")
	case "ARBITRUM":
		targetContractAddress = common.HexToAddress("0xB57889B6868892B7e1Db43a20Cd82d4f7e578BD1")
	case "AVAX":
		targetContractAddress = common.HexToAddress("0xfb4147dE76aa455f1b34b9919dFf7889A765AeD5")
	case "FTM":
		targetContractAddress = common.HexToAddress("0xD7a25A571d3db5639E3d5C8E6428995199A8dAfe")
	case "BASE":
		targetContractAddress = common.HexToAddress("0x367303dD22289aBb53D6c2695999F5Ed65731756")
	default:
		targetContractAddress = common.HexToAddress("0x5a9fa3ab3f0747830a8b1b8813514bf5ca5dd97d")
	}
	targetToken := common.HexToAddress(snipeI.Tokens[len(snipeI.Tokens)-1].Address)
	buyToken := common.HexToAddress(snipeI.Tokens[len(snipeI.Tokens)-2].Address)

	honeyPotCheckerABI, err := abi.JSON(strings.NewReader(string(honeyPotCheckerFile)))
	if err != nil {
		log.Println("Error while reading abi", "err", err)
		return FunctionOutputsInt{}, err
	}

	method := honeyPotCheckerABI.Methods["honeyCheck"]
	input, err := honeyPotCheckerABI.Pack(method.Name, buyToken, targetToken, routerContractAddress)
	if err != nil {
		log.Println("Error while packing input", "err", err)
		return FunctionOutputsInt{}, err
	}

	if err != nil {
		log.Println("Error while packing input", "err", err)
		return FunctionOutputsInt{}, err
	}

	msg := ethereum.CallMsg{
		From:  commonF.GetUserInfo().FromAddress,
		To:    &targetContractAddress,
		Value: amount,
		Data:  input,
	}

	result, err := client.CallContract(ctx, msg, nil)
	if err != nil {
		log.Fatal("Got an error calling ", err)
		return FunctionOutputsInt{}, err
	}
	// log.Println("result", result)
	decoded, err := honeyPotCheckerABI.Unpack(method.Name, result)
	if err != nil {

		log.Println("Error while unpacking result", "err", err)
	}

	var params FunctionOutputsInt = decoded[0].(struct {
		BuyResult    *big.Int   "json:\"buyResult\""
		TokenBalance *big.Int   "json:\"tokenBalance\""
		SellResult   *big.Int   "json:\"sellResult\""
		BuyCost      *big.Int   "json:\"buyCost\""
		SellCost     *big.Int   "json:\"sellCost\""
		Amounts      []*big.Int "json:\"amounts\""
	})

	var outputs FunctionOutputsInt
	outputs.BuyResult = params.BuyResult
	outputs.TokenBalance = params.TokenBalance
	outputs.SellResult = params.SellResult
	outputs.BuyCost = params.BuyCost
	outputs.SellCost = params.SellCost
	outputs.Amounts = params.Amounts

	// log.Println("buyGasCost", outputs.BuyCost, "units")
	// log.Println("sellGasCost", outputs.SellCost, "units")
	// log.Println("==========================")
	// time2 := time.Now()
	// log.Println("time", time2.Sub(time1))

	return outputs, nil

}
