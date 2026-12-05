package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	productv1 "shop/api/product/v1"
	"shop/internal/server"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	servAddr, ok := os.LookupEnv("GRPC_ADDR")
	if !ok {
		log.Fatal("Can't get GRPC serv addr")
	}

	lis, err := net.Listen("tcp", servAddr)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Create my server
	myServ := server.Server{}
	err = myServ.Init(ctx)
	if err != nil {
		log.Fatalf("Error init server: %v", err)
	}
	defer myServ.Close()

	// Create grpc server
	grpcServ := grpc.NewServer(grpc.ChainUnaryInterceptor(
		server.LoggingInterceptor,
		server.ValidatorInterceptor,
	))
	productv1.RegisterProductServiceServer(grpcServ, &myServ)

	reflection.Register(grpcServ)

	go func() {
		<-ctx.Done()
		log.Println("Shutting down")

		done := make(chan struct{})
		go func() {
			grpcServ.GracefulStop()
			close(done)
		}()

		select {
		case <-done:
			log.Println("gRPC server stopped")
		case <-time.After(5 * time.Second):
			log.Println("Graceful shutdown timed out")
			grpcServ.Stop()
		}
	}()

	log.Printf("Server started on 50051")

	grpcServ.Serve(lis)
}
