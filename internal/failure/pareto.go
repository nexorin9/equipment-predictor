package failure

import (
	"equipment-predictor/internal/loader"
	"sort"
)

// PartFrequency represents frequency analysis of a spare part
type PartFrequency struct {
	PartName       string  // Spare part ID or name
	Count          int     // Number of times used in repairs
	Percentage     float64 // Percentage of total occurrences
	CumulativePct  float64 // Cumulative percentage
}

// TopNFailureParts analyzes maintenance records and returns top N most frequently used spare parts
// This helps identify which parts are most commonly replaced, useful for Pareto analysis and procurement planning
func TopNFailureParts(records []loader.MaintenanceRecord, n int) []PartFrequency {
	// Count part occurrences
	partCounts := make(map[string]int)
	totalParts := 0

	for _, record := range records {
		// Parse spare_parts_used which can be "SP001/SP002" format
		parts := parseSpareParts(record.SparePartsUsed)
		for _, part := range parts {
			if part != "" {
				partCounts[part]++
				totalParts++
			}
		}
	}

	// Convert to PartFrequency slice
	var frequencies []PartFrequency
	for part, count := range partCounts {
		pct := 0.0
		if totalParts > 0 {
			pct = float64(count) / float64(totalParts) * 100.0
		}
		frequencies = append(frequencies, PartFrequency{
			PartName:   part,
			Count:      count,
			Percentage: pct,
		})
	}

	// Sort by count descending
	sort.Slice(frequencies, func(i, j int) bool {
		return frequencies[i].Count > frequencies[j].Count
	})

	// Limit to top N
	if len(frequencies) > n {
		frequencies = frequencies[:n]
	}

	// Calculate cumulative percentages
	var cumulative float64
	for i := range frequencies {
		cumulative += frequencies[i].Percentage
		frequencies[i].CumulativePct = cumulative
	}

	return frequencies
}

// parseSpareParts parses a string of spare parts (e.g., "SP001/SP002") into individual part IDs
func parseSpareParts(partsUsed []string) []string {
	if len(partsUsed) == 0 {
		return nil
	}
	// partsUsed is already a slice of strings from MaintenanceRecord
	// but the CSV format is "SP001/SP002" so we need to split the first element if it contains "/"
	var result []string
	for _, p := range partsUsed {
		if p == "" {
			continue
		}
		// Split by "/" if present
		split := splitBySlash(p)
		result = append(result, split...)
	}
	return result
}

// splitBySlash splits a string by "/" delimiter
func splitBySlash(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			if start < i {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	// Add remainder
	if start < len(s) {
		result = append(result, s[start:])
	}
	if len(result) == 0 {
		result = append(result, s)
	}
	return result
}