package listing

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func GetHTMl(url string) *http.Response {
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	if res.StatusCode != 200 {
		// log.Printf("wallet scrapper GetHTMl => status code error: %d %s", res.StatusCode, res.Status)
		// log.Println("url : ", url)
		log.Printf("can't get wallet scrapper")
		return nil
		// log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}
	return res

}

func GetFromInfo(chain, address string) string {
	pathFile := "./commonData/listing/data/" + chain + "/blockExplorer.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var blockExplorer BlockExplorer
	json.Unmarshal([]byte(byteValue), &blockExplorer)
	tokenInfo := strings.Replace(blockExplorer.Txs, "0x", address, -1)
	return tokenInfo
}

func GetTokenInfo(chain, address string) string {
	pathFile := "./commonData/listing/data/" + chain + "/blockExplorer.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var blockExplorer BlockExplorer
	json.Unmarshal([]byte(byteValue), &blockExplorer)
	tokenInfo := strings.Replace(blockExplorer.Token, "0x", address, -1)
	return tokenInfo
}

func ScrapEtherscanOwnerWallet(chain, address string) map[string]int {
	url := GetFromInfo(chain, address)
	// log.Println("User infos : ", url)
	res := GetHTMl(url)
	if res == nil {
		return nil
	}
	defer res.Body.Close()

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	var table *goquery.Selection

	if chain == "ETH" {
		// if chain == "ETH" || chain == "ARBITRUM" {
		table = doc.Find("#ContentPlaceHolder1_divTransactions > div.table-responsive > table > tbody")
	} else {
		table = doc.Find("#paywall_mask > table > tbody")
	}

	var txsMethod []string
	table.Find("tr").Each(func(i int, s *goquery.Selection) {

		s.Find("td").Each(func(i int, s *goquery.Selection) {
			switch i {
			case 2:
				txsMethod = append(txsMethod, s.Text())
			}

		})

	})
	var txsUniqueMethod map[string]int
	txsUniqueMethod = make(map[string]int)
	for _, tx := range txsMethod {
		txsUniqueMethod[tx]++
	}
	// present result

	// log.Println("txsMethod : ", txsMethod)
	return txsUniqueMethod

}

func ScrapNbrOfHolders(chain, tokenAddress string) int {
	url := GetTokenInfo(chain, tokenAddress)
	// log.Println("User infos : ", url)
	res := GetHTMl(url)
	if res == nil {
		return 0
	}
	defer res.Body.Close()

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	// #ContentPlaceHolder1_tr_tokenHolders > div > div.col-md-8 > div > div
	var nbrHolders *goquery.Selection
	// if chain == "ETH" || chain == "ARBITRUM" {
	if chain == "ETH" {
		nbrHolders = doc.Find("#ContentPlaceHolder1_tr_tokenHolders > div")
	} else {
		nbrHolders = doc.Find("#ContentPlaceHolder1_tr_tokenHolders > div > div.col-md-8 > div > div")

	}
	nbrHoldersText := nbrHolders.Text()
	// 3 addresses => 3
	// \n4\n => 4
	nbrHoldersText = strings.Replace(nbrHoldersText, " addresses", "", -1)
	nbrHoldersText = strings.Replace(nbrHoldersText, ",", "", -1)

	nbrHoldersText = strings.Replace(nbrHoldersText, "\n", "", -1)

	nbrHoldersText = strings.Replace(nbrHoldersText, " ", "", -1)

	// make it int

	nbrHoldersInt := 0
	nbrHoldersInt, err = strconv.Atoi(nbrHoldersText)
	if err != nil {
		return 0
	}
	return nbrHoldersInt

}
