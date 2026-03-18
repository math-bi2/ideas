package api

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/math-bi2/ideas/internal/store"
	"github.com/math-bi2/ideas/pkg/metrics"
	"github.com/math-bi2/ideas/pkg/models"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	store        *store.Store
	metrics      *metrics.Metrics
	logger       *slog.Logger
	startTime    time.Time
	sourceStatus map[string]string
	mu           sync.RWMutex
}

func NewHandler(store *store.Store, m *metrics.Metrics, logger *slog.Logger) *Handler {
	return &Handler{
		store:        store,
		metrics:      m,
		logger:       logger,
		startTime:    time.Now(),
		sourceStatus: make(map[string]string),
	}
}

func (h *Handler) SetupRoutes(r *gin.Engine) {
	r.Use(RequestIDMiddleware())
	r.Use(LoggingMiddleware(h.logger))
	r.Use(MetricsMiddleware(h.metrics))

	r.GET("/prices", h.GetPrices)
	r.GET("/prices/:asset", h.GetPrice)
	r.GET("/health", h.GetHealth)
	r.GET("/alerts", h.GetAlerts)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
}

func (h *Handler) GetPrices(c *gin.Context) {
	prices := h.store.GetAllPrices()
	c.JSON(http.StatusOK, prices)
}

func (h *Handler) GetPrice(c *gin.Context) {
	asset := c.Param("asset")
	price, ok := h.store.GetPrice(asset)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error":      "asset not found",
			"request_id": c.GetString(string(requestIDKey)),
		})
		return
	}
	c.JSON(http.StatusOK, price)
}

func (h *Handler) GetHealth(c *gin.Context) {
	h.mu.RLock()
	sources := make(map[string]string)
	for k, v := range h.sourceStatus {
		sources[k] = v
	}
	h.mu.RUnlock()

	uptime := time.Since(h.startTime).Round(time.Second).String()
	status := models.HealthStatus{
		Status:    "ok",
		Uptime:    uptime,
		Sources:   sources,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, status)
}

func (h *Handler) GetAlerts(c *gin.Context) {
	alerts := h.store.GetActiveAlerts()
	if alerts == nil {
		alerts = []*models.Alert{}
	}
	c.JSON(http.StatusOK, alerts)
}

func (h *Handler) UpdateSourceStatus(source, status string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sourceStatus[source] = status
}
