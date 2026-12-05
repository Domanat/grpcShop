package redis_product

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	timeout "shop/internal"
	"shop/internal/model"
	"shop/internal/repository/postgres/sqlc/cached"
	"shop/internal/storage/postgres"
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

	strId := fmt.Sprintf("product:%d", id)
	value, err := r.cache.Get(ctx, strId).Bytes()
	if err != nil {

		// Run singleflight
		result, err, _ := r.group.Do(strId, func() (any, error) {
			dbCtx, cancel := context.WithTimeout(context.Background(), timeout.GetInitTimeout())
			defer cancel()

			product, err := r.repo.GetById(dbCtx, id)
			if err != nil {
				if errors.Is(err, postgres.ErrProductNotFound) {
					fmt.Println("No product found")
					return model.Product{}, postgres.ErrProductNotFound
				} else {
					return model.Product{}, err
				}
			}

			jsProduct, err := json.Marshal(product)
			if err != nil {
				log.Println("Can't marshall result")
				return product, nil
			}

			err = r.cache.Set(dbCtx, strId, jsProduct, r.ttl).Err()
			if err != nil {
				log.Println("can't add to redis")
				return product, nil
			}

			return product, nil
		})

		if err != nil {
			return model.Product{}, err
		}

		return result.(model.Product), nil

	} else {
		var product model.Product
		err = json.Unmarshal(value, &product)
		if err != nil {
			log.Println(err)
			return model.Product{}, err
		}
		return product, nil
	}
}

func (r *CachedProductRepository) UpdatePrice(
	ctx context.Context,
	id int64,
	newPrice int64,
) error {
	err := r.repo.UpdatePrice(ctx, id, newPrice)
	if err != nil {
		if errors.Is(err, postgres.ErrProductNotFound) {
			return postgres.ErrProductNotFound
		}
	}

	strKey := fmt.Sprintf("product:%d", id)
	_, err = r.cache.Del(ctx, strKey).Result()
	if err != nil {
		log.Println("nothing to delete")
		return err
	}

	return nil
}
