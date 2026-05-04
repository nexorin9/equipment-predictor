package loader

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadEquipmentCSV(t *testing.T) {
	// Create temp CSV file
	content := `id,name,dept,mtbf_hours,category
CT001,CT Scanner,放射科,8760,影像设备
MRI001,MRI 3.0T,放射科,7200,影像设备`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "equipment.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	equipment, err := LoadEquipmentCSV(tmpFile)
	if err != nil {
		t.Fatalf("LoadEquipmentCSV failed: %v", err)
	}

	if len(equipment) != 2 {
		t.Errorf("expected 2 equipment, got %d", len(equipment))
	}

	if equipment[0].ID != "CT001" {
		t.Errorf("expected ID CT001, got %s", equipment[0].ID)
	}
	if equipment[0].Name != "CT Scanner" {
		t.Errorf("expected Name CT Scanner, got %s", equipment[0].Name)
	}
	if equipment[0].MTBFHours != 8760.0 {
		t.Errorf("expected MTBF 8760, got %f", equipment[0].MTBFHours)
	}
}

func TestLoadEquipmentCSV_FileNotFound(t *testing.T) {
	_, err := LoadEquipmentCSV("/nonexistent/path/equipment.csv")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoadMaintenanceCSV(t *testing.T) {
	content := `id,equipment_id,failure_time,repair_duration_hours,spare_parts_used,cost
MR001,CT001,2025-01-15,4.5,SP001/SP002,2800.00
MR002,CT001,2025-03-22,6.0,SP001,3200.00`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "maintenance.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	records, err := LoadMaintenanceCSV(tmpFile)
	if err != nil {
		t.Fatalf("LoadMaintenanceCSV failed: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}

	if records[0].EquipmentID != "CT001" {
		t.Errorf("expected EquipmentID CT001, got %s", records[0].EquipmentID)
	}
	if records[0].RepairDurationHours != 4.5 {
		t.Errorf("expected RepairDuration 4.5, got %f", records[0].RepairDurationHours)
	}
	if records[0].Cost != 2800.00 {
		t.Errorf("expected Cost 2800.00, got %f", records[0].Cost)
	}

	expectedTime := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	if !records[0].FailureTime.Equal(expectedTime) {
		t.Errorf("expected FailureTime %v, got %v", expectedTime, records[0].FailureTime)
	}
}

func TestLoadSparePartsCSV(t *testing.T) {
	content := `id,name,equipment_id,min_stock,current_stock,lead_time_days,unit_cost
SP001,CT球管,CT001,2,1,30,4500.00
SP002,CT探测器,CT001,1,1,45,12000.00`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "spares.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	spares, err := LoadSparePartsCSV(tmpFile)
	if err != nil {
		t.Fatalf("LoadSparePartsCSV failed: %v", err)
	}

	if len(spares) != 2 {
		t.Errorf("expected 2 spares, got %d", len(spares))
	}

	if spares[0].ID != "SP001" {
		t.Errorf("expected ID SP001, got %s", spares[0].ID)
	}
	if spares[0].MinStock != 2.0 {
		t.Errorf("expected MinStock 2.0, got %f", spares[0].MinStock)
	}
	if spares[0].CurrentStock != 1.0 {
		t.Errorf("expected CurrentStock 1.0, got %f", spares[0].CurrentStock)
	}
	if spares[0].LeadTimeDays != 30 {
		t.Errorf("expected LeadTimeDays 30, got %d", spares[0].LeadTimeDays)
	}
	if spares[0].UnitCost != 4500.00 {
		t.Errorf("expected UnitCost 4500.00, got %f", spares[0].UnitCost)
	}
}

func TestLoadSparePartsCSV_ReorderNeeded(t *testing.T) {
	content := `id,name,equipment_id,min_stock,current_stock,lead_time_days,unit_cost
SP001,CT球管,CT001,2,1,30,4500.00`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "spares.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	spares, err := LoadSparePartsCSV(tmpFile)
	if err != nil {
		t.Fatalf("LoadSparePartsCSV failed: %v", err)
	}

	// CurrentStock (1) < MinStock (2) => needs reorder
	if spares[0].CurrentStock >= spares[0].MinStock {
		t.Errorf("expected reorder needed (current < min), got current=%f min=%f",
			spares[0].CurrentStock, spares[0].MinStock)
	}
}

func TestParseStringSlice(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"SP001/SP002", []string{"SP001/SP002"}},
		{"", []string{}},
		{"SP001", []string{"SP001"}},
	}

	for _, tt := range tests {
		result := parseStringSlice(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("parseStringSlice(%q): expected len %d, got %d",
				tt.input, len(tt.expected), len(result))
		}
	}
}
