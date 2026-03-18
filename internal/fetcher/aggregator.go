package fetcher

import (
	"context"
	"log/slog"
	"sync"

	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
)

type Aggregator struct {
	fetchers []Fetcher
	logger   *slog.Logger
	metrics  *metrics.Metrics
}

func NewAggregator(fetchers []Fetcher, logger *slog.Logger, m *metrics.Metrics) *Aggregator {
	return &Aggregator{
		fetchers: fetchers,
		logger:   logger,
		metrics:  m,
	}
}

func (a *Aggregator) FetchAll(ctx context.Context, assets []string) []models.Price {
	resultCh := make(chan []models.Price, len(a.fetchers))
	var wg sync.WaitGroup

	for _, f := range a.fetchers {
		wg.Add(1)
		go func(f Fetcher) {
			defer wg.Done()
			prices, err := f.FetchPrices(ctx, assets)
			if err != nil {
				a.logger.Error("fetcher error", "source", f.Name(), "error", err)
				resultCh <- nil
				return
			}
			resultCh <- prices
		}(f)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var all []models.Price
	for prices := range resultCh {
		all = append(all, prices...)
	}
	return all
}
