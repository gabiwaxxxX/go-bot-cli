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

type EtherscanResultItem struct {
	SourceCode   string `json:"SourceCode"`
	Abi          string `json:"ABI"`
	ContractName string `json:"ContractName"`
	Proxy        string `json:"Proxy"`
}

type EtherscanResponse struct {
	Status  string                `json:"status"`
	Message string                `json:"message"`
	Result  []EtherscanResultItem `json:"result"`
}

type etherscanRaw struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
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
		log.Println("Can't get explorer API: ", err)
		return EtherscanResponse{}
	}
	base, err := url.Parse(URL)

	if err != nil {
		log.Println("Cannot parse URL: ", err)
		return EtherscanResponse{}
	}

	params := url.Values{}
	params.Add("action", "getsourcecode")
	params.Add("address", contractAddress)
	params.Add("apiKey", api_key)
	params.Add("module", "contract")

	base.RawQuery = params.Encode()
	// log.Println("URL: ", base.String())
	resp, err := http.Get(base.String())
	if err != nil {
		log.Println("Cannot get response: ", err)
		return EtherscanResponse{}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Cannot read body: ", err)
		return EtherscanResponse{}

	}

	var raw etherscanRaw
	if err = json.Unmarshal(body, &raw); err != nil {
		log.Println("Cannot unmarshal json: ", err)
		return EtherscanResponse{}
	}

	if raw.Message == "NOTOK" {
		return EtherscanResponse{}
	}

	var results []EtherscanResultItem
	if err = json.Unmarshal(raw.Result, &results); err != nil {
		// result field is a string (error message), not an array
		return EtherscanResponse{}
	}

	etherscan_response := EtherscanResponse{Status: raw.Status, Message: raw.Message, Result: results}

	if len(etherscan_response.Result) == 0 {
		return EtherscanResponse{}
	}
	if etherscan_response.Result[0].Abi == "Contract source code not verified" {
		color.Set(color.FgRed)
		log.Println("Contract not verified")
		color.Unset()
		return EtherscanResponse{}

	} else {
		color.Set(color.FgGreen)
		log.Println("Contract verified")
		log.Println("Contract name: ", etherscan_response.Result[0].ContractName)
		count := CountPragmaSolidity(etherscan_response.Result[0].SourceCode)
		fmt.Printf("Number of 'pragma solidity': %d\n", count)
		color.Unset()
		// ExtractSocialsFromContract(etherscan_response.Result[0].SourceCode)
		// functions := ParseFunctions(etherscan_response.Result[0].SourceCode)
		// for _, function := range functions {
		// 	fmt.Println(function)
		// 	fmt.Println("--------------------------------------------")
		// }
		// ExtractTransferFunction(etherscan_response.Result[0].SourceCode)

	}

	return etherscan_response

}

func CountPragmaSolidity(code string) int {
	if strings.Count(code, "sources\":") == 0 {
		return 1
	}
	return strings.Count(code, "pragma solidity")
}

func ParseFunctions(input string) []string {
	re := regexp.MustCompile(`(?ms)function\s+([^\s(]+)\s*\([^)]*\)[^{]*{([^}]*)}`)
	re2 := regexp.MustCompile(`(?ms)function\s+([^\s(]+)\s*\([^)]*\)\s*{([^}]*)}`)
	matches := re.FindAllStringSubmatch(input, -1)
	if len(matches) == 0 {
		matches = re2.FindAllStringSubmatch(input, -1)
	}

	var functions []string
	for _, match := range matches {
		functionName := strings.TrimSpace(match[1])
		functionBody := strings.TrimSpace(match[2])
		functions = append(functions, fmt.Sprintf("Function Name: %s\nFunction Body:\n%s", functionName, functionBody))
	}

	return functions
}

func GetExplorerInfoFromChain(chain string) (string, string, error) {
	pathFile := "./commonData/listing/explorerApiKey.json"
	file, err := os.Open(pathFile)
	if err != nil {
		log.Println("Cannot open file: ", pathFile, " ", err)
	}
	defer file.Close()

	var blockExplorerInfo BlockExplorerInfo
	err = json.NewDecoder(file).Decode(&blockExplorerInfo)
	if err != nil {
		log.Println("Cannot decode json: ", err)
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

	// Regular expression to match website URLs
	re := regexp.MustCompile(`(?m)(https?://[^\s]+)`)
	// Find all matches in the text
	matches := re.FindAllString(SourceCode, -1)

	for _, match := range matches {
		if strings.Contains(match, "t.me") {
			// transfrom https://t.me/Puliinu\r\n\r\nTwitter: to https://t.me/Puliinu
			match = strings.Replace(match, "\r\n\r\nTwitter:", "", -1)
			socials.Telegram = match
		}
		if strings.Contains(match, "twitter.com") {
			// transform https://www.twitter.com/PuliInu\r\n\r\n**/\r\npragma to https://www.twitter.com/PuliInu
			match = strings.Replace(match, "\r\n\r\n**/\r\npragma", "", -1)
			socials.Twitter = match
		}
		if strings.Contains(match, "medium.com") {
			socials.Medium = match
		}

		if !strings.Contains(match, "t.me") &&
			!strings.Contains(match, "twitter.com") &&
			!strings.Contains(match, "github.com") &&
			!strings.Contains(match, "solidity") &&
			!strings.Contains(match, "eips") &&
			!strings.Contains(match, "zeppelin") &&
			!strings.Contains(match, "medium.com") {
			match = strings.Replace(match, "\\", "", -1)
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

func ExtractTransferFunction(sourceCode string) string {

	// Compile the regular expression
	re := regexp.MustCompile(`function _transfer\(address _sender, address _recipient, uint256 _amount\) private \{(.*?)\}`)
	// re := regexp.MustCompile(`(?s)function _transfer\(address(?: _sender, address _recipient, uint256 _amount| from, address to, uint256 amount)\) private[\s\S]+?(?=\n\s*function)`)
	// Find the function in the text
	match := re.FindString(sourceCode)

	fmt.Println("function ??? ", match)
	return match
}
