package config

import (
	"context"
	"log"
	"os"
	"time"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client;

func ConnectDB() {
	mongoUri := os.Getenv("DB_CONNECT_STRING");
	if mongoUri == "" {
		log.Fatal("DB_CONNECT_STRING not found in .env");
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second);  // this is for try for try to 10sec only to connect with mongodb
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoUri))
	if err != nil {
		log.Fatal("Mongo Connect Error:", err);
	}

	if err := client.Ping(ctx, nil); err != nil { // checking with pinging if successfull connection happened or not
		log.Fatal("Mongo Ping Error:", err);
	}

	log.Println("MongoDB Connected Successfully!");

	Client = client;
}