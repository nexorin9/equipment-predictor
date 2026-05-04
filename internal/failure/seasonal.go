package failure

import (
	"equipment-predictor/internal/loader"
	"fmt"
	"math"
	"time"
)

// SeasonalityData holds the result of seasonality detection
type SeasonalityData struct {
	HasSeasonality bool                          // True if seasonal pattern detected
	MonthlyFactors map[int]float64               // Monthly adjustment factors (month 1-12 -> factor)
	AverageRate    float64                       // Average monthly failure rate
	PeakMonth      int                           // Month with highest failure rate (1-12)
	LowMonth       int                           // Month with lowest failure rate (1-12)
	CurrentMonth   int                           // Current month (1-12)
	SeasonalWeight float64                       // Weight of seasonal variation (0-1)
}

// monthlyRecordCount counts maintenance records per month for a specific equipment
func monthlyRecordCount(records []loader.MaintenanceRecord, equipmentID string) map[int]int {
	counts := make(map[int]int)
	for _, record := range records {
		if equipmentID == "" || record.EquipmentID == equipmentID {
			month := int(record.FailureTime.Month())
			counts[month]++
		}
	}
	return counts
}

// DetectSeasonality detects seasonal patterns in maintenance records
// Returns seasonality data with monthly adjustment factors
func DetectSeasonality(records []loader.MaintenanceRecord, equipmentID string) SeasonalityData {
	monthlyCounts := monthlyRecordCount(records, equipmentID)

	if len(monthlyCounts) < 3 {
		return SeasonalityData{
			HasSeasonality: false,
			MonthlyFactors: defaultMonthlyFactors(),
			AverageRate:     0,
			PeakMonth:       0,
			LowMonth:        0,
			CurrentMonth:    time.Now().Month(),
			SeasonalWeight:  0,
		}
	}

	// Calculate total and average
	var total int
	var monthsWithData int
	for _, count := range monthlyCounts {
		total += count
		monthsWithData++
	}
	avgRate := float64(total) / 12.0

	if avgRate < 0.1 {
		return SeasonalityData{
			HasSeasonality: false,
			MonthlyFactors: defaultMonthlyFactors(),
			AverageRate:     avgRate,
			PeakMonth:       0,
			LowMonth:        0,
			CurrentMonth:   int(time.Now().Month()),
			SeasonalWeight: 0,
		}
	}

	// Calculate monthly factors
	monthlyFactors := make(map[int]float64)
	var peakMonth, lowMonth int
	var peakCount, lowCount int

	for month := 1; month <= 12; month++ {
		count := monthlyCounts[month]
		if count == 0 {
			// Use small baseline for months without data
			count = 1
		}
		factor := float64(count) / avgRate
		monthlyFactors[month] = factor

		if count > peakCount {
			peakCount = count
			peakMonth = month
		}
		if count < lowCount || lowCount == 0 {
			lowCount = count
			lowMonth = month
		}
	}

	// Calculate seasonal weight (coefficient of variation)
	var sumDiff float64
	for _, count := range monthlyCounts {
		diff := float64(count) - avgRate
		sumDiff += diff * diff
	}
	variance := sumDiff / 12.0
	stdDev := math.Sqrt(variance)
	seasonalWeight := stdDev / avgRate

	// Consider seasonality significant if coefficient of variation > 0.3
	hasSeasonality := seasonalWeight > 0.3

	return SeasonalityData{
		HasSeasonality: hasSeasonality,
		MonthlyFactors: monthlyFactors,
		AverageRate:    avgRate,
		PeakMonth:      peakMonth,
		LowMonth:       lowMonth,
		CurrentMonth:   int(time.Now().Month()),
		SeasonalWeight: seasonalWeight,
	}
}

// defaultMonthlyFactors returns neutral factors when insufficient data
func defaultMonthlyFactors() map[int]float64 {
	factors := make(map[int]float64)
	for m := 1; m <= 12; m++ {
		factors[m] = 1.0
	}
	return factors
}

// GetSeasonalFactor returns the adjustment factor for a given month
func (sd SeasonalityData) GetSeasonalFactor(month int) float64 {
	if !sd.HasSeasonality {
		return 1.0
	}
	factor, ok := sd.MonthlyFactors[month]
	if !ok {
		return 1.0
	}
	// Cap the factor to avoid extreme adjustments (between 0.5 and 2.0)
	if factor < 0.5 {
		return 0.5
	}
	if factor > 2.0 {
		return 2.0
	}
	return factor
}

// GetCurrentSeasonalFactor returns the seasonal factor for current month
func (sd SeasonalityData) GetCurrentSeasonalFactor() float64 {
	return sd.GetSeasonalFactor(sd.CurrentMonth)
}

// IsPeakSeason returns true if current month is a high-failure period
func (sd SeasonalityData) IsPeakSeason() bool {
	if !sd.HasSeasonality {
		return false
	}
	return sd.CurrentMonth == sd.PeakMonth
}

// IsLowSeason returns true if current month is a low-failure period
func (sd SeasonalityData) IsLowSeason() bool {
	if !sd.HasSeasonality {
		return false
	}
	return sd.CurrentMonth == sd.LowMonth
}

// PredictFailureProbabilityWithSeasonal applies seasonal adjustment to failure probability
// Uses base MTBF and adjusts for seasonal factors
func PredictFailureProbabilityWithSeasonal(
	records []loader.MaintenanceRecord,
	equipmentID string,
	mtbfHours float64,
	hoursAhead float64,
	confidencePct float64,
) (probability float64, adjustedMtbf float64, seasonalFactor float64) {
	// Get base probability from exponential distribution
	baseRate := 1.0 / mtbfHours
	if mtbfHours == 0 {
		return 0, 0, 1.0
	}

	baseProbability := 1.0 - math.Exp(-baseRate*hoursAhead)

	// Detect seasonality
	seasonalData := DetectSeasonality(records, equipmentID)

	if !seasonalData.HasSeasonality {
		return baseProbability, mtbfHours, 1.0
	}

	// Get current seasonal factor
	factor := seasonalData.GetCurrentSeasonalFactor()
	seasonalFactor = factor

	// Adjust MTBF based on seasonal factor
	// High factor (e.g., 1.5) means more failures -> lower effective MTBF
	if factor > 1.0 {
		adjustedMtbf = mtbfHours / factor
	} else {
		adjustedMtbf = mtbfHours * (2.0 - factor) // Low factor -> higher effective MTBF
	}

	// Recalculate probability with adjusted MTBF
	adjustedRate := 1.0 / adjustedMtbf
	probability = 1.0 - math.Exp(-adjustedRate*hoursAhead)

	return probability, adjustedMtbf, seasonalFactor
}

// GetSeasonalDescription returns a human-readable description of current season
func (sd SeasonalityData) GetSeasonalDescription() string {
	if !sd.HasSeasonality {
		return "未检测到季节性模式"
	}

	currentFactor := sd.GetCurrentSeasonalFactor()
	if currentFactor >= 1.5 {
		return "当前处于故障高峰期（季节因子: " + formatFactor(currentFactor) + "）"
	} else if currentFactor >= 1.2 {
		return "当前处于较高故障期（季节因子: " + formatFactor(currentFactor) + "）"
	} else if currentFactor <= 0.6 {
		return "当前处于故障低谷期（季节因子: " + formatFactor(currentFactor) + "）"
	} else if currentFactor <= 0.8 {
		return "当前处于较低故障期（季节因子: " + formatFactor(currentFactor) + "）"
	}
	return "当前故障率接近平均水平（季节因子: " + formatFactor(currentFactor) + "）"
}

// formatFactor formats a factor for display
func formatFactor(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

// DetectSeasonalitySimple is a simplified interface for basic seasonality detection
// Returns (hasSeasonality, seasonalFactor)
func DetectSeasonalitySimple(records []loader.MaintenanceRecord, equipmentID string) (bool, float64) {
	data := DetectSeasonality(records, equipmentID)
	return data.HasSeasonality, data.GetCurrentSeasonalFactor()
}