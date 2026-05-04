package inventory

import (
	"equipment-predictor/internal/loader"
	"encoding/csv"
	"fmt"
	"os"
)

// ReorderAlert represents an alert for spare part reordering
type ReorderAlert struct {
	PartID       string
	PartName     string
	EquipmentID  string
	CurrentStock float64
	MinStock     float64
	ReorderQty   float64
}

// SafetyStock calculates safety stock based on failure rate and lead time
func SafetyStock(failureRate float64, leadTimeDays int, usageRate float64) float64 {
	// Safety stock = failure rate × lead time (in hours) × usage rate
	hoursPerDay := 24.0
	return failureRate * float64(leadTimeDays) * hoursPerDay * usageRate
}

// MinStock calculates minimum stock level with service level factor
func MinStock(spare loader.SparePart, failureRate float64) float64 {
	serviceLevelFactor := 1.65 // 95% service level
	usageRate := 1.0           // Default usage rate
	return SafetyStock(failureRate, spare.LeadTimeDays, usageRate) * serviceLevelFactor
}

// NeedsReorder determines if a spare part needs reordering
func NeedsReorder(spare loader.SparePart, failureRate float64) bool {
	minStock := MinStock(spare, failureRate)
	return spare.CurrentStock < minStock
}

// GenerateReorderAlert creates a reorder alert message for a spare part
func GenerateReorderAlert(spare loader.SparePart, currentStock float64, minStock float64) string {
	reorderQty := minStock - currentStock
	if reorderQty < 0 {
		reorderQty = 0
	}
	return fmt.Sprintf("ALERT: [%s] %s (设备: %s) 当前库存 %.2f 低于最低库存 %.2f，建议补货 %.2f 件（交付周期 %d 天）",
		spare.ID, spare.Name, spare.EquipmentID, currentStock, minStock, reorderQty, spare.LeadTimeDays)
}

// ExportReorderAlertsCSV exports alerts to CSV file
func ExportReorderAlertsCSV(alerts []ReorderAlert, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating alerts CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"PartID", "PartName", "EquipmentID", "CurrentStock", "MinStock", "ReorderQty"}); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	// Write records
	for _, a := range alerts {
		record := []string{
			a.PartID,
			a.PartName,
			a.EquipmentID,
			fmt.Sprintf("%.2f", a.CurrentStock),
			fmt.Sprintf("%.2f", a.MinStock),
			fmt.Sprintf("%.2f", a.ReorderQty),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("writing CSV record: %w", err)
		}
	}
	return nil
}
