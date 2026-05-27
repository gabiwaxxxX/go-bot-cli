package dip_tracking

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

const url2 = "https://app.geckoterminal.com/api/p1/pools?include=dex%2Cdex.network%2Cpool_metric%2Ctokens&include_network_metrics=true"

const url1 = "https://app.geckoterminal.com/api/p1/search?"

type Notifier func(DipAlert)

func DipTracking(notify Notifier) {
	base, err := url.Parse(url2)
	if err != nil {
		log.Println("Cannot parse URL: ", err)
	}

	for {

		pageNum := 1

		params := url.Values{}
		params.Add("page", strconv.Itoa(pageNum))
		unescaped, _ := url.QueryUnescape("dex%2Cdex.network%2Cpool_metric%2Ctokens")
		params.Add("include", unescaped)
		params.Add("include_network_metrics", "true")
		base.RawQuery = params.Encode()
		resp, err := http.Get(base.String())
		log.Println("base.String()", base.String())
		if err != nil {
			log.Println("Oh no! Got: ")
			body, err := io.ReadAll(resp.Body)
			log.Println(string(body))
			log.Println("Cannot get response: ", err)
		}

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Println("Cannot read body: ", err)
			log.Fatal(err)

		}

		var resultPage ResultPage
		fmt.Println("resp.Body", string(body))
		json.Unmarshal(body, &resultPage)
		if err != nil {
			log.Println("Cannot unmarshal json: ", err)

		}

		file, err := os.Open("./response.json")
		if err != nil {
			log.Fatalf("error opening file: %s", err.Error())
		}
		defer file.Close()

		lastPage := extractLastPage(resultPage.Links.Last.Href)

		for _, result := range resultPage.Data {

			if result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_6h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_1h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_5m {
				continue
			}
			if result.Attributes.Price_percent_changes.Last_24h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_6h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_1h[0:1] == "-" {

				if transformPercent(result.Attributes.Price_percent_changes.Last_24h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_6h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_1h) > 10 {
					reserve_in_usd, _ := strconv.ParseFloat(result.Attributes.Reserve_in_usd, 64)

					if reserve_in_usd > 50000 {
						fmt.Println("==========================")

						var priceDiff PriceDifferencies = PriceDifferencies{
							PriceChange24h: []float64{0, 0},
							PriceChange6h:  []float64{0, 0},
						}
						priceDiff.PriceChange24h[0] = StringToFlaot64(result.Attributes.Price_percent_changes.Last_24h[0 : len(result.Attributes.Price_percent_changes.Last_24h)-1])
						priceDiff.PriceChange6h[0] = StringToFlaot64(result.Attributes.Price_percent_changes.Last_6h[0 : len(result.Attributes.Price_percent_changes.Last_6h)-1])

						callingPoolSearch(notify, Data(result), result.Attributes.Address, priceDiff)

					}
				}
			}

		}

		var wg sync.WaitGroup

		wg.Add(lastPage - 1)

		for i := 2; i <= lastPage; i++ {
			go callingCurrentAPIPage(notify, i, &wg)
		}
		wg.Wait()

		time.Sleep(30 * time.Second)
	}

}

func callingCurrentAPIPage(notify Notifier, pageNum int, wg *sync.WaitGroup) {

	base, err := url.Parse(url2)
	if err != nil {
		log.Println("Cannot parse URL: ", err)
	}

	params := url.Values{}
	params.Add("page", strconv.Itoa(pageNum))
	unescaped, _ := url.QueryUnescape("dex%2Cdex.network%2Cpool_metric%2Ctokens")
	params.Add("include", unescaped)
	params.Add("include_network_metrics", "true")
	base.RawQuery = params.Encode()
	resp, err := http.Get(base.String())

	if err != nil {
		log.Println("Oh no! Got: ")

		body, err := io.ReadAll(resp.Body)
		log.Println(string(body))
		log.Println("Cannot get response: ", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Cannot read body: ", err)

	}

	var resultPage ResultPage
	err = json.Unmarshal(body, &resultPage)
	if err != nil {
		log.Println("Cannot unmarshal json: ", err)

	}

	for _, result := range resultPage.Data {

		if result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_6h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_1h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_5m {
			continue
		}
		if result.Attributes.Price_percent_changes.Last_24h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_6h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_1h[0:1] == "-" {

			if transformPercent(result.Attributes.Price_percent_changes.Last_24h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_6h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_1h) > 10 {
				reserve_in_usd, _ := strconv.ParseFloat(result.Attributes.Reserve_in_usd, 64)

				if reserve_in_usd > 50000 {
					fmt.Println("==========================")

					fmt.Println("Name: ", result.Attributes.Name)
					fmt.Println("Address: ", result.Attributes.Address)
					fmt.Println("Swap count 24h: ", result.Attributes.Swap_count_24h)
					fmt.Println("Price percent changes: ", result.Attributes.Price_percent_changes)
					fmt.Println("Reserve in usd: ", result.Attributes.Reserve_in_usd)
					fmt.Println("This is a good buy")

					var priceDiff PriceDifferencies = PriceDifferencies{
						PriceChange24h: []float64{0, 0},
						PriceChange6h:  []float64{0, 0},
					}

					priceDiff24 := (result.Attributes.Price_percent_changes.Last_24h[0 : len(result.Attributes.Price_percent_changes.Last_24h)-1])
					priceDiff6 := (result.Attributes.Price_percent_changes.Last_6h[0 : len(result.Attributes.Price_percent_changes.Last_6h)-1])

					priceDiff.PriceChange24h[0] = StringToFlaot64(priceDiff24)
					priceDiff.PriceChange6h[0] = StringToFlaot64(priceDiff6)

					callingPoolSearch(notify, Data(result), result.Attributes.Address, priceDiff)

				}
			}
		}

	}

	wg.Done()
}

func callingPoolSearch(notify Notifier, data Data, pairAddr string, priceDiff PriceDifferencies) {

	endPoint := "https://app.geckoterminal.com/api/p1/search?query=" + pairAddr

	req, err := http.NewRequest("GET", endPoint, nil)
	if err != nil {
		fmt.Println("Error reading request. ", err)
	}

	var result Result2Page

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error reading response. ", err)
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		fmt.Println("resp.Body: ", resp.Body)
		fmt.Println("result: ", result)
		fmt.Println("Error reading response. ", err)
	} else {
		fmt.Println("result: ", result)
	}

	for _, result := range result.Data.Attributes.Pools {
		fmt.Println("Network: ", result.Network.Identifier)
		fmt.Println("Dex: ", result.Dex.Name)
		fmt.Println("Tokens: ", result.Tokens)

		var dexUrl string

		switch result.Network.Identifier {
		case "eth":
			fmt.Println("https://dexscreener.com/ethereum/" + pairAddr)
			dexUrl = "https://dexscreener.com/ethereum/" + pairAddr
		case "polygon_pos":
			fmt.Println("https://dexscreener.com/polygon/" + pairAddr)
			dexUrl = "https://dexscreener.com/polygon/" + pairAddr
		case "ftm":
			fmt.Println("https://dexscreener.com/fantom/" + pairAddr)
			dexUrl = "https://dexscreener.com/fantom/" + pairAddr
		case "avax":
			fmt.Println("https://dexscreener.com/avalanche/" + pairAddr)
		default:
			fmt.Println("https://dexscreener.com/" + result.Network.Identifier + "/" + pairAddr)
			dexUrl = "https://dexscreener.com/" + result.Network.Identifier + "/" + pairAddr
		}

		pairCreatedAt, finalPriceDiff := GetPairCreatedAt(pairAddr, priceDiff)

		if pairCreatedAt != 0 {

			avgPriceDiff6h := (finalPriceDiff.PriceChange6h[0] + finalPriceDiff.PriceChange6h[1]) / 2
			avgPriceDiff24h := (finalPriceDiff.PriceChange24h[0] + finalPriceDiff.PriceChange24h[1]) / 2

			if avgPriceDiff6h < -60 && avgPriceDiff24h < -60 {
				currentTime := time.Now()
				diff := currentTime.Sub(time.Unix(pairCreatedAt, 0))

				if diff.Hours() > 720 {
					notify(DipAlert{
						Id:             data.Id,
						Name:           data.Attributes.Name,
						PairAddr:       pairAddr,
						Url:            dexUrl,
						PriceChange5m:  data.Attributes.Price_percent_changes.Last_5m,
						PriceChange1h:  data.Attributes.Price_percent_changes.Last_1h,
						PriceChange6h:  data.Attributes.Price_percent_changes.Last_6h,
						PriceChange24h: data.Attributes.Price_percent_changes.Last_24h,
						ReserveUSD:     data.Attributes.Reserve_in_usd,
						SwapCount24h:   data.Attributes.Swap_count_24h,
					})
				}
			}
		}

	}

}

func transformPercent(percent string) float64 {
	percent = percent[1:]
	percent = percent[:len(percent)-1]
	percentFloat, _ := strconv.ParseFloat(percent, 64)
	return percentFloat
}

func extractLastPage(urlt string) int {
	u, err := url.Parse(urlt)
	if err != nil {
		fmt.Println("got an erre", err)
		return 0
	}

	page := u.Query().Get("page")

	fmt.Println(page)

	pageInt, _ := strconv.Atoi(page)

	return pageInt
}

func GetPairCreatedAt(pairAddr string, priceDiff PriceDifferencies) (int64, PriceDifferencies) {

	url := "https://api.dexscreener.com/latest/dex/search?"

	client := &http.Client{}

	req, err := http.NewRequest("GET", fmt.Sprintf("%sq=%s", url, pairAddr), nil)
	if err != nil {
		fmt.Println("you got an error: 1 ", err)

		panic(err)

	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("you got an error: 2 ", err)

		panic(err)

	}

	defer resp.Body.Close()

	var resultPage DexScreenPair
	if err := json.NewDecoder(resp.Body).Decode(&resultPage); err != nil {
		fmt.Println("you got an error:", err)
	}

	if len(resultPage.Pairs) == 0 {
		fmt.Println("no pair found")
		return 0, PriceDifferencies{}
	}
	fmt.Println("Price changment dexscreener ", resultPage.Pairs[0].PriceChange)
	priceDiff.PriceChange6h[1] = resultPage.Pairs[0].PriceChange.Last_6h
	priceDiff.PriceChange24h[1] = resultPage.Pairs[0].PriceChange.Last_24h

	return resultPage.Pairs[0].PairCreatedAt / 1000, priceDiff
}

func StringToFlaot64(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return f
}
