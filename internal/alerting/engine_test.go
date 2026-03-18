package alerting

import (
	"io"
	"log/slog"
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
		StablecoinPrice:        prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "t_price"}, []string{"asset", "source"}),
		StablecoinPegDeviation: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "t_dev"}, []string{"asset"}),
		PriceFetchDuration:     prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "t_fetch_dur"}, []string{"source"}),
		PriceFetchErrors:       prometheus.NewCounterVec(prometheus.CounterOpts{Name: "t_fetch_err"}, []string{"source", "asset"}),
		AlertsTriggered:        prometheus.NewCounterVec(prometheus.CounterOpts{Name: "t_alerts"}, []string{"asset", "severity"}),
		HTTPRequestDuration:    prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "t_http_dur"}, []string{"method", "path", "status"}),
	}
	reg.MustRegister(m.StablecoinPrice, m.StablecoinPegDeviation, m.PriceFetchDuration, m.PriceFetchErrors, m.AlertsTriggered, m.HTTPRequestDuration)
	return m
}

func newTestConfig() AlertConfig {
	return AlertConfig{
		WarningDeviation:  0.005,
		CriticalDeviation: 0.02,
		DebounceSeconds:   60,
	}
}

func TestAlertTriggeredWarning(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	e := New(s, m, newTestLogger(), newTestConfig())

	prices := map[string]*models.AggregatedPrice{
		"USDT": {Asset: "USDT", Price: 1.007, Deviation: 0.007, Timestamp: time.Now()},
	}
	e.Evaluate(prices)

	active := s.GetActiveAlerts()
	if len(active) != 1 {
		t.Fatalf("expected 1 active alert, got %d", len(active))
	}
	if active[0].Severity != "warning" {
		t.Errorf("expected warning severity, got %s", active[0].Severity)
	}
}

func TestAlertTriggeredCritical(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	e := New(s, m, newTestLogger(), newTestConfig())

	prices := map[string]*models.AggregatedPrice{
		"USDT": {Asset: "USDT", Price: 1.03, Deviation: 0.03, Timestamp: time.Now()},
	}
	e.Evaluate(prices)

	active := s.GetActiveAlerts()
	if len(active) != 1 {
		t.Fatalf("expected 1 active alert, got %d", len(active))
	}
	if active[0].Severity != "critical" {
		t.Errorf("expected critical severity, got %s", active[0].Severity)
	}
}

func TestAlertDebounce(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	cfg := AlertConfig{
		WarningDeviation:  0.005,
		CriticalDeviation: 0.02,
		DebounceSeconds:   3600, // very long debounce
	}
	e := New(s, m, newTestLogger(), cfg)

	prices := map[string]*models.AggregatedPrice{
		"USDT": {Asset: "USDT", Price: 1.007, Deviation: 0.007, Timestamp: time.Now()},
	}
	e.Evaluate(prices)
	e.Evaluate(prices) // second call should be debounced

	active := s.GetActiveAlerts()
	if len(active) != 1 {
		t.Errorf("expected 1 alert (debounced), got %d", len(active))
	}
}

func TestAlertResolution(t *testing.T) {
	s := store.New()
	m := newTestMetrics()
	e := New(s, m, newTestLogger(), newTestConfig())

	// Trigger alert
	prices := map[string]*models.AggregatedPrice{
		"USDT": {Asset: "USDT", Price: 1.007, Deviation: 0.007, Timestamp: time.Now()},
	}
	e.Evaluate(prices)

	active := s.GetActiveAlerts()
	if len(active) != 1 {
		t.Fatalf("expected 1 active alert before resolution")
	}

	// Resolve by bringing deviation below threshold
	prices = map[string]*models.AggregatedPrice{
		"USDT": {Asset: "USDT", Price: 1.0, Deviation: 0.0, Timestamp: time.Now()},
	}
	e.Evaluate(prices)

	active = s.GetActiveAlerts()
	if len(active) != 0 {
		t.Errorf("expected 0 active alerts after resolution, got %d", len(active))
	}
}
