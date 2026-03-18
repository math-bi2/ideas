package models

import "time"

type Price struct {
	Asset     string    `json:"asset"`
	Price     float64   `json:"price"`
	Source    string    `json:"source"`
	Timestamp time.Time `json:"timestamp"`
}

type AggregatedPrice struct {
	Asset     string    `json:"asset"`
	Price     float64   `json:"price"`
	Deviation float64   `json:"deviation"`
	Sources   []string  `json:"sources"`
	Timestamp time.Time `json:"timestamp"`
}

type Alert struct {
	ID        string    `json:"id"`
	Asset     string    `json:"asset"`
	Severity  string    `json:"severity"`
	Price     float64   `json:"price"`
	Deviation float64   `json:"deviation"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HealthStatus struct {
	Status    string            `json:"status"`
	Uptime    string            `json:"uptime"`
	Sources   map[string]string `json:"sources"`
	Timestamp time.Time         `json:"timestamp"`
}
