package processor

import (
	"io"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/math-bi2/ideas/internal/store"
	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
	"github.com/prometheus/client_golang/prometheus"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func newTestMetrics() *metrics.Metrics {
	reg := prometheus.NewRegistry()
	m := &metrics.Metrics{
		StablecoinPrice:        prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "test_stablecoin_price"}, []string{"asset", "source"}),
		StablecoinPegDeviation: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "test_peg_deviation"}, []string{"asset"}),
		PriceFetchDuration:     prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "test_fetch_duration"}, []string{"source"}),
		PriceFetchErrors:       prometheus.NewCounterVec(prometheus.CounterOpts{Name: "test_fetch_errors"}, []string{"source", "asset"}),
		AlertsTriggered:        prometheus.NewCounterVec(prometheus.CounterOpts{Name: "test_alerts_triggered"}, []string{"asset", "severity"}),
		HTTPRequestDuration:    prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "test_http_duration"}, []string{"method", "path", "status"}),
	}
	reg.MustRegister(m.StablecoinPrice, m.StablecoinPegDeviation, m.PriceFetchDuration, m.PriceFetchErrors, m.AlertsTriggered, m.HTTPRequestDuration)
	return m
}

func TestProcessAggregation(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	logger := newTestLogger()
	p := New(s, m, logger)

	prices := []models.Price{
		{Asset: "USDT", Price: 1.002, Source: "coingecko", Timestamp: time.Now()},
		{Asset: "USDT", Price: 1.000, Source: "binance", Timestamp: time.Now()},
	}

	result := p.Process(prices)
	agg, ok := result["USDT"]
	if !ok {
		t.Fatal("expected USDT in result")
	}

	expectedAvg := 1.001
	if math.Abs(agg.Price-expectedAvg) > 1e-9 {
		t.Errorf("expected avg price %f, got %f", expectedAvg, agg.Price)
	}

	expectedDev := math.Abs(expectedAvg - 1.0)
	if math.Abs(agg.Deviation-expectedDev) > 1e-9 {
		t.Errorf("expected deviation %f, got %f", expectedDev, agg.Deviation)
	}

	if len(agg.Sources) != 2 {
		t.Errorf("expected 2 sources, got %d", len(agg.Sources))
	}
}

func TestProcessDeviationBelowPeg(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	logger := newTestLogger()
	p := New(s, m, logger)

	prices := []models.Price{
		{Asset: "DAI", Price: 0.98, Source: "coingecko", Timestamp: time.Now()},
	}

	result := p.Process(prices)
	agg, ok := result["DAI"]
	if !ok {
		t.Fatal("expected DAI in result")
	}
	expectedDev := 0.02
	if math.Abs(agg.Deviation-expectedDev) > 1e-9 {
		t.Errorf("expected deviation %f, got %f", expectedDev, agg.Deviation)
	}
}

func TestProcessStoreUpdate(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	logger := newTestLogger()
	p := New(s, m, logger)

	prices := []models.Price{
		{Asset: "USDC", Price: 0.995, Source: "coingecko", Timestamp: time.Now()},
	}
	p.Process(prices)

	stored, ok := s.GetPrice("USDC")
	if !ok {
		t.Fatal("expected USDC in store")
	}
	if math.Abs(stored.Price-0.995) > 1e-9 {
		t.Errorf("expected 0.995, got %f", stored.Price)
	}
}
