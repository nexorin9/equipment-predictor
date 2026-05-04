package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.AlertThresholdDays != 30 {
		t.Errorf("Expected AlertThresholdDays=30, got %d", cfg.AlertThresholdDays)
	}
	if cfg.ServiceLevelFactor != 1.5 {
		t.Errorf("Expected ServiceLevelFactor=1.5, got %f", cfg.ServiceLevelFactor)
	}
	if cfg.DefaultForecastDays != 30 {
		t.Errorf("Expected DefaultForecastDays=30, got %d", cfg.DefaultForecastDays)
	}
	if cfg.HttpPort != "8080" {
		t.Errorf("Expected HttpPort=8080, got %s", cfg.HttpPort)
	}
	if cfg.MTBFWarningThreshold != 500 {
		t.Errorf("Expected MTBFWarningThreshold=500, got %f", cfg.MTBFWarningThreshold)
	}
	if cfg.MTBFCriticalThreshold != 200 {
		t.Errorf("Expected MTBFCriticalThreshold=200, got %f", cfg.MTBFCriticalThreshold)
	}
	if cfg.ReorderLeadTimeDays != 7 {
		t.Errorf("Expected ReorderLeadTimeDays=7, got %d", cfg.ReorderLeadTimeDays)
	}
	if cfg.MaxRepairHours != 72 {
		t.Errorf("Expected MaxRepairHours=72, got %f", cfg.MaxRepairHours)
	}
}

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	content := `
alert_threshold_days: 60
service_level_factor: 2.0
default_forecast_days: 45
http_port: "9090"
mtbf_warning_threshold: 600
mtbf_critical_threshold: 300
reorder_lead_time_days: 14
max_repair_hours: 48
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.AlertThresholdDays != 60 {
		t.Errorf("Expected AlertThresholdDays=60, got %d", cfg.AlertThresholdDays)
	}
	if cfg.ServiceLevelFactor != 2.0 {
		t.Errorf("Expected ServiceLevelFactor=2.0, got %f", cfg.ServiceLevelFactor)
	}
	if cfg.HttpPort != "9090" {
		t.Errorf("Expected HttpPort=9090, got %s", cfg.HttpPort)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	invalidContent := `
alert_threshold_days: [invalid yaml
`
	if err := os.WriteFile(configPath, []byte(invalidContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  *DefaultConfig(),
			wantErr: false,
		},
		{
			name: "zero alert_threshold_days",
			config: Config{
				AlertThresholdDays:      0,
				ServiceLevelFactor:      1.5,
				DefaultForecastDays:     30,
				HttpPort:                "8080",
				MTBFWarningThreshold:    500,
				MTBFCriticalThreshold:   200,
				ReorderLeadTimeDays:     7,
				MaxRepairHours:          72,
			},
			wantErr: true,
		},
		{
			name: "critical >= warning threshold",
			config: Config{
				AlertThresholdDays:      30,
				ServiceLevelFactor:      1.5,
				DefaultForecastDays:     30,
				HttpPort:                "8080",
				MTBFWarningThreshold:    200,
				MTBFCriticalThreshold:   500, // > warning, invalid
				ReorderLeadTimeDays:     7,
				MaxRepairHours:          72,
			},
			wantErr: true,
		},
		{
			name: "empty http_port",
			config: Config{
				AlertThresholdDays:      30,
				ServiceLevelFactor:      1.5,
				DefaultForecastDays:     30,
				HttpPort:                "",
				MTBFWarningThreshold:    500,
				MTBFCriticalThreshold:   200,
				ReorderLeadTimeDays:     7,
				MaxRepairHours:          72,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}