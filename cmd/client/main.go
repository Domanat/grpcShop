package main

import (
	"context"
	"fmt"
	"log"
	productv1 "shop/api/product/v1"
	timeout "shop/internal"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func fetchProduct(client productv1.ProductServiceClient, id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout.GetInitTimeout())
	defer cancel()

	productResp, err := client.GetProduct(ctx, &productv1.GetProductRequest{Id: id})
	if err != nil {
		log.Print(err)
	}

	fmt.Println(productResp)
}

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	myClient := productv1.NewProductServiceClient(conn)

	//var num int

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	productResp, err := myClient.GetProduct(ctx, &productv1.GetProductRequest{Id: 1})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				log.Printf("Product not found: %s", st.Message())
			default:
				log.Printf("grpc error [%s]:%s", st.Code(), st.Message())
			}
		} else {
			log.Printf("non-grpc error: %v", err)
		}
	}

	fmt.Println(productResp)

	productResp, err = myClient.GetProduct(ctx, &productv1.GetProductRequest{Id: 2})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				log.Printf("Product not found: %s", st.Message())
			default:
				log.Printf("grpc error [%s]:%s", st.Code(), st.Message())
			}
		} else {
			log.Printf("non-grpc error: %v", err)
		}
	}

	fmt.Println(productResp)

	productResp, err = myClient.GetProduct(ctx, &productv1.GetProductRequest{Id: 666})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				log.Printf("Product not found: %s", st.Message())
			default:
				log.Printf("grpc error [%s]:%s", st.Code(), st.Message())
			}
		} else {
			log.Printf("non-grpc error: %v", err)
		}
	}

	fmt.Println(productResp)

	// for {
	// 	fmt.Print("Enter a number: ")
	// 	_, err := fmt.Scan(&num)
	// 	if err != nil {
	// 		fmt.Println("Wrong input: ", err)
	// 		continue
	// 	}

	// 	fetchProduct(myClient, int64(num))
	// }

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

}
