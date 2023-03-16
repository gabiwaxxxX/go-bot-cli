package snipe

// func BuyFromStaartV3(pairAddress string) {
// 	t0 := time.Now()

// 	snipeInstance := QuerryPairS(pairAddress, "V3")

// 	client, chainID := QuerryClientS(snipeInstance.ChainName)
// 	defer client.Close()

// 	log.Printf("============%s=======%s======================\n", snipeInstance.Tokens[len(snipeInstance.Tokens)-1].Symbol, snipeInstance.ChainName)

// 	// checkj if pair is rug
// 	isRugged := ChekLiquidityForInTokenS(snipeInstance)
// 	if isRugged {
// 		log.Printf("Pair %s is rugged", snipeInstance.PairAddress)
// 		return
// 	}

// 	// HP checker to be addapted to V3

// 	// snipeInstance.Taxes.BuyTax, snipeInstance.Taxes.SellTax = GetOnlyBuyTaxesAndSellTaxes(snipeInstance)
// 	// if snipeInstance.Taxes.BuyTax < 0 {
// 	// 	snipeInstance.Taxes.BuyTax = 10
// 	// }

// 	snipeInstance.Taxes.BuyTax = 10
// 	snipeInstance.Taxes.SellTax = 10

// 	GetInputTokensFromUser(client, &snipeInstance)
// 	auth := CreateAuthS(client, chainID, snipeInstance)

// 	// optimal amount in to be adapted to V3

// 	// opt := FindingOptimalInS(client, snipeInstance.Amounts.amountIn.bigAmount, snipeInstance.Taxes.BuyTax, snipeInstance, auth)
// 	// log.Printf("optimal amountIn : %v \n", opt)
// 	// if opt != snipeInstance.Amounts.amountIn.bigAmount {
// 	// 	snipeInstance.Amounts.amountIn.bigAmount = opt
// 	// 	snipeInstance.Amounts.amountIn.floatAmount, _ = new(big.Float).Quo(new(big.Float).SetInt(snipeInstance.Amounts.amountIn.bigAmount), new(big.Float).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(snipeInstance.Tokens[0].Decimals)), nil))).Float64()
// 	// }
// }
