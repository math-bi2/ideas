package store

import (
	"testing"
	"time"

	"github.com/math-bi2/ideas/pkg/models"
)

func TestSetGetPrice(t *testing.T) {
	s := New()
	p := &models.AggregatedPrice{
		Asset:     "USDT",
		Price:     1.001,
		Deviation: 0.001,
		Sources:   []string{"coingecko"},
		Timestamp: time.Now(),
	}
	s.SetPrice("USDT", p)
	got, ok := s.GetPrice("USDT")
	if !ok {
		t.Fatal("expected price to exist")
	}
	if got.Asset != "USDT" {
		t.Errorf("expected USDT, got %s", got.Asset)
	}
	if got.Price != 1.001 {
		t.Errorf("expected 1.001, got %f", got.Price)
	}
}

func TestGetAllPrices(t *testing.T) {
	s := New()
	s.SetPrice("USDT", &models.AggregatedPrice{Asset: "USDT", Price: 1.0})
	s.SetPrice("USDC", &models.AggregatedPrice{Asset: "USDC", Price: 0.999})
	prices := s.GetAllPrices()
	if len(prices) != 2 {
		t.Errorf("expected 2 prices, got %d", len(prices))
	}
}

func TestSetAlertGetActiveAlerts(t *testing.T) {
	s := New()
	alert := &models.Alert{
		ID:       "alert-1",
		Asset:    "USDT",
		Severity: "warning",
		Status:   "triggered",
	}
	s.SetAlert(alert)
	active := s.GetActiveAlerts()
	if len(active) != 1 {
		t.Fatalf("expected 1 active alert, got %d", len(active))
	}
	if active[0].ID != "alert-1" {
		t.Errorf("expected alert-1, got %s", active[0].ID)
	}
}

func TestResolveAlert(t *testing.T) {
	s := New()
	alert := &models.Alert{
		ID:     "alert-2",
		Asset:  "USDC",
		Status: "active",
	}
	s.SetAlert(alert)
	s.ResolveAlert("alert-2")
	active := s.GetActiveAlerts()
	if len(active) != 0 {
		t.Errorf("expected 0 active alerts after resolve, got %d", len(active))
	}
	got, ok := s.GetAlert("alert-2")
	if !ok {
		t.Fatal("expected alert to still exist")
	}
	if got.Status != "resolved" {
		t.Errorf("expected resolved, got %s", got.Status)
	}
}
