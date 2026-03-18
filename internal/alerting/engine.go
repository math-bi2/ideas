package alerting

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/math-bi2/ideas/internal/store"
	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
)

type AlertConfig struct {
	WarningDeviation  float64
	CriticalDeviation float64
	DebounceSeconds   int
}

type Engine struct {
	store     *store.Store
	metrics   *metrics.Metrics
	logger    *slog.Logger
	config    AlertConfig
	lastAlert map[string]time.Time
	mu        sync.Mutex
}

func New(store *store.Store, metrics *metrics.Metrics, logger *slog.Logger, cfg AlertConfig) *Engine {
	return &Engine{
		store:     store,
		metrics:   metrics,
		logger:    logger,
		config:    cfg,
		lastAlert: make(map[string]time.Time),
	}
}

func (e *Engine) Evaluate(prices map[string]*models.AggregatedPrice) {
	for asset, agg := range prices {
		e.evaluateAsset(asset, agg)
	}
}

func (e *Engine) evaluateAsset(asset string, agg *models.AggregatedPrice) {
	dev := agg.Deviation

	var severity string
	if dev >= e.config.CriticalDeviation {
		severity = "critical"
	} else if dev >= e.config.WarningDeviation {
		severity = "warning"
	}

	// Resolve existing active alerts when price is back within bounds
	if severity == "" {
		e.resolveActiveAlerts(asset)
		return
	}

	alertKey := fmt.Sprintf("%s-%s", asset, severity)

	e.mu.Lock()
	lastTime, exists := e.lastAlert[alertKey]
	debounce := time.Duration(e.config.DebounceSeconds) * time.Second
	if exists && time.Since(lastTime) < debounce {
		e.mu.Unlock()
		return
	}
	e.lastAlert[alertKey] = time.Now()
	e.mu.Unlock()

	alertID := fmt.Sprintf("%s-%d", alertKey, time.Now().UnixNano())
	now := time.Now()
	alert := &models.Alert{
		ID:        alertID,
		Asset:     asset,
		Severity:  severity,
		Price:     agg.Price,
		Deviation: dev,
		Message:   fmt.Sprintf("%s deviation of %.4f%% exceeds %s threshold", asset, dev*100, severity),
		Status:    "triggered",
		CreatedAt: now,
		UpdatedAt: now,
	}

	e.store.SetAlert(alert)
	e.metrics.AlertsTriggered.WithLabelValues(asset, severity).Inc()

	e.logger.Warn("alert triggered",
		"asset", asset,
		"severity", severity,
		"deviation", dev,
		"price", agg.Price,
		"alert_id", alertID,
	)
}

func (e *Engine) resolveActiveAlerts(asset string) {
	activeAlerts := e.store.GetActiveAlerts()
	for _, alert := range activeAlerts {
		if alert.Asset == asset {
			e.store.ResolveAlert(alert.ID)
			e.logger.Info("alert resolved", "asset", asset, "alert_id", alert.ID)
		}
	}
}
