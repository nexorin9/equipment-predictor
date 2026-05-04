package workorder

import (
	"equipment-predictor/internal/loader"
	"testing"
	"time"
)

func TestGeneratePreventiveWorkOrders(t *testing.T) {
	equipment := []loader.Equipment{
		{ID: "eq001", Name: "CT Scanner", Dept: "Radiology", MTBFHours: 720, Category: "Imaging"},
		{ID: "eq002", Name: "MRI Machine", Dept: "Radiology", MTBFHours: 1440, Category: "Imaging"},
		{ID: "eq003", Name: "Monitor", Dept: "ICU", MTBFHours: 0, Category: "Monitoring"},
	}

	records := []loader.MaintenanceRecord{
		{ID: "rec001", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4, Cost: 500},
		{ID: "rec002", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 6, Cost: 800},
		{ID: "rec003", EquipmentID: "eq002", FailureTime: time.Now(), RepairDurationHours: 8, Cost: 1200},
	}

	spares := []loader.SparePart{
		{ID: "sp001", Name: "Tube", EquipmentID: "eq001", MinStock: 2, CurrentStock: 5, LeadTimeDays: 7},
		{ID: "sp002", Name: "Coil", EquipmentID: "eq002", MinStock: 1, CurrentStock: 1, LeadTimeDays: 14},
	}

	orders := GeneratePreventiveWorkOrders(equipment, records, spares, 30)

	// eq003 should be skipped (MTBFHours=0)
	if len(orders) != 2 {
		t.Errorf("expected 2 work orders, got %d", len(orders))
	}

	// Check that orders are sorted by priority (highest first)
	for i := 1; i < len(orders); i++ {
		if orders[i-1].Priority < orders[i].Priority {
			t.Errorf("orders not sorted by priority: orders[%d].Priority=%d < orders[%d].Priority=%d",
				i-1, orders[i-1].Priority, i, orders[i].Priority)
		}
	}

	// Verify order fields are populated
	for _, wo := range orders {
		if wo.ID == "" {
			t.Error("WorkOrder.ID should not be empty")
		}
		if wo.EquipmentID == "" {
			t.Error("WorkOrder.EquipmentID should not be empty")
		}
		if wo.Type != PREVENTIVE {
			t.Errorf("expected type PREVENTIVE, got %s", wo.Type)
		}
		if wo.Priority < PRIORITY_LOW || wo.Priority > PRIORITY_HIGH {
			t.Errorf("priority out of range: %d", wo.Priority)
		}
	}
}

func TestComputePriority(t *testing.T) {
	eq := loader.Equipment{ID: "eq001", Name: "Test Equipment"}

	tests := []struct {
		name          string
		failureProb   float64
		hasSpare      bool
		expectedMin   Priority
		expectedMax   Priority
	}{
		{"low prob with spare", 0.2, true, PRIORITY_LOW, PRIORITY_LOW},
		{"medium prob with spare", 0.5, true, PRIORITY_MEDIUM, PRIORITY_MEDIUM},
		{"high prob with spare", 0.8, true, PRIORITY_HIGH, PRIORITY_HIGH},
		{"low prob no spare", 0.2, false, PRIORITY_LOW, PRIORITY_MEDIUM},
		{"medium prob no spare", 0.5, false, PRIORITY_MEDIUM, PRIORITY_HIGH},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			priority := ComputePriority(eq, tt.failureProb, tt.hasSpare)
			if priority < tt.expectedMin || priority > tt.expectedMax {
				t.Errorf("expected priority between %d and %d, got %d",
					tt.expectedMin, tt.expectedMax, priority)
			}
		})
	}
}

func TestWorkOrderToMarkdown(t *testing.T) {
	wo := WorkOrder{
		ID:             "WO-PM-eq001-2026",
		EquipmentID:    "eq001",
		EquipmentName:  "CT Scanner",
		Type:           PREVENTIVE,
		Priority:       PRIORITY_HIGH,
		EstimatedHours: 2.5,
		DueDate:        time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		Description:    "Test description",
	}

	markdown := wo.ToMarkdown()

	if markdown == "" {
		t.Error("ToMarkdown() returned empty string")
	}

	// Check key fields are present
	if !contains(markdown, "WO-PM-eq001-2026") {
		t.Error("Markdown missing WorkOrder ID")
	}
	if !contains(markdown, "CT Scanner") {
		t.Error("Markdown missing EquipmentName")
	}
	if !contains(markdown, "PREVENTIVE") {
		t.Error("Markdown missing Type")
	}
}

func TestWorkOrderToHTML(t *testing.T) {
	wo := WorkOrder{
		ID:             "WO-PM-eq001-2026",
		EquipmentID:    "eq001",
		EquipmentName:  "MRI Machine",
		Type:           PREVENTIVE,
		Priority:       PRIORITY_HIGH,
		EstimatedHours: 3.0,
		DueDate:        time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC),
		Description:    "Test MRI maintenance",
	}

	html := wo.ToHTML()

	if html == "" {
		t.Error("ToHTML() returned empty string")
	}

	// High priority should use red color
	if !contains(html, "red") {
		t.Error("High priority work order should have red color")
	}
	if !contains(html, "MRI Machine") {
		t.Error("HTML missing EquipmentName")
	}
}

func TestWorkOrderToHTMLMediumPriority(t *testing.T) {
	wo := WorkOrder{
		ID:             "WO-PM-eq002-2026",
		EquipmentID:    "eq002",
		EquipmentName:  "Monitor",
		Type:           PREVENTIVE,
		Priority:       PRIORITY_MEDIUM,
		EstimatedHours: 1.0,
		DueDate:        time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		Description:    "Test monitor maintenance",
	}

	html := wo.ToHTML()

	if !contains(html, "orange") {
		t.Error("Medium priority work order should have orange color")
	}
}

func TestWorkOrderToHTMLLowPriority(t *testing.T) {
	wo := WorkOrder{
		ID:             "WO-PM-eq003-2026",
		EquipmentID:    "eq003",
		EquipmentName:  "Pump",
		Type:           PREVENTIVE,
		Priority:       PRIORITY_LOW,
		EstimatedHours: 0.5,
		DueDate:        time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		Description:    "Test pump maintenance",
	}

	html := wo.ToHTML()

	if !contains(html, "green") {
		t.Error("Low priority work order should have green color")
	}
}

func TestMaintenanceTypeConstants(t *testing.T) {
	if PREVENTIVE != "PREVENTIVE" {
		t.Errorf("PREVENTIVE should be 'PREVENTIVE', got '%s'", PREVENTIVE)
	}
	if CORRECTIVE != "CORRECTIVE" {
		t.Errorf("CORRECTIVE should be 'CORRECTIVE', got '%s'", CORRECTIVE)
	}
	if INSPECTION != "INSPECTION" {
		t.Errorf("INSPECTION should be 'INSPECTION', got '%s'", INSPECTION)
	}
}

func TestPriorityConstants(t *testing.T) {
	if PRIORITY_LOW != 1 {
		t.Errorf("PRIORITY_LOW should be 1, got %d", PRIORITY_LOW)
	}
	if PRIORITY_MEDIUM != 3 {
		t.Errorf("PRIORITY_MEDIUM should be 3, got %d", PRIORITY_MEDIUM)
	}
	if PRIORITY_HIGH != 5 {
		t.Errorf("PRIORITY_HIGH should be 5, got %d", PRIORITY_HIGH)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
