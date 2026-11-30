package redis_product

import (
	"context"
	"shop/internal/model"
	"shop/internal/repository/postgres/sqlc/cached"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

type CachedProductRepository struct {
	repo  cached.ProductRepository
	cache *redis.Client
	group singleflight.Group
	ttl   time.Duration
}

func NewCachedProductRepository(repo cached.ProductRepository, cache *redis.Client, ttl time.Duration) *CachedProductRepository {
	return &CachedProductRepository{repo: repo, cache: cache, ttl: ttl}
}

func (r *CachedProductRepository) GetById(
	ctx context.Context,
	id int64,
) (model.Product, error) {

	// strId := fmt.Sprintf("product:%d", int(id))
	// value, err := redisClient.Get(ctx, strId).Result()
	// if errors.Is(err, redis.Nil) {
	// 	//cache miss
	// 	product, err := r.repo.GetById(ctx, id)
	// 	if err != nil {
	// 		if errors.Is(err, postgres.ErrProductNotFound) {
	// 			fmt.Println("No product found")
	// 		} else {
	// 			log.Fatal("Error")
	// 		}
	// 	}

	// 	err = json.Unmarshal(product, strProduct)

	// 	err = r.cache.Set(ctx, strId)

	// 	return product, nil
	// }
}

func (r *CachedProductRepository) UpdatePrice(
	ctx context.Context,
	id int64,
	price int64,
) error {

}
