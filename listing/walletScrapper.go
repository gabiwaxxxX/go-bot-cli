package listing

import (
	"log"
	"net/http"

	"github.com/PuerkitoBio/goquery"
)

func ScrapEtherscanOwnerWallet(chain, address string) {
	res, err := http.Get("https://etherscan.io/address/0x1d9fb27d6103336c9f31ad0c32d3db0ad5f322da")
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

	table := doc.Find("table table-hover")
	log.Println(table.Text())
	table.Find("tr").Each(func(i int, s *goquery.Selection) {
		// For each item found, get the band and title
		band := s.Find("td").Text()
		log.Println(band)
	})
}
