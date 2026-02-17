package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var AuthDB *mongo.Database
var AppDB *mongo.Database

func ConnectDB() {

	log.Println("Connecting to MongoDB...")

	client, err := mongo.Connect(
		context.Background(),
		options.Client().ApplyURI(AppConfig.MongoURI),
	)

	if err != nil {
		log.Fatal("MongoDB client creation failed:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)

	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	Client = client

	AuthDB = client.Database(AppConfig.AuthDBName)

	AppDB = client.Database(AppConfig.AppDBName)

	log.Println("MongoDB connected successfully")
	log.Println("Auth Database:", AppConfig.AuthDBName)
	log.Println("App Database:", AppConfig.AppDBName)
}
