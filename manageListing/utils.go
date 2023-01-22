package manageListing

import (
	"io/ioutil"
	"log"
)

func getAvailableChains() []string {
	pathFolder := "./commonData/listing/data/"
	//get folders in the pathFolder
	files, err := ioutil.ReadDir(pathFolder)
	if err != nil {
		log.Fatal("error reading folder: ", err.Error())
	}
	var chainList []string
	//loop through all folders
	for _, f := range files {
		//check if directory
		if f.IsDir() {

			chainList = append(chainList, f.Name())
		}
	}
	return chainList

}
