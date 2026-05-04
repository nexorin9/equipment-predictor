package queue

import (
	"equipment-predictor/internal/loader"
	"fmt"
	"math"
)

// QueueModel represents parameters for M/M/c queueing model
type QueueModel struct {
	ArrivalRate  float64 // λ - failure arrival rate per hour
	ServiceRate  float64 // μ - service rate per server per hour
	Servers      int     // c - number of maintenance engineers
}

// QueueMetrics holds computed queueing theory metrics
type QueueMetrics struct {
	Utilization          float64 // ρ - system utilization (0-1)
	AvgQueueLength       float64 // Lq - average number waiting
	AvgSystemLength      float64 // L - average number in system
	AvgWaitTime          float64 // Wq - average waiting time in queue (hours)
	AvgSystemTime        float64 // W - average time in system (hours)
	AvgServersBusy       float64 // average number of busy servers
	IsOverloaded         bool    // true if utilization > 0.85
	IsSeverelyOverloaded bool    // true if utilization > 0.95
	RecommendedServers   int     // recommended additional engineers
}

// factorial computes n! for small n
func factorial(n int) float64 {
	if n <= 1 {
		return 1.0
	}
	result := 1.0
	for i := 2; i <= n; i++ {
		result *= float64(i)
	}
	return result
}

// ComputeMMCLambda calculates the failure arrival rate (λ) from maintenance records
// λ = number of failures / time period in hours
func ComputeMMCLambda(records []loader.MaintenanceRecord, days int) float64 {
	if len(records) == 0 || days <= 0 {
		return 0
	}
	hours := float64(days) * 24.0
	return float64(len(records)) / hours
}

// EstimateServiceRate estimates service rate (μ) from maintenance records
// μ = average repairs completed per hour per engineer
// Based on average repair duration
func EstimateServiceRate(records []loader.MaintenanceRecord, servers int) float64 {
	if len(records) == 0 || servers <= 0 {
		return 0
	}

	var totalRepairHours float64
	for _, r := range records {
		totalRepairHours += r.RepairDurationHours
	}

	avgRepairHours := totalRepairHours / float64(len(records))
	if avgRepairHours <= 0 {
		return 1.0 // default: 1 repair per hour
	}

	// μ = 1 / average repair time (per server)
	return 1.0 / avgRepairHours
}

// ComputeMMCMetrics calculates all M/M/c queueing metrics
// Returns QueueMetrics with utilization, queue length, wait times, etc.
func ComputeMMCMetrics(model QueueModel) QueueMetrics {
	if model.Servers <= 0 || model.ServiceRate <= 0 || model.ArrivalRate <= 0 {
		return QueueMetrics{}
	}

	// Traffic intensity per server
	rho := model.ArrivalRate / (float64(model.Servers) * model.ServiceRate)

	metrics := QueueMetrics{
		Utilization:          rho,
		IsOverloaded:         rho > 0.85,
		IsSeverelyOverloaded: rho > 0.95,
	}

	// If system is overloaded (rho >= 1), use simplified estimates
	if rho >= 1.0 {
		// System is overloaded - provide warning metrics
		metrics.AvgQueueLength = 0
		metrics.AvgSystemLength = float64(model.Servers) * rho
		metrics.AvgServersBusy = float64(model.Servers)
		metrics.RecommendedServers = 1
		if rho >= 1.5 {
			metrics.RecommendedServers = int(math.Ceil(rho))
		}
		return metrics
	}

	// Compute probability that an arriving customer waits (Erlang C formula)
	// P(wait) = ( (λ/μ)^c / c! ) / ( Σ(λ/μ)^n/n! + (λ/μ)^c/(c!(1-ρ)) )
	c := float64(model.Servers)
	lambda := model.ArrivalRate
	mu := model.ServiceRate
	rho_local := lambda / (c * mu) // server utilization

	// Calculate sum for Erlang C denominator
	var sum float64
	for n := 0; n < model.Servers; n++ {
		fact := factorial(n)
		sum += math.Pow(lambda/mu, float64(n)) / fact
	}

	// c! for use in probability calculation
	cFact := factorial(model.Servers)

	// Add the last term for P(wait)
	sum += (math.Pow(lambda/mu, c) / (cFact * (1 - rho_local)))

	// Probability of waiting (Erlang C)
	Pw := math.Pow(lambda/mu, c) / (cFact * (1 - rho_local)) / sum

	// Average queue length (Lq) using M/M/c formula
	denom := c * math.Pow(1-rho_local, 2)
	if denom > 0 {
		metrics.AvgQueueLength = (math.Pow(rho_local, c) / cFact) * (rho_local / math.Pow(1-rho_local, 2)) * Pw
	}

	// Average number in system
	metrics.AvgSystemLength = metrics.AvgQueueLength + lambda/mu

	// Average waiting time in queue
	if lambda > 0 {
		metrics.AvgWaitTime = metrics.AvgQueueLength / lambda
	}

	// Average time in system
	metrics.AvgSystemTime = metrics.AvgWaitTime + 1/mu

	// Average number of busy servers
	metrics.AvgServersBusy = lambda / mu

	// Recommend additional servers if utilization > 85%
	if metrics.IsOverloaded && model.Servers < 10 {
		// Calculate how many more servers needed to bring utilization below 70%
		targetUtilization := 0.70
		additionalServers := int(math.Ceil(lambda/(targetUtilization*mu) - float64(model.Servers)))
		if additionalServers < 1 {
			additionalServers = 1
		}
		metrics.RecommendedServers = additionalServers
	}

	return metrics
}

// IsOverloaded returns true if the维修通道 (maintenance channel) is overloaded
// System is considered overloaded if utilization > 85%
func IsOverloaded(model QueueModel) bool {
	metrics := ComputeMMCMetrics(model)
	return metrics.IsOverloaded
}

// AssessMaintenanceCapacity assesses if current maintenance capacity is adequate
// Returns a status string and recommendation
func AssessMaintenanceCapacity(records []loader.MaintenanceRecord, servers int, days int) (status string, recommendation string, metrics QueueMetrics) {
	if len(records) == 0 || servers <= 0 {
		return "数据不足", "请提供足够的维修记录和工程师数量", metrics
	}

	lambda := ComputeMMCLambda(records, days)
	mu := EstimateServiceRate(records, servers)

	if lambda == 0 || mu == 0 {
		return "数据不足", "无法计算到达率和服务率", metrics
	}

	model := QueueModel{
		ArrivalRate: lambda,
		ServiceRate: mu,
		Servers:     servers,
	}

	metrics = ComputeMMCMetrics(model)

	switch {
	case metrics.IsSeverelyOverloaded:
		status = "严重超载"
		recommendation = fmt.Sprintf("立即增加工程师，建议增加 %d 人", metrics.RecommendedServers)
	case metrics.IsOverloaded:
		status = "超载运行"
		recommendation = fmt.Sprintf("建议增加 %d 名工程师", metrics.RecommendedServers)
	default:
		status = "正常运行"
		recommendation = "当前工程师数量充足"
	}

	return status, recommendation, metrics
}
