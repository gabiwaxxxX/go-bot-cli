package mongodb

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type Person struct {
	Name string
	Age  int
}

func Main() {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))

	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	if err := client.Ping(context.TODO(), readpref.Primary()); err != nil {
		panic(err)
	}

	collection := client.Database("example").Collection("people")
	person := Person{Name: "John", Age: 25}
	_, err = collection.InsertOne(context.TODO(), person)

	cursor, err := collection.Find(context.TODO(), bson.D{})
	var results []Person
	if err = cursor.All(context.TODO(), &results); err != nil {
		log.Fatal("Error:", err)
	}

	for _, result := range results {
		fmt.Println(result.Name, result.Age)
	}

	filter := bson.D{{"name", "John"}}
	update := bson.D{
		{"$set", bson.D{
			{"age", 30},
		}},
	}
	_, err = collection.UpdateOne(context.TODO(), filter, update)

	_, err = collection.DeleteOne(context.TODO(), bson.D{{"name", "John"}})

}
