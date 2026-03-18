package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
)

// binanceSymbols maps asset tickers to Binance spot trading pairs.
// USDT is priced via USDCUSDT (inverted), USDC and DAI use USDT as quote.
var binanceSymbols = map[string]string{
	"USDT": "USDCUSDT",
	"USDC": "USDCUSDT",
	"DAI":  "DAIUSDT",
}

// binanceInvert indicates symbols whose price should be inverted (1/price)
// to express the asset in USD terms (e.g. USDCUSDT gives USDC/USDT; inverting
// gives USDT price relative to USDC ≈ USD).
var binanceInvert = map[string]bool{
	"USDT": true,
}

type BinanceFetcher struct {
	baseURL string
	client  *http.Client
	logger  *slog.Logger
	metrics *metrics.Metrics
}

func NewBinance(baseURL string, logger *slog.Logger, m *metrics.Metrics) *BinanceFetcher {
	return &BinanceFetcher{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
		logger:  logger,
		metrics: m,
	}
}

func (f *BinanceFetcher) Name() string { return "binance" }

func (f *BinanceFetcher) FetchPrices(ctx context.Context, assets []string) ([]models.Price, error) {
	start := time.Now()
	defer func() {
		f.metrics.PriceFetchDuration.WithLabelValues(f.Name()).Observe(time.Since(start).Seconds())
	}()

	var prices []models.Price
	now := time.Now()

	for _, asset := range assets {
		symbol, ok := binanceSymbols[asset]
		if !ok {
			f.logger.Warn("no binance symbol for asset", "asset", asset)
			continue
		}

		url := fmt.Sprintf("%s/api/v3/ticker/price?symbol=%s", f.baseURL, symbol)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			f.logger.Warn("failed to create binance request", "asset", asset, "error", err)
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
			continue
		}

		resp, err := f.client.Do(req)
		if err != nil {
			f.logger.Warn("failed to fetch binance price", "asset", asset, "error", err)
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			f.logger.Warn("binance returned non-200 status", "asset", asset, "status", resp.StatusCode)
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
			continue
		}

		var result struct {
			Symbol string `json:"symbol"`
			Price  string `json:"price"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			f.logger.Warn("failed to decode binance response", "asset", asset, "error", err)
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
			continue
		}
		resp.Body.Close()

		price, err := strconv.ParseFloat(result.Price, 64)
		if err != nil {
			f.logger.Warn("failed to parse binance price", "asset", asset, "price_str", result.Price, "error", err)
			f.metrics.PriceFetchErrors.WithLabelValues(f.Name(), asset).Inc()
			continue
		}

		if binanceInvert[asset] && math.Abs(price) >= 1e-10 {
			price = 1.0 / price
		}

		prices = append(prices, models.Price{
			Asset:     asset,
			Price:     price,
			Source:    f.Name(),
			Timestamp: now,
		})
		f.metrics.StablecoinPrice.WithLabelValues(asset, f.Name()).Set(price)
	}

	return prices, nil
}
