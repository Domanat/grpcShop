package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"shop/internal/cache/redis"
	"time"

	extRedis "github.com/redis/go-redis/v9"
)

func UseRedis(ctx context.Context) {
	redisClient, err := redis.NewClient(ctx, "localhost:6379")
	if err != nil {
		log.Fatal(err)
	}

	defer redisClient.Close()

	err = redisClient.Set(ctx, "product:1", "phone", 60*time.Second).Err()
	if err != nil {
		log.Fatal(err)
	}

	value, err := redisClient.Get(ctx, "product:1").Result()
	if errors.Is(err, extRedis.Nil) {
		//Cache miss
		// Go to postgres
		fmt.Println("Making request to postgres")
	} else if err != nil {
		//redis error
		log.Fatal(err)
	} else {
		// cache hit
		fmt.Println("Found ", value)
	}

	err = redisClient.Del(ctx, "product:1").Err()
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// defer conn.Close()

	// myClient := productv1.NewProductServiceClient(conn)

	// ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	// defer cancel()

	// // For Unary
	// productResp, err := myClient.GetProduct(ctx, &productv1.GetProductRequest{Id: 2})
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// log.Printf("Result: %s\n", productResp.Product.Name)

	// For Stream
	// stream, err := myClient.ListProducts(ctx, &productv1.ListProductsRequest{})
	// if err != nil {
	// 	log.Fatal(err)
	// 	return
	// }
	// for {
	// 	product, err := stream.Recv()
	// 	if err == io.EOF {
	// 		break
	// 	}
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}

	// 	log.Printf("product : %s", product.Name)
	// }

	// Database work

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	UseRedis(ctx)

}
