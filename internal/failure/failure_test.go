package failure

import (
	"equipment-predictor/internal/loader"
	"testing"
	"time"
)

// TestComputeMTBF tests the MTBF calculation
func TestComputeMTBF(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 10},
		{EquipmentID: "eq001", RepairDurationHours: 20},
		{EquipmentID: "eq001", RepairDurationHours: 30},
	}

	mtbf, err := ComputeMTBF(records, "eq001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := 20.0 // (10+20+30)/3
	if mtbf != expected {
		t.Errorf("expected MTBF %f, got %f", expected, mtbf)
	}
}

// TestComputeMTBFNoRecords tests MTBF with no records
func TestComputeMTBFNoRecords(t *testing.T) {
	records := []loader.MaintenanceRecord{}
	mtbf, err := ComputeMTBF(records, "eq001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mtbf != 0 {
		t.Errorf("expected MTBF 0, got %f", mtbf)
	}
}

// TestComputeFailureRate tests failure rate calculation
func TestComputeFailureRate(t *testing.T) {
	mtbf := 100.0
	rate := ComputeFailureRate(mtbf)
	expected := 0.01 // λ = 1/100
	if rate != expected {
		t.Errorf("expected failure rate %f, got %f", expected, rate)
	}
}

// TestComputeFailureRateZeroMTBF tests failure rate with zero MTBF
func TestComputeFailureRateZeroMTBF(t *testing.T) {
	rate := ComputeFailureRate(0)
	if rate != 0 {
		t.Errorf("expected failure rate 0 for zero MTBF, got %f", rate)
	}
}

// TestExponentialDistributionCDF tests exponential CDF
func TestExponentialDistributionCDF(t *testing.T) {
	lambda := 0.01 // λ = 1/100
	// P(T <= 100) = 1 - e^(-0.01 * 100) = 1 - e^(-1) ≈ 0.632
	cdf := ExponentialDistributionCDF(lambda, 100)
	expected := 0.6321205588
	if abs(cdf-expected) > 0.0001 {
		t.Errorf("expected CDF ~%f, got %f", expected, cdf)
	}
}

// TestExponentialDistributionPDF tests exponential PDF
func TestExponentialDistributionPDF(t *testing.T) {
	lambda := 0.01
	// f(t) = λe^(-λt) = 0.01 * e^(-1) ≈ 0.003678
	pdf := ExponentialDistributionPDF(lambda, 100)
	expected := 0.0036787944
	if abs(pdf-expected) > 0.0001 {
		t.Errorf("expected PDF ~%f, got %f", expected, pdf)
	}
}

// TestPredictFailureProbability tests failure probability prediction
func TestPredictFailureProbability(t *testing.T) {
	rate := 0.01 // λ = 1/100
	// P(T <= 50) = 1 - e^(-0.01 * 50) = 1 - e^(-0.5) ≈ 0.3935
	prob := PredictFailureProbability(rate, 50)
	expected := 0.393468
	if abs(prob-expected) > 0.0001 {
		t.Errorf("expected probability ~%f, got %f", expected, prob)
	}
}

// TestNextFailureEstimate tests failure time estimate with confidence interval
func TestNextFailureEstimate(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
	}

	mtbf, lower, upper := NextFailureEstimate(records, "eq001")
	if mtbf != 100 {
		t.Errorf("expected MTBF 100, got %f", mtbf)
	}
	if lower >= mtbf {
		t.Errorf("expected lower bound < MTBF, got %f >= %f", lower, mtbf)
	}
	if upper <= mtbf {
		t.Errorf("expected upper bound > MTBF, got %f <= %f", upper, mtbf)
	}
}

// TestNextFailureEstimateSingleRecord tests with only one record
func TestNextFailureEstimateSingleRecord(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 100},
	}

	mtbf, lower, upper := NextFailureEstimate(records, "eq001")
	if mtbf != 100 {
		t.Errorf("expected MTBF 100, got %f", mtbf)
	}
	// With single record, CI is ±50%
	if lower != 50 || upper != 150 {
		t.Errorf("expected CI [50, 150], got [%f, %f]", lower, upper)
	}
}

// TestNextFailureEstimateNoRecords tests with no records
func TestNextFailureEstimateNoRecords(t *testing.T) {
	records := []loader.MaintenanceRecord{}
	mtbf, lower, upper := NextFailureEstimate(records, "eq001")
	if mtbf != 0 || lower != 0 || upper != 0 {
		t.Errorf("expected all zeros for no records, got (%f, %f, %f)", mtbf, lower, upper)
	}
}

// TestExponentialDistributionBoundaryConditions tests edge cases
func TestExponentialDistributionBoundaryConditions(t *testing.T) {
	lambda := 0.01

	// t < 0 should return 0
	if ExponentialDistributionPDF(lambda, -1) != 0 {
		t.Error("PDF should return 0 for negative t")
	}
	if ExponentialDistributionCDF(lambda, -1) != 0 {
		t.Error("CDF should return 0 for negative t")
	}

	// λ <= 0 should return 0
	if ExponentialDistributionPDF(0, 100) != 0 {
		t.Error("PDF should return 0 for zero lambda")
	}
	if ExponentialDistributionCDF(0, 100) != 0 {
		t.Error("CDF should return 0 for zero lambda")
	}

	// t = 0
	pdf := ExponentialDistributionPDF(lambda, 0)
	if pdf != lambda {
		t.Errorf("PDF at t=0 should equal lambda (%f), got %f", lambda, pdf)
	}
}

// TestPoissonProcessProperties tests Poisson/exponential relationship
func TestPoissonProcessProperties(t *testing.T) {
	// For a Poisson process, the inter-arrival times are exponentially distributed
	// If λ = 0.1 per hour, then in 10 hours, P(N>=1) = 1 - P(N=0) = 1 - e^(-1) ≈ 0.632
	lambda := 0.1
	hours := 10.0

	// P(at least one failure in 10 hours) = 1 - P(no failures)
	// P(no failures in 10 hours) = e^(-λt) = e^(-1)
	probNoFailure := ExponentialDistributionCDF(lambda, hours)
	probAtLeastOne := 1 - probNoFailure

	// This should equal the CDF at 10 hours for exponential
	if abs(probAtLeastOne - ExponentialDistributionCDF(lambda, hours)) > 0.0001 {
		t.Error("Poisson property test failed")
	}
}

// Helper function
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
