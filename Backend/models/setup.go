package models

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const db = "movies"
const collName = "movies"

// Replace with your MongoDB connection string
// Example: "mongodb+srv://username:password@cluster0.mongodb.net/?retryWrites=true&w=majority"
const connectionString = "mongodb://localhost:27017"

var mongoCLient *mongo.Client

func ConnectDatabse() error {
	clientOption := options.Client().ApplyURI(connectionString)
	client, err := mongo.Connect(context.TODO(), clientOption)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
		return err
	}

	// Verify connection
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
		return err
	}

	mongoCLient = client
	log.Println("Successfully connected to MongoDB")
	return nil
}
