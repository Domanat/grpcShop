package postgres

import (
	"context"
	"errors"
	"fmt"

	"shop/internal/model"
	db "shop/internal/repository/postgres/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductNotFound = errors.New("product not found")

type ProductRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool, queries: db.New(pool)}
}

func (p *ProductRepository) Create(ctx context.Context, name string, price int64) (int64, error) {

	newId, err := p.queries.CreateProduct(ctx, db.CreateProductParams{Name: name, Price: price})
	if err != nil {
		return -1, err
	}

	return newId, nil
}

func (p *ProductRepository) GetById(ctx context.Context, id int64) (model.Product, error) {

	dbProduct, err := p.queries.GetProduct(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, fmt.Errorf("Get product: %d: %w", id, ErrProductNotFound)
		}
		return model.Product{}, fmt.Errorf("Get Product %d: %w", id, err)
	}

	modProduct := model.Product{
		ID:    dbProduct.ID,
		Name:  dbProduct.Name,
		Price: dbProduct.Price,
	}

	return modProduct, nil
}

func (p *ProductRepository) GetList(ctx context.Context, limit int) ([]model.Product, error) {
	dbProducts, err := p.queries.ListProducts(ctx)
	if err != nil {
		return []model.Product{}, err
	}

	var modProducts []model.Product

	for _, val := range dbProducts {
		modProducts = append(modProducts, model.Product{
			ID:    val.ID,
			Name:  val.Name,
			Price: val.Price,
		})
	}

	return modProducts, nil
}
func (p *ProductRepository) UpdatePrice(ctx context.Context, id int64, newPrice int64) error {
	rows, err := p.queries.UpdatePrice(ctx, db.UpdatePriceParams{ID: id, Price: newPrice})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrProductNotFound
	}

	return nil
}

func (p *ProductRepository) DeleteProduct(ctx context.Context, id int64) error {
	rows, err := p.queries.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrProductNotFound
	}

	return nil
}

func (p *ProductRepository) UpdateTwoPrices(
	ctx context.Context,
	firstID, firstPrice int64,
	secondID, secondPrice int64,
) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	qtx := p.queries.WithTx(tx)

	rows, err := qtx.UpdatePrice(ctx, db.UpdatePriceParams{
		ID:    firstID,
		Price: firstPrice,
	})

	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrProductNotFound
	}

	rows, err = qtx.UpdatePrice(ctx, db.UpdatePriceParams{
		ID:    secondID,
		Price: secondPrice,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrProductNotFound
	}

	return tx.Commit(ctx)
}
