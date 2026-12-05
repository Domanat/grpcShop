package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	productv1 "shop/api/product/v1"
	rediscache "shop/internal/cache/redis"
	"shop/internal/model"
	"shop/internal/storage/postgres"
	redis_product "shop/internal/storage/redis"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	redis "github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Repository interface {
	GetById(ctx context.Context, id int64) (model.Product, error)
	UpdatePrice(ctx context.Context, id int64, newPrice int64) error
}

type Server struct {
	productv1.UnimplementedProductServiceServer

	repo        Repository
	redisClient *redis.Client
	pool        *pgxpool.Pool
}

func (s *Server) Close() {
	s.redisClient.Close()
	s.pool.Close()
}

func (s *Server) Init(ctx context.Context) error {

	initCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	var err error
	// Create postgres

	dsn, ok := os.LookupEnv("POSTGRES_DSN")
	if !ok {
		return fmt.Errorf("Can't find POSTGRES_DSN")
	}

	s.pool, err = postgres.NewPool(initCtx, dsn)
	if err != nil {
		return err
	}

	productRepos := postgres.NewProductRepository(s.pool)

	// Create Redis
	redisAddr, ok := os.LookupEnv("REDIS_ADDR")
	if !ok {
		return fmt.Errorf("Can't get redis addr")
	}

	s.redisClient, err = rediscache.NewClient(initCtx, redisAddr)
	if err != nil {
		s.pool.Close()
		return err
	}

	cachedRepos := redis_product.NewCachedProductRepository(productRepos, s.redisClient, 90*time.Hour)

	s.repo = cachedRepos

	return nil
}

func (s *Server) GetProduct(ctx context.Context, inReq *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	log.Println("Inside get product")
	val, err := s.repo.GetById(ctx, inReq.Id)
	if err != nil {
		if errors.Is(err, postgres.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, "Product not found")
		} else {
			return nil, err
		}

	} else {
		return &productv1.GetProductResponse{Product: &productv1.Product{Id: val.ID, Price: val.Price, Name: val.Name}}, nil
	}
}

func LoggingInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	log.Printf("Logging user\n")
	resp, err = handler(ctx, req)

	log.Printf("After handler\n")
	return resp, err
}

func ValidatorInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	log.Println("Do some validation")

	switch r := req.(type) {
	case *productv1.GetProductRequest:
		if r.Id <= 0 {
			return nil, status.Error(
				codes.InvalidArgument,
				"Product id must be positive",
			)
		}
	}

	resp, err := handler(ctx, req)
	log.Println("After validation")
	return resp, err
}

func (s *Server) ListProducts(in *productv1.ListProductsRequest, stream grpc.ServerStreamingServer[productv1.Product]) error {
	// for _, val := range s.products {
	// 	if stream.Context().Err() != nil {
	// 		return stream.Context().Err()
	// 	}
	// 	time.Sleep(1 * time.Second)

	// 	if err := stream.Send(val); err != nil {
	// 		return err
	// 	}
	// }

	return nil
}
