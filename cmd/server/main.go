package main

import (
	"context"
	"fmt"
	"log"
	"shop/internal/cache/redis"
	"shop/internal/storage/postgres"
	redis_product "shop/internal/storage/redis"
	"time"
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

	dsn := "postgres://myuser:mypassword@localhost:5433/mydb?sslmode=disable"

	// if err := migrations.Up(dsn); err != nil {
	// 	log.Fatalf("database migrations: %v", err)
	// }

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	ProductRep := postgres.NewProductRepository(pool)

	redisClient, err := redis.NewClient(ctx, "localhost:6379")
	if err != nil {
		log.Fatal(err)
	}

	defer redisClient.Close()

	CachedRepo := redis_product.NewCachedProductRepository(ProductRep, redisClient, 90*time.Hour)

	product, err := CachedRepo.GetById(ctx, 1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(product)

	product, err = CachedRepo.GetById(ctx, 2)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(product)

	err = CachedRepo.UpdatePrice(ctx, 1, 9999)
	if err != nil {
		log.Fatal(err)
	}
}
