package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var collections = []string{
	"PairCreatedV2",
	"PairCreatedV3",
	"PairCreatedV4",
	"WaitingForLiq",
}

type token struct {
	Address string `bson:"address"`
	Name    string `bson:"name"`
	Symbol  string `bson:"symbol"`
}

type pairDoc struct {
	TokenOut       token  `bson:"tokenout"`
	ChainName      string `bson:"chainname"`
	PairAddress    string `bson:"pairaddress"`
	FactoryAddress string `bson:"factoryaddress"`
	From           string `bson:"from"`
}

func mongoURI() string {
	if uri := os.Getenv("MONGODB_URI"); uri != "" {
		return uri
	}
	return "mongodb://localhost:27017"
}

func main() {
	out := flag.String("out", "tokens_by_chain.csv", "output CSV path")
	dbName := flag.String("db", "mydb", "mongo database name")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI()))
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(*dbName)

	// key: "<chain>|<lowercase address>" -> row
	type row struct {
		chain, address, symbol, name, pairAddress, factoryAddress, from, source string
	}
	seen := make(map[string]row)

	for _, name := range collections {
		cur, err := db.Collection(name).Find(ctx, bson.D{}, options.Find().
			SetProjection(bson.D{
				{Key: "tokenout", Value: 1},
				{Key: "chainname", Value: 1},
				{Key: "pairaddress", Value: 1},
				{Key: "factoryaddress", Value: 1},
				{Key: "from", Value: 1},
			}))
		if err != nil {
			log.Fatalf("find %s: %v", name, err)
		}
		for cur.Next(ctx) {
			var d pairDoc
			if err := cur.Decode(&d); err != nil {
				log.Printf("decode %s: %v", name, err)
				continue
			}
			if d.TokenOut.Address == "" || d.ChainName == "" {
				continue
			}
			key := d.ChainName + "|" + strings.ToLower(d.TokenOut.Address)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = row{
				chain:          d.ChainName,
				address:        d.TokenOut.Address,
				symbol:         d.TokenOut.Symbol,
				name:           d.TokenOut.Name,
				pairAddress:    d.PairAddress,
				factoryAddress: d.FactoryAddress,
				from:           d.From,
				source:         name,
			}
		}
		cur.Close(ctx)
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatalf("create %s: %v", *out, err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"chain", "address", "symbol", "name", "pair_address", "factory_address", "from", "source"}); err != nil {
		log.Fatalf("write header: %v", err)
	}
	counts := make(map[string]int)
	for _, r := range seen {
		if err := w.Write([]string{r.chain, r.address, r.symbol, r.name, r.pairAddress, r.factoryAddress, r.from, r.source}); err != nil {
			log.Fatalf("write row: %v", err)
		}
		counts[r.chain]++
	}

	fmt.Printf("wrote %d unique tokens to %s\n", len(seen), *out)
	for chain, n := range counts {
		fmt.Printf("  %-10s %d\n", chain, n)
	}
}
