package listing

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func GetHTMl(url string) *http.Response {
	// Create a custom HTTP client
	client := &http.Client{}

	// Create a new HTTP request with custom headers
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("Error creating request:", err)
	}

	// Set headers
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")
	// Add other headers if needed, e.g., Referer, Authorization, etc.

	// Send the request
	res, err := client.Do(req)
	if err != nil {
		log.Fatal("Error making HTTP request:", err)
	}

	// Check the response status code
	if res.StatusCode != http.StatusOK {
		log.Printf("status code error: %d %s", res.StatusCode, res.Status)
		log.Println("url :", url)
		log.Fatalf("Unable to fetch the HTML")
		return nil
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

func GetFromInfoAddy(chain, address string) string {
	pathFile := "./commonData/listing/data/" + chain + "/blockExplorer.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var blockExplorer BlockExplorer
	json.Unmarshal([]byte(byteValue), &blockExplorer)
	tokenInfo := strings.Replace(blockExplorer.Address, "0x", address, -1)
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

func ScrapEtherscanOwnerWallet(chain, address string) (int, map[string]int) {
	url := GetFromInfo(chain, address)
	// log.Println("User infos : ", url)
	res := GetHTMl(url)
	if res == nil {
		return 0, nil
	}
	defer res.Body.Close()

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	var totalTransactionP *goquery.Selection
	totalTransactionP = doc.Find("#ContentPlaceHolder1_divDataInfo > div > div:nth-child(1) > span")
	// log.Println("total transaction => ", totalTransactionP.Text())

	re := regexp.MustCompile(`A total of ([\d,]+) transactions found`)

	// Find all matches
	matches := re.FindAllStringSubmatch(totalTransactionP.Text(), -1)

	var transactions []int
	for _, match := range matches {
		// Remove commas and convert to integer
		numberStr := strings.ReplaceAll(match[1], ",", "")
		number, err := strconv.Atoi(numberStr)
		if err != nil {
			fmt.Println("Error converting number:", err)
			continue
		}
		transactions = append(transactions, number)
	}
	var numberOfTransactions = 0
	if len(transactions) > 0 {
		numberOfTransactions = transactions[0]
	}

	// Print results
	// fmt.Println("Extracted transactions:", transactions[0])

	var table *goquery.Selection

	table = doc.Find("#ContentPlaceHolder1_divTransactions > div.table-responsive > table > tbody")
	// table = doc.Find("#paywall_mask > table > tbody")

	// log.Println("table", table)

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
	return numberOfTransactions, txsUniqueMethod
}

func ScrapFirstTxOfOwnerWallet(chain, address string) string {
	url := GetFromInfoAddy(chain, address)
	// log.Println("User infos : ", url)
	res := GetHTMl(url)
	if res == nil {
		return ""
	}
	defer res.Body.Close()

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	spanOfFirstTxMomentValue := doc.Find("#ContentPlaceHolder1_divSummary > div.row.g-3.mb-4 > div:nth-child(2) > div > div > div:nth-child(3) > div > a:nth-child(5) > span").Text()
	log.Println("spanOfFirstTxMomentValue : ", spanOfFirstTxMomentValue)
	return spanOfFirstTxMomentValue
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
	nbrHolders = doc.Find("#ContentPlaceHolder1_tr_tokenHolders > div")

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
