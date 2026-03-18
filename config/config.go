package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port int    `yaml:"port"`
		Host string `yaml:"host"`
	} `yaml:"server"`
	Monitor struct {
		FetchIntervalSeconds int      `yaml:"fetch_interval_seconds"`
		Assets               []string `yaml:"assets"`
	} `yaml:"monitor"`
	Thresholds struct {
		WarningDeviation  float64 `yaml:"warning_deviation"`
		CriticalDeviation float64 `yaml:"critical_deviation"`
	} `yaml:"thresholds"`
	Alerting struct {
		DebounceSeconds int `yaml:"debounce_seconds"`
	} `yaml:"alerting"`
	Log struct {
		Level string `yaml:"level"`
	} `yaml:"log"`
	Sources struct {
		CoinGeckoBaseURL string `yaml:"coingecko_base_url"`
		BinanceBaseURL   string `yaml:"binance_base_url"`
	} `yaml:"sources"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Default() *Config {
	cfg := &Config{}
	cfg.Server.Port = 8080
	cfg.Server.Host = "0.0.0.0"
	cfg.Monitor.FetchIntervalSeconds = 30
	cfg.Monitor.Assets = []string{"USDT", "USDC", "DAI"}
	cfg.Thresholds.WarningDeviation = 0.005
	cfg.Thresholds.CriticalDeviation = 0.02
	cfg.Alerting.DebounceSeconds = 60
	cfg.Log.Level = "info"
	cfg.Sources.CoinGeckoBaseURL = "https://api.coingecko.com/api/v3"
	cfg.Sources.BinanceBaseURL = "https://api.binance.com"
	return cfg
}
