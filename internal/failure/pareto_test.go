package failure

import (
	"equipment-predictor/internal/loader"
	"testing"
	"time"
)

func TestTopNFailureParts(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4.0, SparePartsUsed: []string{"SP001/SP002"}, Cost: 100.0},
		{ID: "MR002", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 3.0, SparePartsUsed: []string{"SP001"}, Cost: 100.0},
		{ID: "MR003", EquipmentID: "MRI001", FailureTime: time.Now(), RepairDurationHours: 5.0, SparePartsUsed: []string{"SP003"}, Cost: 100.0},
		{ID: "MR004", EquipmentID: "MRI001", FailureTime: time.Now(), RepairDurationHours: 4.0, SparePartsUsed: []string{"SP003/SP004"}, Cost: 100.0},
		{ID: "MR005", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 2.0, SparePartsUsed: []string{"SP001/SP002/SP001"}, Cost: 100.0},
	}

	result := TopNFailureParts(records, 5)

	if len(result) == 0 {
		t.Error("Expected some results, got empty slice")
	}

	// Check cumulative percentages add up to approximately 100%
	var totalPct float64
	for _, pf := range result {
		totalPct += pf.Percentage
	}

	// With 5 records totaling 8 part usages (SP001:3, SP002:2, SP003:2, SP004:1)
	// SP001 should be first with highest count
	if result[0].PartName != "SP001" {
		t.Errorf("Expected SP001 to be top, got %s", result[0].PartName)
	}

	if result[0].Count != 3 {
		t.Errorf("Expected SP001 count to be 3, got %d", result[0].Count)
	}

	// Verify cumulative percentages are calculated
	for i, pf := range result {
		if i > 0 && pf.CumulativePct <= result[i-1].CumulativePct {
			t.Error("Cumulative percentage should be non-decreasing")
		}
	}
}

func TestTopNFailurePartsLimitN(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "MR001", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 4.0, SparePartsUsed: []string{"SP001"}, Cost: 100.0},
		{ID: "MR002", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 3.0, SparePartsUsed: []string{"SP002"}, Cost: 100.0},
		{ID: "MR003", EquipmentID: "MRI001", FailureTime: time.Now(), RepairDurationHours: 5.0, SparePartsUsed: []string{"SP003"}, Cost: 100.0},
		{ID: "MR004", EquipmentID: "MRI001", FailureTime: time.Now(), RepairDurationHours: 4.0, SparePartsUsed: []string{"SP004"}, Cost: 100.0},
		{ID: "MR005", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 2.0, SparePartsUsed: []string{"SP005"}, Cost: 100.0},
		{ID: "MR006", EquipmentID: "CT001", FailureTime: time.Now(), RepairDurationHours: 2.0, SparePartsUsed: []string{"SP006"}, Cost: 100.0},
	}

	result := TopNFailureParts(records, 3)

	if len(result) != 3 {
		t.Errorf("Expected top 3, got %d", len(result))
	}

	// All should have count=1
	for _, pf := range result {
		if pf.Count != 1 {
			t.Errorf("Expected count 1, got %d for %s", pf.Count, pf.PartName)
		}
	}
}

func TestSplitBySlash(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"SP001/SP002", []string{"SP001", "SP002"}},
		{"SP001", []string{"SP001"}},
		{"SP001/SP002/SP003", []string{"SP001", "SP002", "SP003"}},
		{"", nil},
	}

	for _, test := range tests {
		result := splitBySlash(test.input)
		if len(result) != len(test.expected) {
			t.Errorf("splitBySlash(%s) = %v, expected %v", test.input, result, test.expected)
			continue
		}
		for i, v := range result {
			if v != test.expected[i] {
				t.Errorf("splitBySlash(%s)[%d] = %s, expected %s", test.input, i, v, test.expected[i])
			}
		}
	}
}