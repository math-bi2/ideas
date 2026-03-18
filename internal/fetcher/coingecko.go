package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
)

var coinGeckoIDs = map[string]string{
	"USDT": "tether",
	"USDC": "usd-coin",
	"DAI":  "dai",
}

type CoinGeckoFetcher struct {
	baseURL string
	client  *http.Client
	logger  *slog.Logger
	metrics *metrics.Metrics
}

func NewCoinGecko(baseURL string, logger *slog.Logger, m *metrics.Metrics) *CoinGeckoFetcher {
	return &CoinGeckoFetcher{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
		logger:  logger,
		metrics: m,
	}
}

func (f *CoinGeckoFetcher) Name() string { return "coingecko" }

func (f *CoinGeckoFetcher) FetchPrices(ctx context.Context, assets []string) ([]models.Price, error) {
	start := time.Now()
	defer func() {
		f.metrics.PriceFetchDuration.WithLabelValues(f.Name()).Observe(time.Since(start).Seconds())
	}()

	ids := make([]string, 0, len(assets))
	idToAsset := make(map[string]string)
	for _, asset := range assets {
		if id, ok := coinGeckoIDs[asset]; ok {
			ids = append(ids, id)
			idToAsset[id] = asset
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}

	url := fmt.Sprintf("%s/simple/price?ids=%s&vs_currencies=usd", f.baseURL, strings.Join(ids, ","))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		for _, asset := range assets {
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
		}
		return nil, fmt.Errorf("fetching prices: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		for _, asset := range assets {
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
		}
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var raw map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	now := time.Now()
	prices := make([]models.Price, 0, len(raw))
	for id, currencies := range raw {
		asset, ok := idToAsset[id]
		if !ok {
			continue
		}
		usdPrice, ok := currencies["usd"]
		if !ok {
			continue
		}
		prices = append(prices, models.Price{
			Asset:     asset,
			Price:     usdPrice,
			Source:    f.Name(),
			Timestamp: now,
		})
		f.metrics.StablecoinPrice.WithLabelValues(asset, f.Name()).Set(usdPrice)
	}
	return prices, nil
}
