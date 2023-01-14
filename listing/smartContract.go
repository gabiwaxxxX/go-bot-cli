package listing

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/fatih/color"
)

type BlockExplorerInfo []struct {
	ChainName   string `json:"chainName"`
	APIKey      string `json:"API_KEY"`
	ExplorerURL string `json:"Explorer_URL"`
}

type EtherscanResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  []struct {
		SourceCode   string `json:"SourceCode"`
		Abi          string `json:"ABI"`
		ContractName string `json:"ContractName"`
		Proxy        string `json:"Proxy"`
	} `json:"result"`
}

type Result struct {
	ABI          string `json:"ABI"`
	ContractName string `json:"ContractName"`
}

type Socials struct {
	Website  string `json:"website"`
	Twitter  string `json:"twitter"`
	Telegram string `json:"telegram"`
	Medium   string `json:"medium"`
}

func QuerrySmartContract(chain string, contractAddress string) EtherscanResponse {

	api_key, URL, err := GetExplorerInfoFromChain(chain) //ftm
	if err != nil {
		log.Fatal("Cannot get explorer info: ", err)
	}
	base, err := url.Parse(URL)

	if err != nil {
		log.Fatalln("Cannot parse URL: ", err)
	}

	params := url.Values{}
	params.Add("action", "getsourcecode")
	params.Add("address", contractAddress)
	params.Add("apiKey", api_key)
	params.Add("module", "contract")

	base.RawQuery = params.Encode()
	resp, err := http.Get(base.String())
	if err != nil {
		log.Println("Oh no! Got: ")

		body, err := io.ReadAll(resp.Body)
		log.Println(string(body))
		log.Fatalln(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln("Cannot read body: ", err)
	}

	var etherscan_response EtherscanResponse
	err = json.Unmarshal(body, &etherscan_response)
	if err != nil {
		log.Fatal("Cannot unmarshal json: ", err)
	}

	if etherscan_response.Message == "NOTOK" {
		log.Fatal("Error: ", etherscan_response.Result[0].Abi)
	}
	if etherscan_response.Result[0].Abi == "Contract source code not verified" {
		color.Set(color.FgRed)
		log.Println("Contract not verified")
		color.Unset()
	} else {
		color.Set(color.FgGreen)
		log.Println("Contract verified")
		color.Unset()
		ExtractSocialsFromContract(etherscan_response.Result[0].SourceCode)

	}

	return etherscan_response

}

func GetExplorerInfoFromChain(chain string) (string, string, error) {
	pathFile := "./commonData/listing/explorerApiKey.json"
	file, err := os.Open(pathFile)
	if err != nil {
		log.Fatal("Cannot open file: ", pathFile, " ", err)
	}
	defer file.Close()

	var blockExplorerInfo BlockExplorerInfo
	err = json.NewDecoder(file).Decode(&blockExplorerInfo)
	if err != nil {
		log.Fatal("Cannot decode json: ", err)
	}

	for _, v := range blockExplorerInfo {
		if v.ChainName == chain {
			return v.APIKey, v.ExplorerURL, nil
		}
	}
	return "", "", fmt.Errorf("Chain not found")
}

func ExtractSocialsFromContract(SourceCode string) Socials {
	// extract socials from contract
	var socials Socials
	// Regular expression to match Telegram and Twitter URLs
	re := regexp.MustCompile(`(?m)(https?://t\.me/[^\s]+)|(https?://twitter\.com/[^\s]+)|(https?://medium\.com/[^\s]+)`)

	// Find all matches in the text
	matches := re.FindAllString(SourceCode, -1)

	for _, match := range matches {
		if strings.Contains(match, "t.me") {
			socials.Telegram = match

		} else if strings.Contains(match, "twitter.com") {
			socials.Telegram = match
		} else if strings.Contains(match, "medium.com") {
			socials.Telegram = match
		}
	}

	// Regular expression to match website URLs
	re = regexp.MustCompile(`(?m)(https?://[^\s]+)`)
	// Find all matches in the text
	matches = re.FindAllString(SourceCode, -1)

	for _, match := range matches {
		// not github.com not openzeppelin
		if !strings.Contains(match, "t.me") && !strings.Contains(match, "twitter.com") && !strings.Contains(match, "github.com") && !strings.Contains(match, "openzeppelin") && !strings.Contains(match, "solidity") {
			socials.Website = match
		}
	}
	if socials.Website != "" {
		color.Set(color.FgGreen)
		log.Println("Website: ", socials.Website)
		color.Unset()
	}
	if socials.Telegram != "" {
		color.Set(color.FgGreen)
		log.Println("Telegram: ", socials.Telegram)
		color.Unset()
	}
	if socials.Twitter != "" {
		color.Set(color.FgGreen)
		log.Println("Twitter: ", socials.Twitter)
		color.Unset()
	}
	if socials.Medium != "" {
		color.Set(color.FgGreen)
		log.Println("Medium: ", socials.Medium)
		color.Unset()
	}

	return socials

}
