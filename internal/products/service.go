package products

import (
	"context"

	repo "github.com/aneesh1213/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
}

// initialize service 

type svc struct {
	// repo initializarion
	repo repo.Querier
}


func NewSerivce(repo repo.Querier) Service {
	return &svc{repo: repo}
}
 

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}