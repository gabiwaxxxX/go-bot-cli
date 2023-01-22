package commonF

import (
	"crypto/ecdsa"
	"log"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/joho/godotenv"
)

type UserInfo struct {
	PrivateKey  *ecdsa.PrivateKey
	FromAddress common.Address
}

func GetUserInfo() UserInfo {

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file : ", err)
	}

	PrivateKey, err := crypto.HexToECDSA(os.Getenv("PV_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	publicKeyECDSA, ok := PrivateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}

	FromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	return UserInfo{
		PrivateKey:  PrivateKey,
		FromAddress: FromAddress,
	}
}
