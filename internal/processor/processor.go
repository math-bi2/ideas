package processor

import (
	"log/slog"
	"math"
	"time"

	"github.com/math-bi2/ideas/internal/store"
	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
)

type Processor struct {
	store   *store.Store
	metrics *metrics.Metrics
	logger  *slog.Logger
}

func New(store *store.Store, metrics *metrics.Metrics, logger *slog.Logger) *Processor {
	return &Processor{
		store:   store,
		metrics: metrics,
		logger:  logger,
	}
}

func (p *Processor) Process(prices []models.Price) map[string]*models.AggregatedPrice {
	byAsset := make(map[string][]models.Price)
	for _, price := range prices {
		byAsset[price.Asset] = append(byAsset[price.Asset], price)
	}

	result := make(map[string]*models.AggregatedPrice)
	for asset, assetPrices := range byAsset {
		var sum float64
		sources := make([]string, 0, len(assetPrices))
		for _, ap := range assetPrices {
			sum += ap.Price
			sources = append(sources, ap.Source)
		}
		avg := sum / float64(len(assetPrices))
		deviation := math.Abs(avg - 1.0)

		agg := &models.AggregatedPrice{
			Asset:     asset,
			Price:     avg,
			Deviation: deviation,
			Sources:   sources,
			Timestamp: time.Now(),
		}
		p.store.SetPrice(asset, agg)
		p.metrics.StablecoinPegDeviation.WithLabelValues(asset).Set(deviation)
		result[asset] = agg

		p.logger.Debug("processed price", "asset", asset, "avg_price", avg, "deviation", deviation)
	}
	return result
}
