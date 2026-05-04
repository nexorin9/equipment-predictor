package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds application configuration
type Config struct {
	// AlertThresholdDays is the number of days ahead to predict failures
	AlertThresholdDays int `yaml:"alert_threshold_days"`
	// ServiceLevelFactor is the service level coefficient for inventory calculation (e.g., 1.5 for 95%)
	ServiceLevelFactor float64 `yaml:"service_level_factor"`
	// DefaultForecastDays is the default number of days to forecast
	DefaultForecastDays int `yaml:"default_forecast_days"`
	// HttpPort is the port for the API server
	HttpPort string `yaml:"http_port"`
	// MTBFWarningThreshold is the MTBF hours below which equipment is flagged as warning
	MTBFWarningThreshold float64 `yaml:"mtbf_warning_threshold"`
	// MTBFCriticalThreshold is the MTBF hours below which equipment is flagged as critical
	MTBFCriticalThreshold float64 `yaml:"mtbf_critical_threshold"`
	// ReorderLeadTimeDays is the default lead time for spare parts procurement
	ReorderLeadTimeDays int `yaml:"reorder_lead_time_days"`
	// MaxRepairHours is the maximum repair hours before flagging as abnormal
	MaxRepairHours float64 `yaml:"max_repair_hours"`
}

// DefaultConfig returns a Config with default values
func DefaultConfig() *Config {
	return &Config{
		AlertThresholdDays:      30,
		ServiceLevelFactor:      1.5,
		DefaultForecastDays:     30,
		HttpPort:                "8080",
		MTBFWarningThreshold:    500,
		MTBFCriticalThreshold:   200,
		ReorderLeadTimeDays:     7,
		MaxRepairHours:          72,
	}
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}

// Validate checks if the configuration values are valid
func (c *Config) Validate() error {
	if c.AlertThresholdDays <= 0 {
		return fmt.Errorf("alert_threshold_days must be positive, got %d", c.AlertThresholdDays)
	}
	if c.ServiceLevelFactor <= 0 {
		return fmt.Errorf("service_level_factor must be positive, got %f", c.ServiceLevelFactor)
	}
	if c.DefaultForecastDays <= 0 {
		return fmt.Errorf("default_forecast_days must be positive, got %d", c.DefaultForecastDays)
	}
	if c.HttpPort == "" {
		return fmt.Errorf("http_port cannot be empty")
	}
	if c.MTBFWarningThreshold <= 0 {
		return fmt.Errorf("mtbf_warning_threshold must be positive, got %f", c.MTBFWarningThreshold)
	}
	if c.MTBFCriticalThreshold <= 0 {
		return fmt.Errorf("mtbf_critical_threshold must be positive, got %f", c.MTBFCriticalThreshold)
	}
	if c.MTBFCriticalThreshold >= c.MTBFWarningThreshold {
		return fmt.Errorf("mtbf_critical_threshold (%f) must be less than mtbf_warning_threshold (%f)",
			c.MTBFCriticalThreshold, c.MTBFWarningThreshold)
	}
	if c.ReorderLeadTimeDays <= 0 {
		return fmt.Errorf("reorder_lead_time_days must be positive, got %d", c.ReorderLeadTimeDays)
	}
	if c.MaxRepairHours <= 0 {
		return fmt.Errorf("max_repair_hours must be positive, got %f", c.MaxRepairHours)
	}
	return nil
}