package failure

import (
	"equipment-predictor/internal/loader"
	"fmt"
	"math"
)

// MTBFConfidenceInterval holds MTBF point estimate and confidence bounds
type MTBFConfidenceInterval struct {
	PointEstimate float64 // MTBF point estimate in hours
	LowerBound    float64 // Lower confidence bound in hours
	UpperBound    float64 // Upper confidence bound in hours
	ConfidencePct float64 // Confidence level (e.g., 95 for 95%)
	SampleSize    int     // Number of failure records used
}

// ChiSquareQuantile returns the quantile of the chi-square distribution
// Uses approximation for common confidence levels
func ChiSquareQuantile(p float64, df int) float64 {
	// For common confidence levels, use pre-computed values
	// df = degrees of freedom = 2 * n (where n = number of failures)
	switch {
	case df <= 0:
		return 0
	case p <= 0:
		return 0
	case p >= 1:
		return math.MaxFloat64
	}

	// Wilson-Hilferty approximation for chi-square quantiles
	// This is accurate enough for most engineering applications
	z := normalQuantile(p)
	c := 2.0 / (9.0 * float64(df))
	chiSqApprox := float64(df) * math.Pow(1-c+z*math.Sqrt(c), 3)

	// Ensure positive value
	if chiSqApprox < 0 {
		chiSqApprox = float64(df) * 0.5
	}

	return chiSqApprox
}

// normalQuantile returns the quantile of standard normal distribution
// Uses approximation (Hastings method)
func normalQuantile(p float64) float64 {
	if p <= 0 {
		return -math.MaxFloat64
	}
	if p >= 1 {
		return math.MaxFloat64
	}
	if p == 0.5 {
		return 0
	}

	// Constants for Hastings approximation
	a := []float64{-3.969683028665376e+01, 2.209460984245205e+02,
		-2.759285104469687e+02, 1.383577518672690e+02,
		-3.066479806614716e+01, 2.506628277459239e+00}
	b := []float64{-5.447609879822406e+01, 1.615858368580409e+02,
		-1.556989798598866e+02, 6.680131188771972e+01,
		-1.328068155288572e+01}
	c := []float64{-7.784894002430293e-03, -3.223964580411365e-01,
		-2.400758277161838e+00, -2.549732539343734e+00,
		4.374664141464968e+00, 2.938163982698783e+00}
	d := []float64{7.784695709041462e-03, 3.224671290700398e-01,
		2.445134137142996e+00, 3.754408661907416e+00}

	low := 0.02425
	high := 1 - low

	var q, r float64
	if p < low {
		q = math.Sqrt(-2 * math.Log(p))
	} else if p > high {
		q = math.Sqrt(-2 * math.Log(1-p))
	} else {
		q = p - 0.5
	}

	r = q * q
	var xpolynomial float64
	if p < low {
		xpolynomial = (((((a[0]*q+a[1])*q)+a[2])*q+a[3])*q+a[4])*q + a[5]
		polynomialDenom := ((((b[0]*q+b[1])*q)+b[2])*q+b[3])*q + b[4]
		xpolynomial /= polynomialDenom
	} else if p > high {
		xpolynomial = (((((c[0]*q+c[1])*q)+c[2])*q+c[3])*q+c[4])*q + c[5]
		polynomialDenom := ((((d[0]*q+d[1])*q)+d[2])*q+d[3])*q + d[4]
		xpolynomial /= polynomialDenom
		xpolynomial = -xpolynomial - q
	} else {
		xpolynomial = (((((c[0]*q+c[1])*q)+c[2])*q+c[3])*q+c[4])*q + c[5]
		polynomialDenom := ((((d[0]*q+d[1])*q)+d[2])*q+d[3])*q + d[4]
		xpolynomial /= polynomialDenom
		xpolynomial = -q + xpolynomial
	}

	return xpolynomial
}

// ComputeMTBFConfidenceInterval calculates MTBF with confidence interval using chi-square distribution
// For exponential distribution with n failures and total operating time T:
// MTBF point estimate = T/n
// 100*(1-alpha)% CI: [2T/χ²(α/2, 2n), 2T/χ²(1-α/2, 2n)]
func ComputeMTBFConfidenceInterval(records []loader.MaintenanceRecord, equipmentID string, confidencePct float64) MTBFConfidenceInterval {
	var totalHours float64
	var count int

	for _, record := range records {
		if record.EquipmentID == equipmentID {
			totalHours += record.RepairDurationHours
			count++
		}
	}

	if count == 0 {
		return MTBFConfidenceInterval{
			PointEstimate: 0,
			LowerBound:    0,
			UpperBound:    0,
			ConfidencePct: confidencePct,
			SampleSize:    0,
		}
	}

	mtbf := totalHours / float64(count)

	// With less than 3 records, use simplified confidence interval
	if count < 3 {
		// Approximate 95% CI as ±50% for small samples
		ciFactor := 0.5
		if confidencePct != 95 {
			ciFactor = 1 - (confidencePct/100)/2
		}
		return MTBFConfidenceInterval{
			PointEstimate: mtbf,
			LowerBound:    mtbf * (1 - ciFactor),
			UpperBound:    mtbf * (1 + ciFactor),
			ConfidencePct: confidencePct,
			SampleSize:    count,
		}
	}

	// Degrees of freedom = 2 * number of failures
	df := 2 * count

	// Significance level
	alpha := 1 - confidencePct/100

	// Chi-square quantiles
	chiSquareLower := ChiSquareQuantile(alpha/2, df)
	chiSquareUpper := ChiSquareQuantile(1-alpha/2, df)

	// Ensure chi-square values are reasonable
	if chiSquareLower <= 0 {
		chiSquareLower = float64(df) * 0.5
	}
	if chiSquareUpper <= chiSquareLower {
		chiSquareUpper = chiSquareLower * 2
	}

	// Total time = sum of all failure times (MTBF * count = total time)
	totalTime := mtbf * float64(count)

	// Confidence interval for MTBF
	// Lower bound: 2T/χ²(1-α/2, 2n)
	// Upper bound: 2T/χ²(α/2, 2n)
	lower := (2 * totalTime) / chiSquareUpper
	upper := (2 * totalTime) / chiSquareLower

	// Ensure lower <= point <= upper
	if lower > mtbf {
		lower = mtbf * 0.7
	}
	if upper < mtbf {
		upper = mtbf * 1.3
	}

	return MTBFConfidenceInterval{
		PointEstimate: mtbf,
		LowerBound:    lower,
		UpperBound:    upper,
		ConfidencePct: confidencePct,
		SampleSize:    count,
	}
}

// FormatCI returns a formatted string for confidence interval display
// Example: "MTBF=720h [560, 920h] 95%CI"
func (ci MTBFConfidenceInterval) FormatCI() string {
	if ci.SampleSize == 0 {
		return "无数据"
	}
	if ci.SampleSize < 3 {
		return formatFloat(ci.PointEstimate) + "h (小样本)"
	}
	return formatFloat(ci.PointEstimate) + "h [" +
		formatFloat(ci.LowerBound) + ", " +
		formatFloat(ci.UpperBound) + "h] " +
		formatFloat(ci.ConfidencePct) + "%CI"
}

// formatFloat formats a float with appropriate precision
func formatFloat(f float64) string {
	if f >= 1000 {
		return fmt.Sprintf("%.0f", f)
	}
	if f >= 100 {
		return fmt.Sprintf("%.1f", f)
	}
	return fmt.Sprintf("%.0f", f)
}

// ComputePredictionWithCI calculates failure probability with confidence bounds
func ComputePredictionWithCI(records []loader.MaintenanceRecord, equipmentID string, hoursAhead float64, confidencePct float64) (probability float64, lowerProb float64, upperProb float64) {
	ci := ComputeMTBFConfidenceInterval(records, equipmentID, confidencePct)

	if ci.PointEstimate == 0 {
		return 0, 0, 0
	}

	// Failure rate λ = 1/MTBF
	rate := 1.0 / ci.PointEstimate
	rateLower := 1.0 / ci.UpperBound // Upper bound MTBF -> lower failure rate
	rateUpper := 1.0 / ci.LowerBound // Lower bound MTBF -> upper failure rate

	// P(T <= t) = 1 - e^(-λt)
	probability = 1 - math.Exp(-rate*hoursAhead)
	lowerProb = 1 - math.Exp(-rateUpper*hoursAhead) // Use upper rate for upper probability
	upperProb = 1 - math.Exp(-rateLower*hoursAhead) // Use lower rate for lower probability

	return probability, lowerProb, upperProb
}