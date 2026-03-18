package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	StablecoinPrice        *prometheus.GaugeVec
	StablecoinPegDeviation *prometheus.GaugeVec
	PriceFetchDuration     *prometheus.HistogramVec
	PriceFetchErrors       *prometheus.CounterVec
	AlertsTriggered        *prometheus.CounterVec
	HTTPRequestDuration    *prometheus.HistogramVec
}

// New creates and registers metrics with the provided registerer.
// Pass prometheus.DefaultRegisterer for production use.
func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		StablecoinPrice: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "stablecoin_price",
				Help: "Current price of stablecoin assets",
			},
			[]string{"asset", "source"},
		),
		StablecoinPegDeviation: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "stablecoin_peg_deviation",
				Help: "Deviation from peg (|price - 1.00|)",
			},
			[]string{"asset"},
		),
		PriceFetchDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "price_fetch_duration_seconds",
				Help:    "Duration of price fetch operations",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"source"},
		),
		PriceFetchErrors: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "price_fetch_errors_total",
				Help: "Total number of price fetch errors",
			},
			[]string{"source", "asset"},
		),
		AlertsTriggered: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "alerts_triggered_total",
				Help: "Total number of alerts triggered",
			},
			[]string{"asset", "severity"},
		),
		HTTPRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "Duration of HTTP requests",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),
	}

	reg.MustRegister(
		m.StablecoinPrice,
		m.StablecoinPegDeviation,
		m.PriceFetchDuration,
		m.PriceFetchErrors,
		m.AlertsTriggered,
		m.HTTPRequestDuration,
	)

	return m
}
