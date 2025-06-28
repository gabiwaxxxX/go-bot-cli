package manageListing

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"

	"github.com/fatih/color"
)

type BlockExplorer struct {
	Address string `json:"address"`
	Token   string `json:"token"`
	Code    string `json:"code"`
	Txs     string `json:"txs"`
}

type DexData []struct {
	Name    string `json:"name"`
	Factory string `json:"factory"`
	Router  string `json:"router"`
	Amm     string `json:"AMM"`
	V3      bool   `json:"V3"`
	V4      bool   `json:"V4"`
}

func ImportNewData() {
	log.Println("What type of data do you want to import?")
	color.Red("1. New blockchain data")
	color.Yellow("2. New token list")
	color.Green("3. New dex data")
	color.Blue("4. Manage chain list")
	var choice int
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		ImportNewBlockchainData()
	case 2:
		ImportNewTokenList()
	case 3:
		ImportNewDexData()
	case 4:
		ManageChainList()
	default:
		log.Println("Invalid choice")

	}
}

func ManageChainList() {

	log.Println("What do you want to do?")
	color.Red("1. Add a new chain")
	color.Yellow("2. Remove a chain")
	color.Green("3. Go back")
	var choice int
	fmt.Scanln(&choice)
	switch choice {
	case 1:
		AddNewChain()
	case 2:
		RemoveChain()
	case 3:
		ImportNewData()
	default:
		log.Println("Invalid choice")
	}
}

func AddNewChain() {
	// get current list of Chain active
	// read file activeListing.txt
	pathFile := "./commonData/listing/data/activeListing.txt"
	activeListing, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer activeListing.Close()
	scanner := bufio.NewScanner(activeListing)
	activeChains := []string{}
	log.Println("Current active chains:")
	for scanner.Scan() {
		line := scanner.Text()
		activeChains = append(activeChains, line)
		log.Println(line)
	}
	availableChains := getAvailableChains()
	log.Println("Available chains:")
	for _, chain := range availableChains {
		log.Println(chain)
	}

	for true {
		log.Println("Enter the name of the chain you want to add")
		var chainName string
		fmt.Scanln(&chainName)
		// check if the chain is available
		var chainAvailable bool
		for _, chain := range availableChains {
			if chain == chainName {
				chainAvailable = true
			}
		}
		//check if the chain is already active
		for _, chain := range activeChains {
			if chain == chainName {
				log.Println("Chain already active")
				chainAvailable = false
			}
		}

		if chainAvailable {
			// add the chain to the activeListing.txt file

			activeListing, err = os.OpenFile(pathFile, os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				log.Fatalf("error opening file: %s", err.Error())
			}
			defer activeListing.Close()
			// write the chain name to the file on a new line

			if _, err = activeListing.WriteString("\n" + chainName); err != nil {
				log.Fatalf("error writing to file: %s", err.Error())
			}
			log.Println("Chain added successfully")
		} else {
			log.Println("Chain not available")
		}
		log.Println("Do you want to add another chain?")
		log.Println("1. Yes")
		log.Println("2. No")
		var choice int
		fmt.Scanln(&choice)
		if choice == 2 {
			break
		}

	}

}

func RemoveChain() {
	// get current list of Chain active
	// read file activeListing.txt
	pathFile := "./commonData/listing/data/activeListing.txt"
	activeListing, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer activeListing.Close()
	availableChains := getAvailableChains()
	scanner := bufio.NewScanner(activeListing)
	log.Println("Current active chains:")
	activeChains := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		activeChains = append(activeChains, line)
		log.Println(line)
	}
	for true {

		log.Println("Enter the name of the chain you want to remove")
		var chainName string
		fmt.Scanln(&chainName)
		// check if the chain is available
		var chainAvailable bool
		for _, chain := range availableChains {
			if chain == chainName {
				chainAvailable = true
			}
		}
		//check if the chain is already active
		for _, chain := range activeChains {
			if chain == chainName {
				chainAvailable = true
			}
		}
		if chainAvailable {
			// remove the chain from the activeListing.txt file
			activeListing, err = os.OpenFile(pathFile, os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				log.Fatalf("error opening file: %s", err.Error())
			}
			defer activeListing.Close()

			// remove the chain from the list
			for i, chain := range activeChains {
				if chain == chainName {
					activeChains = append(activeChains[:i], activeChains[i+1:]...)
				}
			}

			//overwrite the file with the new list
			err = ioutil.WriteFile(pathFile, []byte(strings.Join(activeChains, "\n")), 0644)
			if err != nil {
				log.Fatalf("error writing to file: %s", err.Error())
			}

			log.Println("Chain removed successfully")
		} else {
			log.Println("Chain not available")
		}
		log.Println("Do you want to remove another chain?")
		log.Println("1. Yes")
		log.Println("2. No")
		var choice int
		fmt.Scanln(&choice)
		if choice == 2 {
			break
		}
	}
}

func ImportNewBlockchainData() {}

func ImportNewTokenList() {}

func ImportNewDexData() {
	log.Println("Importing new dex data for what chain?")
	var chainName string
	fmt.Scanln(&chainName)

	pathFile := "./commonData/listing/data/" + chainName + "/dex.json"
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	//decode json file
	byteValue, _ := ioutil.ReadAll(jsonFile)
	var dexData DexData
	json.Unmarshal([]byte(byteValue), &dexData)

	var Name, Factory, Router, Amm string
	color.Red("Enter the name of the dex")
	fmt.Scanln(&Name)
	color.Yellow("Enter the factory address of the dex")
	fmt.Scanln(&Factory)
	color.Green("Enter the router address of the dex")
	fmt.Scanln(&Router)
	color.Blue("Enter the AMM address of the dex")
	fmt.Scanln(&Amm)
	color.Cyan("Is the dex a uniswap clone V3? (y/n)")
	var isUniswapCloneV3 string
	var isUniswapCloneV3Bool bool
	fmt.Scanln(&isUniswapCloneV3)
	if isUniswapCloneV3 == "y" {
		isUniswapCloneV3Bool = true
	} else {
		isUniswapCloneV3Bool = false
	}

	var isUniswapCloneV4 string
	var isUniswapCloneV4Bool bool
	fmt.Scanln(&isUniswapCloneV4)
	if isUniswapCloneV4 == "y" {
		isUniswapCloneV4Bool = true
	} else {
		isUniswapCloneV4Bool = false
	}

	dexData = append(dexData, struct {
		Name    string `json:"name"`
		Factory string `json:"factory"`
		Router  string `json:"router"`
		Amm     string `json:"AMM"`
		V3      bool   `json:"V3"`
		V4      bool   `json:"V4"`
	}{Name, Factory, Router, Amm, isUniswapCloneV3Bool, isUniswapCloneV4Bool})

	//save the data in the dex.json file
	jsonFile, err = os.Create(pathFile)
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	defer jsonFile.Close()

	jsonData, err := json.MarshalIndent(dexData, "", " ")
	if err != nil {
		log.Fatalf("error opening file: %s", err.Error())
	}
	jsonFile.Write(jsonData)

}
