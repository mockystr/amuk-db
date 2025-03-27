package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	err := rdb.Set(ctx, "key", "value", 100*time.Millisecond).Err()
	if err != nil {
		panic(err)
	}

	var val string

	//val, err := rdb.Get(ctx, "key").Result()
	//if err != nil {
	//	fmt.Println(err)
	//}
	//fmt.Println("key", val)

	time.Sleep(101 * time.Millisecond)
	val, err = rdb.Get(ctx, "key").Result()
	if err != nil {
		fmt.Printf("redis error: %s", err)
	} else {
		fmt.Println("key", val)
	}
}
