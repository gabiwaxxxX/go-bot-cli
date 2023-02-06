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
	tokenInfo := strings.Replace(blockExplorer.Address, "0x", address, -1)
	return tokenInfo
}

func ScrapEtherscanOwnerWallet(chain, address string) {
	url := GetFromInfo(chain, address)
	log.Println("User infos : ", url)
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}

	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	table := doc.Find("table-responsive mb-2 mb-md-0")
	tbody := table.Find("tbody")
	tbody.Find("tr").Each(func(i int, s *goquery.Selection) {
		// For each item found, get the band and title
		band := s.Find("td").Text()
		bandA := s.Find("a").Text()
		log.Println("BAND ", band)
		log.Println("BAND A", bandA)
	})
}
