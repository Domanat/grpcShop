package cached

import (
	"context"
	"shop/internal/model"
)

type ProductRepository interface {
	GetById(ctx context.Context, id int64) (model.Product, error)
	UpdatePrice(ctx context.Context, id int64, price int64) error
}
