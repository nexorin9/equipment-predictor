package failure

import (
	"equipment-predictor/internal/loader"
	"math"
	"testing"
)

// TestComputeMTBFConfidenceInterval tests MTBF confidence interval calculation
func TestComputeMTBFConfidenceInterval(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
	}

	ci := ComputeMTBFConfidenceInterval(records, "eq001", 95.0)

	// Point estimate should be 100
	if ci.PointEstimate != 100.0 {
		t.Errorf("expected MTBF 100, got %f", ci.PointEstimate)
	}

	// Lower bound should be less than point estimate
	if ci.LowerBound >= ci.PointEstimate {
		t.Errorf("expected lower bound < point estimate, got %f >= %f", ci.LowerBound, ci.PointEstimate)
	}

	// Upper bound should be greater than point estimate
	if ci.UpperBound <= ci.PointEstimate {
		t.Errorf("expected upper bound > point estimate, got %f <= %f", ci.UpperBound, ci.PointEstimate)
	}

	// Sample size should be 4
	if ci.SampleSize != 4 {
		t.Errorf("expected sample size 4, got %d", ci.SampleSize)
	}

	// Confidence should be 95
	if ci.ConfidencePct != 95.0 {
		t.Errorf("expected confidence 95, got %f", ci.ConfidencePct)
	}
}

// TestComputeMTBFConfidenceIntervalSmallSample tests CI with small sample (<3)
func TestComputeMTBFConfidenceIntervalSmallSample(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 100},
	}

	ci := ComputeMTBFConfidenceInterval(records, "eq001", 95.0)

	// Point estimate should be 100
	if ci.PointEstimate != 100.0 {
		t.Errorf("expected MTBF 100, got %f", ci.PointEstimate)
	}

	// With small sample, CI should be ±50%
	if ci.LowerBound != 50.0 || ci.UpperBound != 150.0 {
		t.Errorf("expected CI [50, 150], got [%f, %f]", ci.LowerBound, ci.UpperBound)
	}

	// Sample size should be 1
	if ci.SampleSize != 1 {
		t.Errorf("expected sample size 1, got %d", ci.SampleSize)
	}
}

// TestComputeMTBFConfidenceIntervalNoRecords tests with no records
func TestComputeMTBFConfidenceIntervalNoRecords(t *testing.T) {
	records := []loader.MaintenanceRecord{}

	ci := ComputeMTBFConfidenceInterval(records, "eq001", 95.0)

	if ci.PointEstimate != 0 {
		t.Errorf("expected MTBF 0, got %f", ci.PointEstimate)
	}
	if ci.LowerBound != 0 {
		t.Errorf("expected lower bound 0, got %f", ci.LowerBound)
	}
	if ci.UpperBound != 0 {
		t.Errorf("expected upper bound 0, got %f", ci.UpperBound)
	}
	if ci.SampleSize != 0 {
		t.Errorf("expected sample size 0, got %d", ci.SampleSize)
	}
}

// TestMTBFConfidenceIntervalFormatCI tests FormatCI method
func TestMTBFConfidenceIntervalFormatCI(t *testing.T) {
	ci := MTBFConfidenceInterval{
		PointEstimate: 720,
		LowerBound:    560,
		UpperBound:    920,
		ConfidencePct: 95,
		SampleSize:    5,
	}

	formatted := ci.FormatCI()
	expected := "720h [560, 920h] 95%CI"

	if formatted != expected {
		t.Errorf("expected '%s', got '%s'", expected, formatted)
	}
}

// TestMTBFConfidenceIntervalFormatCISmallSample tests FormatCI with small sample
func TestMTBFConfidenceIntervalFormatCISmallSample(t *testing.T) {
	ci := MTBFConfidenceInterval{
		PointEstimate: 720,
		LowerBound:    360,
		UpperBound:    1080,
		ConfidencePct: 95,
		SampleSize:    2,
	}

	formatted := ci.FormatCI()
	expected := "720h (小样本)"

	if formatted != expected {
		t.Errorf("expected '%s', got '%s'", expected, formatted)
	}
}

// TestMTBFConfidenceIntervalFormatCINoData tests FormatCI with no data
func TestMTBFConfidenceIntervalFormatCINoData(t *testing.T) {
	ci := MTBFConfidenceInterval{
		PointEstimate: 0,
		LowerBound:    0,
		UpperBound:    0,
		ConfidencePct: 95,
		SampleSize:    0,
	}

	formatted := ci.FormatCI()
	expected := "无数据"

	if formatted != expected {
		t.Errorf("expected '%s', got '%s'", expected, formatted)
	}
}

// TestComputePredictionWithCI tests failure probability with confidence bounds
func TestComputePredictionWithCI(t *testing.T) {
	records := []loader.MaintenanceRecord{
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
		{EquipmentID: "eq001", RepairDurationHours: 100},
	}

	hoursAhead := 50.0
	prob, lowerProb, upperProb := ComputePredictionWithCI(records, "eq001", hoursAhead, 95.0)

	// Point probability should be between bounds
	if lowerProb > prob {
		t.Errorf("expected lowerProb <= prob, got %f > %f", lowerProb, prob)
	}
	if upperProb < prob {
		t.Errorf("expected upperProb >= prob, got %f < %f", upperProb, prob)
	}

	// For MTBF=100, rate=0.01, P(T<=50) = 1-e^(-0.5) ≈ 0.393
	expectedProb := 1 - math.Exp(-0.01*hoursAhead)
	if math.Abs(prob-expectedProb) > 0.01 {
		t.Errorf("expected prob ~%f, got %f", expectedProb, prob)
	}
}

// TestChiSquareQuantile tests chi-square quantile calculation
func TestChiSquareQuantile(t *testing.T) {
	// For 95% CI with df=6 (n=3 failures), we expect chi-square values around the median
	// At p=0.025 with df=6, chi-square ≈ 1.237
	// At p=0.975 with df=6, chi-square ≈ 14.449
	chiLow := ChiSquareQuantile(0.025, 6)
	chiHigh := ChiSquareQuantile(0.975, 6)

	if chiLow <= 0 {
		t.Errorf("chiLow should be positive, got %f", chiLow)
	}
	if chiHigh <= chiLow {
		t.Errorf("chiHigh should be > chiLow, got %f <= %f", chiHigh, chiLow)
	}
}

// TestNormalQuantile tests normal quantile approximation
func TestNormalQuantile(t *testing.T) {
	// p=0.975 should give approximately 1.96
	q := normalQuantile(0.975)
	if math.Abs(q-1.96) > 0.1 {
		t.Errorf("expected ~1.96, got %f", q)
	}

	// p=0.025 should give approximately -1.96
	q = normalQuantile(0.025)
	if math.Abs(q+1.96) > 0.1 {
		t.Errorf("expected ~-1.96, got %f", q)
	}

	// p=0.5 should give 0
	q = normalQuantile(0.5)
	if q != 0 {
		t.Errorf("expected 0, got %f", q)
	}
}

// Helper function for float comparison
func floatEquals(a, b, epsilon float64) bool {
	return math.Abs(a-b) < epsilon
}
