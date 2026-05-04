package queue

import (
	"equipment-predictor/internal/loader"
	"testing"
	"time"
)

func TestComputeMMCLambda(t *testing.T) {
	// Create test maintenance records
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
		{ID: "2", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 3},
		{ID: "3", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 5},
		{ID: "4", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 2},
	}

	// λ = 4 failures / (30 days * 24 hours) = 4/720 = 0.00556 per hour
	lambda := ComputeMMCLambda(records, 30)
	expected := 4.0 / (30.0 * 24.0)

	if lambda == 0 {
		t.Error("Expected non-zero lambda")
	}
	if abs(lambda-expected) > 0.0001 {
		t.Errorf("Expected lambda %f, got %f", expected, lambda)
	}
}

func TestComputeMMCLambdaEmptyRecords(t *testing.T) {
	var records []loader.MaintenanceRecord
	lambda := ComputeMMCLambda(records, 30)
	if lambda != 0 {
		t.Errorf("Expected 0 for empty records, got %f", lambda)
	}
}

func TestComputeMMCLambdaZeroDays(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
	}
	lambda := ComputeMMCLambda(records, 0)
	if lambda != 0 {
		t.Errorf("Expected 0 for zero days, got %f", lambda)
	}
}

func TestEstimateServiceRate(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
		{ID: "2", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 6},
		{ID: "3", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 10},
	}
	// avg repair time = 20/3 = 6.67 hours
	// μ = 1/6.67 = 0.15 per hour
	mu := EstimateServiceRate(records, 1)
	expected := 1.0 / (20.0 / 3.0)

	if mu == 0 {
		t.Error("Expected non-zero service rate")
	}
	if abs(mu-expected) > 0.01 {
		t.Errorf("Expected service rate %f, got %f", expected, mu)
	}
}

func TestEstimateServiceRateWithMultipleServers(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
		{ID: "2", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 6},
	}
	// avg repair time = 10/2 = 5 hours
	// μ = 1/5 = 0.2 per hour (per server)
	mu := EstimateServiceRate(records, 2)
	expected := 1.0 / 5.0

	if abs(mu-expected) > 0.01 {
		t.Errorf("Expected service rate %f, got %f", expected, mu)
	}
}

func TestComputeMMCMetricsNormal(t *testing.T) {
	// λ = 0.01 per hour (one failure every 100 hours)
	// μ = 0.1 per hour (average repair takes 10 hours)
	// c = 2 servers
	// ρ = 0.01 / (2 * 0.1) = 0.05 (5% utilization)
	model := QueueModel{
		ArrivalRate: 0.01,
		ServiceRate: 0.1,
		Servers:     2,
	}

	metrics := ComputeMMCMetrics(model)

	if metrics.Utilization != 0.05 {
		t.Errorf("Expected utilization 0.05, got %f", metrics.Utilization)
	}
	if metrics.IsOverloaded {
		t.Error("System should not be overloaded at 5% utilization")
	}
	if metrics.IsSeverelyOverloaded {
		t.Error("System should not be severely overloaded at 5% utilization")
	}
}

func TestComputeMMCMetricsOverloaded(t *testing.T) {
	// λ = 0.3 per hour
	// μ = 0.2 per hour
	// c = 1 server
	// ρ = 0.3 / (1 * 0.2) = 1.5 (>1, overloaded)
	model := QueueModel{
		ArrivalRate: 0.3,
		ServiceRate: 0.2,
		Servers:     1,
	}

	metrics := ComputeMMCMetrics(model)

	if !metrics.IsOverloaded {
		t.Error("System should be overloaded at 150% utilization")
	}
	if !metrics.IsSeverelyOverloaded {
		t.Error("System should be severely overloaded at 150% utilization")
	}
}

func TestComputeMMCMetricsNearOverloaded(t *testing.T) {
	// λ = 0.16 per hour
	// μ = 0.2 per hour
	// c = 1 server
	// ρ = 0.16 / (1 * 0.2) = 0.8 (80% utilization)
	model := QueueModel{
		ArrivalRate: 0.16,
		ServiceRate: 0.2,
		Servers:     1,
	}

	metrics := ComputeMMCMetrics(model)

	if !metrics.IsOverloaded {
		t.Error("System should be overloaded at 80% utilization")
	}
	if metrics.IsSeverelyOverloaded {
		t.Error("System should not be severely overloaded at 80% utilization")
	}
}

func TestIsOverloaded(t *testing.T) {
	modelNormal := QueueModel{
		ArrivalRate: 0.01,
		ServiceRate: 0.1,
		Servers:     2,
	}

	if IsOverloaded(modelNormal) {
		t.Error("Normal system should not be overloaded")
	}

	modelOverloaded := QueueModel{
		ArrivalRate: 0.3,
		ServiceRate: 0.2,
		Servers:     1,
	}

	if !IsOverloaded(modelOverloaded) {
		t.Error("Overloaded system should be detected")
	}
}

func TestAssessMaintenanceCapacity(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
		{ID: "2", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 6},
		{ID: "3", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 5},
		{ID: "4", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 5},
		{ID: "5", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
	}

	status, recommendation, metrics := AssessMaintenanceCapacity(records, 2, 30)

	if status == "" {
		t.Error("Status should not be empty")
	}
	if recommendation == "" {
		t.Error("Recommendation should not be empty")
	}
	if metrics.Utilization == 0 {
		t.Error("Metrics should have non-zero utilization")
	}
}

func TestAssessMaintenanceCapacityEmptyRecords(t *testing.T) {
	var records []loader.MaintenanceRecord
	status, recommendation, _ := AssessMaintenanceCapacity(records, 2, 30)

	if status != "数据不足" {
		t.Errorf("Expected '数据不足', got '%s'", status)
	}
	if recommendation == "" {
		t.Error("Recommendation should not be empty for insufficient data")
	}
}

func TestAssessMaintenanceCapacityZeroServers(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{ID: "1", EquipmentID: "eq001", FailureTime: time.Now(), RepairDurationHours: 4},
	}
	status, recommendation, _ := AssessMaintenanceCapacity(records, 0, 30)

	if status != "数据不足" {
		t.Errorf("Expected '数据不足', got '%s'", status)
	}
	_ = recommendation
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
