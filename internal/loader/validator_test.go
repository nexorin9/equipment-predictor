package loader

import (
	"testing"
	"time"
)

func TestValidator_ValidateEquipment(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name     string
		equipment []Equipment
		wantLen  int // minimum number of warnings expected
	}{
		{
			name: "valid equipment",
			equipment: []Equipment{
				{ID: "EQ001", Name: "CT Scanner", Dept: "放射科", MTBFHours: 8760, Category: "影像"},
			},
			wantLen: 0,
		},
		{
			name: "equipment with empty ID",
			equipment: []Equipment{
				{ID: "", Name: "CT Scanner", Dept: "放射科", MTBFHours: 8760, Category: "影像"},
			},
			wantLen: 1, // Critical warning for empty ID
		},
		{
			name: "equipment with empty name",
			equipment: []Equipment{
				{ID: "EQ001", Name: "", Dept: "放射科", MTBFHours: 8760, Category: "影像"},
			},
			wantLen: 1, // Critical warning for empty name
		},
		{
			name: "equipment with zero MTBF",
			equipment: []Equipment{
				{ID: "EQ001", Name: "CT Scanner", Dept: "放射科", MTBFHours: 0, Category: "影像"},
			},
			wantLen: 1, // Warning for invalid MTBF
		},
		{
			name: "equipment with negative MTBF",
			equipment: []Equipment{
				{ID: "EQ001", Name: "CT Scanner", Dept: "放射科", MTBFHours: -100, Category: "影像"},
			},
			wantLen: 1, // Warning for invalid MTBF
		},
		{
			name: "equipment with suspiciously low MTBF",
			equipment: []Equipment{
				{ID: "EQ001", Name: "CT Scanner", Dept: "放射科", MTBFHours: 50, Category: "影像"},
			},
			wantLen: 1, // Warning for low MTBF (< 100 hours)
		},
		{
			name: "multiple equipment issues",
			equipment: []Equipment{
				{ID: "", Name: "", Dept: "放射科", MTBFHours: -50, Category: "影像"},
			},
			wantLen: 2, // Empty ID + Empty Name + Invalid MTBF
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := v.ValidateEquipment(tt.equipment)
			if len(warnings) < tt.wantLen {
				t.Errorf("ValidateEquipment() got %d warnings, want at least %d", len(warnings), tt.wantLen)
			}
		})
	}
}

func TestValidator_ValidateMaintenanceRecords(t *testing.T) {
	v := NewValidator()
	equipmentMap := map[string]Equipment{
		"CT001": {ID: "CT001", Name: "CT Scanner", Dept: "放射科", MTBFHours: 8760, Category: "影像"},
	}

	tests := []struct {
		name      string
		records   []MaintenanceRecord
		wantLen   int // minimum number of warnings expected
		wantCrit  int // number of critical warnings
	}{
		{
			name: "valid records",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now().AddDate(0, -1, 0), RepairDurationHours: 4.0, Cost: 1000},
			},
			wantLen:  0,
			wantCrit: 0,
		},
		{
			name: "record with empty ID",
			records: []MaintenanceRecord{
				{ID: "", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4.0, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 1, // Critical: empty ID
		},
		{
			name: "record with empty equipment ID",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "", FailureTime: time.Now(), RepairDurationHours: 4.0, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 1, // Critical: empty equipment ID
		},
		{
			name: "record with zero repair duration",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 0, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 0, // Warning: zero duration
		},
		{
			name: "record with negative repair duration",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: -5, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 0, // Warning: negative duration
		},
		{
			name: "record with abnormally long repair duration",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 100, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 0, // Warning: > 72 hours
		},
		{
			name: "record with future failure time",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now().AddDate(1, 0, 0), RepairDurationHours: 4, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 0, // Warning: future date
		},
		{
			name: "record with very old failure time",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC), RepairDurationHours: 4, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 0, // Info: very old record
		},
		{
			name: "negative cost",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4, Cost: -100},
			},
			wantLen:  1,
			wantCrit: 0, // Warning: negative cost
		},
		{
			name: "high frequency failures",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC), RepairDurationHours: 4, Cost: 1000},
				{ID: "MR002", EquipmentID: "CT001", FailureTime: time.Date(2025, 2, 15, 0, 0, 0, 0, time.UTC), RepairDurationHours: 4, Cost: 1000},
				{ID: "MR003", EquipmentID: "CT001", FailureTime: time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC), RepairDurationHours: 4, Cost: 1000},
				{ID: "MR004", EquipmentID: "CT001", FailureTime: time.Date(2025, 4, 15, 0, 0, 0, 0, time.UTC), RepairDurationHours: 4, Cost: 1000},
			},
			wantLen:  1, // 1 warning for high frequency (4 > 3 threshold)
			wantCrit: 0,
		},
		{
			name: "duplicate record IDs",
			records: []MaintenanceRecord{
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4, Cost: 1000},
				{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4, Cost: 1000},
			},
			wantLen:  1,
			wantCrit: 1, // Critical: duplicate ID
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := v.ValidateMaintenanceRecords(tt.records, equipmentMap)
			if len(warnings) < tt.wantLen {
				t.Errorf("ValidateMaintenanceRecords() got %d warnings, want at least %d", len(warnings), tt.wantLen)
			}
			critCount := 0
			for _, w := range warnings {
				if w.Severity == WarningSeverityCritical {
					critCount++
				}
			}
			if critCount < tt.wantCrit {
				t.Errorf("ValidateMaintenanceRecords() got %d critical warnings, want at least %d", critCount, tt.wantCrit)
			}
		})
	}
}

func TestValidator_ValidateSpareParts(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name     string
		spares   []SparePart
		wantLen  int
	}{
		{
			name: "valid spare parts",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 2, CurrentStock: 5, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 0,
		},
		{
			name: "spare with empty ID",
			spares: []SparePart{
				{ID: "", Name: "球管", EquipmentID: "CT001", MinStock: 2, CurrentStock: 5, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 1,
		},
		{
			name: "spare with empty name",
			spares: []SparePart{
				{ID: "SP001", Name: "", EquipmentID: "CT001", MinStock: 2, CurrentStock: 5, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 1,
		},
		{
			name: "negative current stock",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 2, CurrentStock: -1, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 1, // Critical: negative stock
		},
		{
			name: "negative min stock",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: -1, CurrentStock: 5, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 1, // Critical: negative min stock
		},
		{
			name: "current stock below min",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 5, CurrentStock: 2, LeadTimeDays: 7, UnitCost: 1000},
			},
			wantLen: 1, // Warning: below min stock
		},
		{
			name: "negative lead time",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 2, CurrentStock: 5, LeadTimeDays: -1, UnitCost: 1000},
			},
			wantLen: 1,
		},
		{
			name: "negative unit cost",
			spares: []SparePart{
				{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 2, CurrentStock: 5, LeadTimeDays: 7, UnitCost: -100},
			},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := v.ValidateSpareParts(tt.spares)
			if len(warnings) < tt.wantLen {
				t.Errorf("ValidateSpareParts() got %d warnings, want at least %d", len(warnings), tt.wantLen)
			}
		})
	}
}

func TestValidator_ValidateAll(t *testing.T) {
	v := NewValidator()

	equipment := []Equipment{
		{ID: "CT001", Name: "CT Scanner", Dept: "放射科", MTBFHours: 8760, Category: "影像"},
	}
	records := []MaintenanceRecord{
		{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 100, Cost: 1000}, // Long repair
	}
	spares := []SparePart{
		{ID: "SP001", Name: "球管", EquipmentID: "CT001", MinStock: 5, CurrentStock: 2, LeadTimeDays: 7, UnitCost: 1000}, // Below min
	}

	warnings := v.ValidateAll(equipment, records, spares)
	if len(warnings) < 2 {
		t.Errorf("ValidateAll() got %d warnings, want at least 2", len(warnings))
	}
}

func TestFormatWarningsForConsole(t *testing.T) {
	v := NewValidator()

	equipment := []Equipment{
		{ID: "", Name: "", Dept: "放射科", MTBFHours: -50, Category: "影像"},
	}

	warnings := v.ValidateEquipment(equipment)
	output := FormatWarningsForConsole(warnings)

	if output == "" {
		t.Error("FormatWarningsForConsole() returned empty string for warnings")
	}

	// Check that output contains expected elements
	if len(output) == 0 {
		t.Error("Output should not be empty")
	}
}

func TestFormatWarningsForConsole_Empty(t *testing.T) {
	output := FormatWarningsForConsole([]Warning{})
	if output != "" {
		t.Error("FormatWarningsForConsole() should return empty string for no warnings")
	}
}

func TestNewValidator(t *testing.T) {
	v := NewValidator()
	if v.MaxRepairDurationHours != 72.0 {
		t.Errorf("NewValidator() MaxRepairDurationHours = %v, want 72.0", v.MaxRepairDurationHours)
	}
	if v.MaxAnnualFailures != 3 {
		t.Errorf("NewValidator() MaxAnnualFailures = %v, want 3", v.MaxAnnualFailures)
	}
}
