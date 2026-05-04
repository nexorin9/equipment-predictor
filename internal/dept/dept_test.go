package dept

import (
	"equipment-predictor/internal/inventory"
	"equipment-predictor/internal/loader"
	"equipment-predictor/internal/workorder"
	"testing"
	"time"
)

func TestGroupByDepartment(t *testing.T) {
	equipment := []loader.Equipment{
		{ID: "eq001", Name: "CT Scanner", Dept: "Radiology", MTBFHours: 2000, Category: "Imaging"},
		{ID: "eq002", Name: "MRI Machine", Dept: "Radiology", MTBFHours: 2500, Category: "Imaging"},
		{ID: "eq003", Name: "Patient Monitor", Dept: "ICU", MTBFHours: 800, Category: "Monitoring"},
		{ID: "eq004", Name: "Ventilator", Dept: "ICU", MTBFHours: 1200, Category: "Life Support"},
		{ID: "eq005", Name: "Anesthesia Machine", Dept: "OR", MTBFHours: 1500, Category: "Anesthesia"},
	}

	records := []loader.MaintenanceRecord{
		{ID: "rec001", EquipmentID: "eq001", FailureTime: time.Now().AddDate(0, -3, 0), RepairDurationHours: 4, Cost: 500},
		{ID: "rec002", EquipmentID: "eq001", FailureTime: time.Now().AddDate(0, -6, 0), RepairDurationHours: 6, Cost: 800},
		{ID: "rec003", EquipmentID: "eq002", FailureTime: time.Now().AddDate(0, -2, 0), RepairDurationHours: 3, Cost: 300},
		{ID: "rec004", EquipmentID: "eq003", FailureTime: time.Now().AddDate(0, -1, 0), RepairDurationHours: 2, Cost: 200},
		{ID: "rec005", EquipmentID: "eq004", FailureTime: time.Now().AddDate(0, -4, 0), RepairDurationHours: 5, Cost: 600},
	}

	spares := []loader.SparePart{
		{ID: "sp001", Name: "CT Tube", EquipmentID: "eq001", MinStock: 2, CurrentStock: 1, LeadTimeDays: 7, UnitCost: 50000},
		{ID: "sp002", Name: "MRI Coil", EquipmentID: "eq002", MinStock: 1, CurrentStock: 1, LeadTimeDays: 14, UnitCost: 30000},
		{ID: "sp003", Name: "Monitor Probe", EquipmentID: "eq003", MinStock: 5, CurrentStock: 3, LeadTimeDays: 3, UnitCost: 500},
		{ID: "sp004", Name: "Ventilator Circuit", EquipmentID: "eq004", MinStock: 3, CurrentStock: 2, LeadTimeDays: 5, UnitCost: 800},
	}

	orders := []workorder.WorkOrder{
		{ID: "WO-001", EquipmentID: "eq001", EquipmentName: "CT Scanner", Priority: 5, EstimatedHours: 2, DueDate: time.Now()},
		{ID: "WO-002", EquipmentID: "eq003", EquipmentName: "Patient Monitor", Priority: 3, EstimatedHours: 1.5, DueDate: time.Now()},
		{ID: "WO-003", EquipmentID: "eq005", EquipmentName: "Anesthesia Machine", Priority: 1, EstimatedHours: 3, DueDate: time.Now()},
	}

	alerts := []inventory.ReorderAlert{
		{PartID: "sp001", PartName: "CT Tube", EquipmentID: "eq001", CurrentStock: 1, MinStock: 2, ReorderQty: 1},
		{PartID: "sp003", PartName: "Monitor Probe", EquipmentID: "eq003", CurrentStock: 3, MinStock: 5, ReorderQty: 2},
	}

	deptViews := GroupByDepartment(equipment, records, spares, orders, alerts)

	// Check Radiology department
	if dv, exists := deptViews["Radiology"]; exists {
		if dv.EquipmentCount != 2 {
			t.Errorf("Radiology EquipmentCount = %d, want 2", dv.EquipmentCount)
		}
		if len(dv.PendingOrders) != 1 {
			t.Errorf("Radiology PendingOrders count = %d, want 1", len(dv.PendingOrders))
		}
		if len(dv.ReorderAlerts) != 1 {
			t.Errorf("Radiology ReorderAlerts count = %d, want 1", len(dv.ReorderAlerts))
		}
	} else {
		t.Error("Radiology department not found in deptViews")
	}

	// Check ICU department
	if dv, exists := deptViews["ICU"]; exists {
		if dv.EquipmentCount != 2 {
			t.Errorf("ICU EquipmentCount = %d, want 2", dv.EquipmentCount)
		}
		if len(dv.PendingOrders) != 1 {
			t.Errorf("ICU PendingOrders count = %d, want 1", len(dv.PendingOrders))
		}
		if len(dv.ReorderAlerts) != 1 {
			t.Errorf("ICU ReorderAlerts count = %d, want 1", len(dv.ReorderAlerts))
		}
	} else {
		t.Error("ICU department not found in deptViews")
	}

	// Check OR department
	if dv, exists := deptViews["OR"]; exists {
		if dv.EquipmentCount != 1 {
			t.Errorf("OR EquipmentCount = %d, want 1", dv.EquipmentCount)
		}
		if len(dv.PendingOrders) != 1 {
			t.Errorf("OR PendingOrders count = %d, want 1", len(dv.PendingOrders))
		}
		if len(dv.ReorderAlerts) != 0 {
			t.Errorf("OR ReorderAlerts count = %d, want 0", len(dv.ReorderAlerts))
		}
	} else {
		t.Error("OR department not found in deptViews")
	}
}

func TestFilterByDepartment(t *testing.T) {
	deptViews := map[string]DeptView{
		"Radiology": {
			Dept:           "Radiology",
			EquipmentCount: 2,
			PendingOrders:  []workorder.WorkOrder{},
			ReorderAlerts:  []inventory.ReorderAlert{},
			AvgMTBF:        2250,
			TotalCost:      500,
		},
		"ICU": {
			Dept:           "ICU",
			EquipmentCount: 2,
			PendingOrders:  []workorder.WorkOrder{},
			ReorderAlerts:  []inventory.ReorderAlert{},
			AvgMTBF:        1000,
			TotalCost:      300,
		},
	}

	// Test filtering by specific department
	dv, exists := FilterByDepartment(deptViews, "Radiology")
	if !exists {
		t.Error("FilterByDepartment returned false for existing department 'Radiology'")
	}
	if dv.Dept != "Radiology" {
		t.Errorf("dv.Dept = %s, want Radiology", dv.Dept)
	}

	// Test filtering by non-existent department
	_, exists = FilterByDepartment(deptViews, "NonExistent")
	if exists {
		t.Error("FilterByDepartment returned true for non-existent department")
	}

	// Test filtering with empty string (returns all)
	agg, exists := FilterByDepartment(deptViews, "")
	if !exists {
		t.Error("FilterByDepartment returned false for empty deptName")
	}
	if agg.Dept != "全院" {
		t.Errorf("agg.Dept = %s, want 全院", agg.Dept)
	}
	if agg.EquipmentCount != 4 {
		t.Errorf("agg.EquipmentCount = %d, want 4", agg.EquipmentCount)
	}
}

func TestAggregateAllDepts(t *testing.T) {
	deptViews := map[string]DeptView{
		"Radiology": {
			Dept:           "Radiology",
			EquipmentCount: 2,
			PendingOrders: []workorder.WorkOrder{
				{ID: "WO-001", EquipmentName: "CT Scanner", Priority: 5, EstimatedHours: 2},
			},
			ReorderAlerts: []inventory.ReorderAlert{
				{PartID: "sp001", PartName: "CT Tube"},
			},
			AvgMTBF:   2250,
			TotalCost: 500,
		},
		"ICU": {
			Dept:           "ICU",
			EquipmentCount: 2,
			PendingOrders: []workorder.WorkOrder{
				{ID: "WO-002", EquipmentName: "Patient Monitor", Priority: 3, EstimatedHours: 1.5},
			},
			ReorderAlerts:  []inventory.ReorderAlert{},
			AvgMTBF:        1000,
			TotalCost:      300,
		},
	}

	agg := AggregateAllDepts(deptViews)

	if agg.EquipmentCount != 4 {
		t.Errorf("EquipmentCount = %d, want 4", agg.EquipmentCount)
	}
	if len(agg.PendingOrders) != 2 {
		t.Errorf("PendingOrders count = %d, want 2", len(agg.PendingOrders))
	}
	if len(agg.ReorderAlerts) != 1 {
		t.Errorf("ReorderAlerts count = %d, want 1", len(agg.ReorderAlerts))
	}
	if agg.AvgMTBF != 1625 {
		t.Errorf("AvgMTBF = %.1f, want 1625", agg.AvgMTBF)
	}
	if agg.TotalCost != 800 {
		t.Errorf("TotalCost = %.2f, want 800", agg.TotalCost)
	}
}

func TestGetAllDepts(t *testing.T) {
	deptViews := map[string]DeptView{
		"Radiology": {Dept: "Radiology"},
		"ICU":       {Dept: "ICU"},
		"OR":        {Dept: "OR"},
	}

	depts := GetAllDepts(deptViews)

	if len(depts) != 3 {
		t.Errorf("len(depts) = %d, want 3", len(depts))
	}
	// Should be sorted
	expected := []string{"ICU", "OR", "Radiology"}
	for i, dept := range depts {
		if dept != expected[i] {
			t.Errorf("depts[%d] = %s, want %s", i, dept, expected[i])
		}
	}
}

func TestToMarkdown(t *testing.T) {
	deptViews := map[string]DeptView{
		"Radiology": {
			Dept:           "Radiology",
			EquipmentCount: 2,
			PendingOrders:  []workorder.WorkOrder{},
			ReorderAlerts:  []inventory.ReorderAlert{},
			AvgMTBF:        2250,
			TotalCost:      500,
		},
	}

	markdown := ToMarkdown(deptViews)

	if len(markdown) == 0 {
		t.Error("ToMarkdown returned empty string")
	}

	// Check for expected content
	if !contains(markdown, "# 科室视图报告") {
		t.Error("Markdown should contain '# 科室视图报告'")
	}
	if !contains(markdown, "Radiology") {
		t.Error("Markdown should contain 'Radiology'")
	}
	if !contains(markdown, "| 科室 |") {
		t.Error("Markdown should contain department table header")
	}
}

func TestToHTML(t *testing.T) {
	deptViews := map[string]DeptView{
		"Radiology": {
			Dept:           "Radiology",
			EquipmentCount: 2,
			PendingOrders:  []workorder.WorkOrder{},
			ReorderAlerts:  []inventory.ReorderAlert{},
			AvgMTBF:        2250,
			TotalCost:      500,
		},
	}

	html := ToHTML(deptViews)

	if len(html) == 0 {
		t.Error("ToHTML returned empty string")
	}

	// Check for expected content
	if !contains(html, "<!DOCTYPE html>") {
		t.Error("HTML should contain DOCTYPE declaration")
	}
	if !contains(html, "Radiology") {
		t.Error("HTML should contain 'Radiology'")
	}
	if !contains(html, "<table>") {
		t.Error("HTML should contain table elements")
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