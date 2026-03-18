package store

import (
	"sync"

	"github.com/math-bi2/ideas/pkg/models"
)

type Store struct {
	mu     sync.RWMutex
	prices map[string]*models.AggregatedPrice
	alerts map[string]*models.Alert
}

func New() *Store {
	return &Store{
		prices: make(map[string]*models.AggregatedPrice),
		alerts: make(map[string]*models.Alert),
	}
}

func (s *Store) SetPrice(asset string, p *models.AggregatedPrice) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices[asset] = p
}

func (s *Store) GetPrice(asset string) (*models.AggregatedPrice, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.prices[asset]
	return p, ok
}

func (s *Store) GetAllPrices() []*models.AggregatedPrice {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.AggregatedPrice, 0, len(s.prices))
	for _, p := range s.prices {
		result = append(result, p)
	}
	return result
}

func (s *Store) SetAlert(alert *models.Alert) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[alert.ID] = alert
}

func (s *Store) GetAlert(id string) (*models.Alert, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.alerts[id]
	return a, ok
}

func (s *Store) GetActiveAlerts() []*models.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*models.Alert
	for _, a := range s.alerts {
		if a.Status != "resolved" {
			result = append(result, a)
		}
	}
	return result
}

func (s *Store) ResolveAlert(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.alerts[id]; ok {
		a.Status = "resolved"
	}
}
