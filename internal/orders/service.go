package orders

import (
	"context"
	"errors"
	"fmt"

	repo "github.com/aneesh1213/ecom/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product has not enough stock")
)


type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}


func NewSerivce(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{repo: repo, db:db}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error){
	// validate payload

	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("customer ID is required")
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one item is required")
	}

	txn, err := s.db.Begin(ctx);

	if err != nil {				
		return repo.Order{}, err    
	}

	defer txn.Rollback(ctx)

	qtx := s.repo.WithTx(txn)
	// create order

	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}

	// look for if product exist

	for _, item := range tempOrder.Items {
		product, err := s.repo.FindProductByID(ctx, item.ProductID)
		if err != nil{
			return repo.Order{}, ErrProductNotFound;
		}

		if product.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		// create order item

		_, err = qtx.CreateOrderITem(ctx, repo.CreateOrderITemParams{
			OrderID: order.ID,
			ProductID: item.ProductID,
			Quantity: item.Quantity,
			PriceCents: product.PriceInCenters,
		})

		if err != nil {
			return repo.Order{}, nil
		}
	}

	txn.Commit(ctx)
	return order, nil
}