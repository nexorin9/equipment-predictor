package failure

import (
	"equipment-predictor/internal/loader"
	"math"
)

// ComputeMTBF calculates Mean Time Between Failures for an equipment
func ComputeMTBF(records []loader.MaintenanceRecord, equipmentID string) (float64, error) {
	var totalHours float64
	var count int

	for _, record := range records {
		if record.EquipmentID == equipmentID {
			totalHours += record.RepairDurationHours
			count++
		}
	}

	if count == 0 {
		return 0, nil // No records found
	}

	return totalHours / float64(count), nil
}

// ComputeFailureRate calculates failure rate λ = 1/MTBF (per hour)
func ComputeFailureRate(mtbf float64) float64 {
	if mtbf == 0 {
		return 0
	}
	return 1.0 / mtbf
}

// ExponentialDistributionPDF calculates probability density at time t
func ExponentialDistributionPDF(lambda, t float64) float64 {
	if t < 0 || lambda <= 0 {
		return 0
	}
	return lambda * math.Exp(-lambda*t)
}

// ExponentialDistributionCDF calculates cumulative probability P(T <= t)
func ExponentialDistributionCDF(lambda, t float64) float64 {
	if t < 0 || lambda <= 0 {
		return 0
	}
	return 1.0 - math.Exp(-lambda*t)
}

// PredictFailureProbability calculates probability of failure within hours_ahead
func PredictFailureProbability(rate float64, hoursAhead float64) float64 {
	return ExponentialDistributionCDF(rate, hoursAhead)
}

// NextFailureEstimate returns MTBF and 95% confidence interval
func NextFailureEstimate(records []loader.MaintenanceRecord, equipmentID string) (float64, float64, float64) {
	mtbf, err := ComputeMTBF(records, equipmentID)
	if err != nil || mtbf == 0 {
		return 0, 0, 0
	}

	// Simplified confidence interval calculation
	// For exponential distribution with n samples, CI can be approximated
	count := 0
	for _, r := range records {
		if r.EquipmentID == equipmentID {
			count++
		}
	}

	if count < 2 {
		return mtbf, mtbf * 0.5, mtbf * 1.5
	}

	// 95% CI approximation using chi-square distribution
	lower := mtbf * float64(count) / 23.209 // chi-square for 95% CI with 2n df approximation
	upper := mtbf * float64(count) / 5.991

	return mtbf, lower, upper
}
