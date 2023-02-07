package dip_tracking

// Import the required packages.
import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	gosxnotifier "github.com/deckarep/gosx-notifier"
)

// Define the API endpoint URL.
const url2 = "https://app.geckoterminal.com/api/p1/pools?include=dex%2Cdex.network%2Cpool_metric%2Ctokens&include_network_metrics=true"

const url1 = "https://app.geckoterminal.com/api/p1/search?"

// Define a struct to represent a page of results from the API.

const chanID = "1049773736716406864"

func DipTracking(s *discordgo.Session) {
	// Set the initial page number to 1.

	// Create a loop each 30 s to check the API
	for {

		pageNum := 1

		// Create a new HTTP client.
		client := &http.Client{}

		// Continuously make requests to the API and scrape the results.
		// Querry the first page.
		req, err := http.NewRequest("GET", fmt.Sprintf("%s&page=%d", url2, pageNum), nil)
		if err != nil {
			panic(err)
		}

		// Execute the request and get the response.
		resp, err := client.Do(req)
		if err != nil {
			// Handle the error.
			panic(err)
		}
		defer resp.Body.Close()

		// Decode the response into a ResultPage struct.
		var resultPage ResultPage
		if err := json.NewDecoder(resp.Body).Decode(&resultPage); err != nil {
			panic(err)
		}

		// check the number on the last page
		lastPage := extractLastPage(resultPage.Links.Last.Href)

		for _, result := range resultPage.Data {

			//check if change in price is negative
			// fmt.Println("result.Attributes.Price_percent_changes.Last_24h[0:1]", result.Attributes.Price_percent_changes.Last_24h[0:1])
			// fmt.Println("result.Attributes.Price_percent_changes.Last_24h", result.Attributes.Price_percent_changes.Last_24h)
			// fmt.Println("result.Attributes.Price_percent_changes.Last_6h[0:1]", result.Attributes.Price_percent_changes.Last_6h[0:1])
			// fmt.Println("result.Attributes.Price_percent_changes.Last_6h", result.Attributes.Price_percent_changes.Last_6h)

			// fmt.Println("transformPercent(result.Attributes.Price_percent_changes.Last_24h)", transformPercent(result.Attributes.Price_percent_changes.Last_24h))
			if result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_6h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_1h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_5m {
				continue
			}
			if result.Attributes.Price_percent_changes.Last_24h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_6h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_1h[0:1] == "-" {

				//check if change in price is greater than 5%

				if transformPercent(result.Attributes.Price_percent_changes.Last_24h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_6h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_1h) > 10 {
					reserve_in_usd, _ := strconv.ParseFloat(result.Attributes.Reserve_in_usd, 64)

					if reserve_in_usd > 50000 {
						//make a short presentation of the trading pair
						fmt.Println("==========================")

						// s.ChannelMessageSend(chanID, "Name: "+result.Attributes.Name)
						// s.ChannelMessageSend(chanID, "Address: "+result.Attributes.Address)
						// s.ChannelMessageSend(chanID, "24h: "+result.Attributes.Price_percent_changes.Last_24h)
						// s.ChannelMessageSend(chanID, "6h: "+result.Attributes.Price_percent_changes.Last_6h)
						// s.ChannelMessageSend(chanID, "1h: "+result.Attributes.Price_percent_changes.Last_1h)
						// s.ChannelMessageSend(chanID, "30m: "+result.Attributes.Price_percent_changes.Last_30m)
						// s.ChannelMessageSend(chanID, "5m: "+result.Attributes.Price_percent_changes.Last_5m)
						// s.ChannelMessageSend(chanID, "15m: "+result.Attributes.Price_percent_changes.Last_15m)
						// s.ChannelMessageSend(chanID, "Reserve in USD: "+result.Attributes.Reserve_in_usd)
						// s.ChannelMessageSend(chanID, "Swap count 24h: "+strconv.Itoa(result.Attributes.Swap_count_24h))

						var priceDiff PriceDifferencies = PriceDifferencies{
							PriceChange24h: []float64{0, 0},
							PriceChange6h:  []float64{0, 0},
						}
						priceDiff.PriceChange24h[0] = StringToFlaot64(result.Attributes.Price_percent_changes.Last_24h[0 : len(result.Attributes.Price_percent_changes.Last_24h)-1])
						priceDiff.PriceChange6h[0] = StringToFlaot64(result.Attributes.Price_percent_changes.Last_6h[0 : len(result.Attributes.Price_percent_changes.Last_6h)-1])

						callingPoolSearch(s, Data(result), result.Attributes.Address, priceDiff)

					}
				}
			}

		}

		var wg sync.WaitGroup

		wg.Add(lastPage - 1)

		for i := 2; i <= lastPage; i++ {
			go callingCurrentAPIPage(s, i, &wg, client)
		}
		wg.Wait()
		// get the current time
		// t := time.Now()
		// s.ChannelMessageSend(chanID, "Waiting 30 seconds"+t.Format("15:04:05"))

		time.Sleep(30 * time.Second)
	}

}

func callingCurrentAPIPage(s *discordgo.Session, page int, wg *sync.WaitGroup, client *http.Client) {
	// Querry the next page.
	req, err := http.NewRequest("GET", fmt.Sprintf("%s&page=%d", url2, page), nil)
	if err != nil {
		panic(err)
	}

	// Execute the request and get the response.
	resp, err := client.Do(req)
	if err != nil {
		// Handle the error.
		panic(err)
	}
	defer resp.Body.Close()

	// Decode the response into a ResultPage struct.
	var resultPage ResultPage
	err = json.NewDecoder(resp.Body).Decode(&resultPage)
	if err != nil {
		// Handle the error.

		panic(err)
	}

	// Loop through the results in the current page.
	for _, result := range resultPage.Data {

		//check if change in price is negative
		if result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_6h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_1h && result.Attributes.Price_percent_changes.Last_24h == result.Attributes.Price_percent_changes.Last_5m {
			continue
		}
		if result.Attributes.Price_percent_changes.Last_24h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_6h[0:1] == "-" && result.Attributes.Price_percent_changes.Last_1h[0:1] == "-" {

			//check if change in price is greater than 5%
			if transformPercent(result.Attributes.Price_percent_changes.Last_24h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_6h) > 60 && transformPercent(result.Attributes.Price_percent_changes.Last_1h) > 10 {
				reserve_in_usd, _ := strconv.ParseFloat(result.Attributes.Reserve_in_usd, 64)

				if reserve_in_usd > 50000 {
					//make a short presentation of the trading pair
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

					callingPoolSearch(s, Data(result), result.Attributes.Address, priceDiff)

					//produce a sound to alert the user

				}
			}
			//check if volume is high
		}

	}

	wg.Done()
}

// function calling dexscreener api
func callingPoolSearch(s *discordgo.Session, data Data, pairAddr string, priceDiff PriceDifferencies) {

	// url := "https://app.geckoterminal.com/api/p1/search?query=0x4e415957aa4fd703ad701e43ee5335d1d7891d83"
	// response, err := http.Get(url)
	// if err != nil {
	// 	fmt.Printf("The HTTP request failed with error %s\n", err)
	// } else {
	// 	data, _ := ioutil.ReadAll(response.Body)
	// 	var result Result2Page
	// 	json.Unmarshal(data, &result)
	// 	fmt.Println(result)
	// }

	// call thi API : https://app.geckoterminal.com/api/p1/search?query=0xd89746affa5483627a87e55713ec190511439495

	endPoint := "https://app.geckoterminal.com/api/p1/search?query=" + pairAddr

	// Create a new request using http
	req, err := http.NewRequest("GET", endPoint, nil)
	if err != nil {
		fmt.Println("Error reading request. ", err)
	}

	// data is Result2Page struct
	var result Result2Page

	// Create a Client
	client := &http.Client{}

	// Send the request via a client
	// Do sends an HTTP request and
	// returns an HTTP response

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error reading response. ", err)
	}

	// Callers should close resp.Body
	// when done reading from it
	// Defer the closing of the body
	defer resp.Body.Close()

	// Fill the record with the data from the JSON
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		fmt.Println("resp.Body: ", resp.Body)
		fmt.Println("result: ", result)
		fmt.Println("Error reading response. ", err)
	} else {
		fmt.Println("result: ", result)
	}

	//scroll through the result data
	for _, result := range result.Data.Attributes.Pools {
		//present the result
		fmt.Println("Network: ", result.Network.Identifier)
		fmt.Println("Dex: ", result.Dex.Name)
		fmt.Println("Tokens: ", result.Tokens)

		var url string

		switch result.Network.Identifier {
		case "eth":
			fmt.Println("https://dexscreener.com/ethereum/" + pairAddr)
			url = "https://dexscreener.com/ethereum/" + pairAddr
		case "polygon_pos":
			fmt.Println("https://dexscreener.com/polygon/" + pairAddr)
			url = "https://dexscreener.com/polygon/" + pairAddr
		case "ftm":
			fmt.Println("https://dexscreener.com/fantom/" + pairAddr)
			url = "https://dexscreener.com/fantom/" + pairAddr
		case "avax":
			fmt.Println("https://dexscreener.com/avalanche/" + pairAddr)
		default:
			fmt.Println("https://dexscreener.com/" + result.Network.Identifier + "/" + pairAddr)
			url = "https://dexscreener.com/" + result.Network.Identifier + "/" + pairAddr
		}

		// s.ChannelMessageSend(chanID, "Network: "+result.Network.Identifier)
		// s.ChannelMessageSend(chanID, "Dex: "+result.Dex.Name)
		// // s.ChannelMessageSend(chanID, "Tokens: "+result.Tokens)
		// s.ChannelMessageSend(chanID, "URL: "+url)
		// s.ChannelMessageSend(chanID, "==========================")

		pairCreatedAt, finalPriceDiff := GetPairCreatedAt(pairAddr, priceDiff)

		if pairCreatedAt != 0 {

			// compute the average price difference between the two time periods
			avgPriceDiff6h := (finalPriceDiff.PriceChange6h[0] + finalPriceDiff.PriceChange6h[1]) / 2
			avgPriceDiff24h := (finalPriceDiff.PriceChange24h[0] + finalPriceDiff.PriceChange24h[1]) / 2

			if avgPriceDiff6h < -60 && avgPriceDiff24h < -60 {
				//compare this time and the current time
				//if the difference is more than 2 weeks, then send the message
				//if the difference is less than 2 weeks, then don't send the message

				//get the current time
				currentTime := time.Now()

				//get the difference between the two times
				diff := currentTime.Sub(time.Unix(pairCreatedAt, 0))

				//if the difference is more than 1 month, then send the message
				if diff.Hours() > 720 {
					embed := &discordgo.MessageEmbed{
						Author:      &discordgo.MessageEmbedAuthor{},
						Color:       0x00ff00, // Green
						Description: "New dip found",
						Fields: []*discordgo.MessageEmbedField{
							&discordgo.MessageEmbedField{
								Name:   "5 m",
								Value:  string(data.Attributes.Price_percent_changes.Last_5m),
								Inline: true,
							},
							&discordgo.MessageEmbedField{
								Name:   "1 H",
								Value:  string(data.Attributes.Price_percent_changes.Last_1h),
								Inline: true,
							},
							&discordgo.MessageEmbedField{
								Name:   "6 h",
								Value:  string(data.Attributes.Price_percent_changes.Last_6h),
								Inline: true,
							},
							&discordgo.MessageEmbedField{
								Name:   "24 h",
								Value:  string(data.Attributes.Price_percent_changes.Last_24h),
								Inline: true,
							},
							&discordgo.MessageEmbedField{
								Name:   "Liquidty",
								Value:  string(data.Attributes.Reserve_in_usd),
								Inline: false,
							},

							&discordgo.MessageEmbedField{
								Name:   "Swap count 24h",
								Value:  strconv.Itoa(data.Attributes.Swap_count_24h),
								Inline: false,
							},
							&discordgo.MessageEmbedField{
								Name:   "Dexscreener",
								Value:  url,
								Inline: false,
							},
						},
						Timestamp: time.Now().Format(time.RFC3339), // Discord wants ISO8601; RFC3339 is an extension of ISO8601 and should be completely compatible.
						Title:     data.Attributes.Name,
					}

					var ids []string = ReadFromFile()

					if contains(ids, data.Id) {
						fmt.Println("already sent", data.Id)
					} else {
						note := gosxnotifier.NewNotification("Check token dipping app!")
						note.Title = "It's money making time 💰"
						note.Sound = gosxnotifier.Basso
						note.Link = url
						err := note.Push()

						//If necessary, check error
						if err != nil {
							log.Println("Uh oh!")
						}
						s.ChannelMessageSendEmbed(chanID, embed)
						ids = append(ids, data.Id)
						//write the id in the file af

						dataRegisterd, err := ioutil.ReadFile("./ids.txt")
						if err != nil {
							fmt.Println("File reading error", err)
							return
						}

						newData := string(dataRegisterd) + data.Id + "\n"

						err = ioutil.WriteFile("./ids.txt", []byte(newData), 0644)
						if err != nil {
							fmt.Println("File writing error", err)
							return
						}

					}
				}
			}
		}

	}

}

// transform -5.85% to 5.85
func transformPercent(percent string) float64 {
	//remove the first character
	percent = percent[1:]
	//remove the last character
	percent = percent[:len(percent)-1]
	//transform to float
	percentFloat, _ := strconv.ParseFloat(percent, 64)
	return percentFloat
}

func extractLastPage(urlt string) int {
	//remove the first part of the url
	u, err := url.Parse(urlt)
	if err != nil {
		// Handle the error
		fmt.Println(err)
		return 0
	}

	// Extract the value of the page query parameter
	page := u.Query().Get("page")

	// Print the page value
	// fmt.Println(page)

	//transform to int
	pageInt, _ := strconv.Atoi(page)
	return pageInt
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

func ReadFromFile() []string {
	data, err := ioutil.ReadFile("./ids.txt")
	if err != nil {
		fmt.Println("File reading error", err)
		return nil
	}

	var ids []string

	for _, line := range strings.Split(string(data), "\n") {
		ids = append(ids, line)
	}

	return ids
}

func GetPairCreatedAt(pairAddr string, priceDiff PriceDifferencies) (int64, PriceDifferencies) {

	url := "https://api.dexscreener.com/latest/dex/search?"

	client := &http.Client{}

	req, err := http.NewRequest("GET", fmt.Sprintf("%sq=%s", url, pairAddr), nil)
	if err != nil {
		// Handle the error.
		fmt.Println("you got an error: 1 ", err)

		panic(err)

	}
	// fmt.Println(req)

	// Execute the request and get the response.
	resp, err := client.Do(req)
	if err != nil {
		// Handle the error.
		fmt.Println("you got an error: 2 ", err)

		panic(err)

	}

	defer resp.Body.Close()

	// Decode the response into a ResultPage struct.
	var resultPage DexScreenPair
	if err := json.NewDecoder(resp.Body).Decode(&resultPage); err != nil {
		// Handle the error.
		fmt.Println("you got an error:", err)
	}

	if len(resultPage.Pairs) == 0 {
		fmt.Println("no pair found")
		return 0, PriceDifferencies{}
	}
	fmt.Println("Price changment dexscreener ", resultPage.Pairs[0].PriceChange)
	priceDiff.PriceChange6h[1] = resultPage.Pairs[0].PriceChange.Last_6h
	priceDiff.PriceChange24h[1] = resultPage.Pairs[0].PriceChange.Last_24h

	// fmt.Println(resultPage.Pairs[0].PairCreatedAt)
	//this pair created is in ms so we need to divide by 1000 to get the seconds
	return resultPage.Pairs[0].PairCreatedAt / 1000, priceDiff
}

// func GetPairDetails(pairAddr string) DexScreenPair {
// 	url := "https://api.dexscreener.com/latest/dex/search?"
// 	https://io.dexscreener.com/dex/pair-details/arbitrum/0x0c1cf6883efa1b496b01f654e247b9b419873054?tokenAddress=0x6c2c06790b3e3e3c38e12ee22f8183b37a13ee55é

// 	client := &http.Client{}

// 	req, err := http.NewRequest("GET", fmt.Sprintf("%sq=%s", url, pairAddr), nil)
// 	if err != nil {
// 		// Handle the error.
// 		panic(err)

// 	}
// 	fmt.Println(req)

// 	// Execute the request and get the response.
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		// Handle the error.
// 		panic(err)

// 	}

// 	defer resp.Body.Close()

// 	// Decode the response into a ResultPage struct.
// 	var resultPage DexScreenPair
// 	if err := json.NewDecoder(resp.Body).Decode(&resultPage); err != nil {
// 		// Handle the error.
// 		panic(err)
// 	}

// 	return resultPage
// }

func StringToFlaot64(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return f
}

//https://www.dextools.io/shared/data/pair?address=0x7351002531e660361dd7db7a154a6a0e58f82b77&chain=ether

// func GetPairDetails(pairAddr string) {
// 	url := "https://www.dextools.io/shared/data/pair?"

// 	client := &http.Client{}

// 	req, err := http.NewRequest("GET", fmt.Sprintf("%saddress=%s&chain=ether", url, pairAddr), nil)
// 	if err != nil {
// 		// Handle the error.
// 		panic(err)

// 	}
// 	// fmt.Println(req)

// 	// Execute the request and get the response.
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		// Handle the error.
// 		panic(err)

// 	}

// 	defer resp.Body.Close()

// 	// Decode the response into a ResultPage struct.
// 	var resultPage DexToolsPair
// 	if err := json.NewDecoder(resp.Body).Decode(&resultPage); err != nil {
// 		// Handle the error.
// 		panic(err)
// 	}

// 	return resultPage
// }
