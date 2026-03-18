package fetcher

import (
	"context"

	"github.com/math-bi2/ideas/pkg/models"
)

type Fetcher interface {
	Name() string
	FetchPrices(ctx context.Context, assets []string) ([]models.Price, error)
}
