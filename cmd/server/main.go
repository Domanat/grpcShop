package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"shop/internal/migrations"
	"shop/internal/storage/postgres"
	redis_product "shop/internal/storage/redis"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	// lis, err := net.Listen("tcp", ":50051")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// myServ := server.Server{}
	// myServ.Init()

	// grpcServ := grpc.NewServer(grpc.ChainUnaryInterceptor(
	// 	server.LoggingInterceptor,
	// 	server.ValidatorInterceptor,
	// ))
	// productv1.RegisterProductServiceServer(grpcServ, &myServ)

	// reflection.Register(grpcServ)

	// log.Printf("Server started on 50051")

	// log.Fatal(grpcServ.Serve(lis))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	dsn := "postgres://app:secret@localhost:5432/products?sslmode=disable"

	if err := migrations.Up(dsn); err != nil {
		log.Fatalf("database migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	ProductRep := postgres.NewProductRepository(pool)

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	if err != nil {
		log.Fatal(err)
	}

	defer redisClient.Close()

	CachedRepo := redis_product.NewCachedProductRepository(ProductRep, redisClient, 60*time.Second)

	id, err := ProductRep.Create(ctx, "Jopa", 9999)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Created with id: ", id)

	product, err := CachedRepo.GetById(ctx, 889)
	

	fmt.Println(product)

	err = ProductRep.UpdatePrice(ctx, 67, 399)
	if err != nil {
		if errors.Is(err, postgres.ErrProductNotFound) {
			fmt.Println("No product found")
		} else {
			log.Fatal("Error")
		}
	}

	err = ProductRep.DeleteProduct(ctx, 152)
	if err != nil {
		if errors.Is(err, postgres.ErrProductNotFound) {
			fmt.Println("No product found")
		} else {
			log.Fatal("Error")
		}
	}

	fmt.Println("successfully delete row 1")

	err = ProductRep.UpdateTwoPrices(ctx, 2, 200, 3, 300)
	if err != nil {
		log.Fatal(err)
	}

}
