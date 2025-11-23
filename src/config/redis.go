package config

import (
	"context"
	"log"
	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis() {
	Redis = redis.NewClient(&redis.Options{
		Addr:     "redis-18678.crce179.ap-south-1-1.ec2.cloud.redislabs.com:18678",
		Username: "default",
		Password: "TKNsAgh0xD3777rTDYEokgjbKCfElxEH",
		DB:       0,
	})

	ctx := context.Background()
	err := Redis.Ping(ctx).Err()

	if err != nil {
		log.Fatal("Redis Connection Failed:", err)
	}
	log.Println("Redis Connected")
}