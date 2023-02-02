package listing

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func GetHTMl(url string) *http.Response {
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	if res.StatusCode != 200 {
		log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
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

func ScrapEtherscanOwnerWallet(chain, address string) {
	url := GetFromInfo(chain, address)
	log.Println("User infos : ", url)
	res := GetHTMl(url)
	defer res.Body.Close()

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	table := doc.Find("#paywall_mask > table > tbody")
	table.Find("tr").Each(func(i int, s *goquery.Selection) {
		log.Println("i : ", i)
		// For each item found, get the band and title
		band := s.Find("td").Text()
		// bandA := s.Find("a").Text()
		log.Println("BAND ", band)
		// log.Println("BAND A", bandA)
	})

	// tbody := table.Find("tbody")

}
