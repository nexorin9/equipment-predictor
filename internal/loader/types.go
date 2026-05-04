package loader

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Equipment represents a medical equipment record
type Equipment struct {
	ID         string  // Equipment unique ID (e.g., CT001)
	Name       string  // Equipment name (e.g., CT Scanner)
	Dept       string  // Department (e.g., Radiology)
	MTBFHours  float64 // Mean Time Between Failures (hours)
	Category   string  // Equipment category
}

// MaintenanceRecord represents a maintenance work order
type MaintenanceRecord struct {
	ID                 string    // Record ID
	EquipmentID        string    // Reference to Equipment.ID
	FailureTime        time.Time // Time of failure
	RepairDurationHours float64  // Hours spent on repair
	SparePartsUsed     []string  // List of spare part IDs used
	Cost               float64   // Total repair cost
}

// SparePart represents a spare part inventory item
type SparePart struct {
	ID            string  // Spare part ID
	Name          string  // Part name
	EquipmentID   string  // Associated equipment ID
	MinStock      float64 // Minimum stock level
	CurrentStock  float64 // Current inventory
	LeadTimeDays  int     // Days to deliver
	UnitCost      float64 // Cost per unit
}

// LoadEquipmentCSV loads equipment data from CSV file
func LoadEquipmentCSV(path string) ([]Equipment, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open equipment file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read equipment CSV: %w", err)
	}

	var equipment []Equipment
	for i, record := range records[1:] { // Skip header
		if len(record) < 5 {
			return nil, fmt.Errorf("equipment CSV row %d: expected 5 fields, got %d", i+2, len(record))
		}
		mtbf, _ := strconv.ParseFloat(record[3], 64)
		equipment = append(equipment, Equipment{
			ID:        record[0],
			Name:      record[1],
			Dept:     record[2],
			MTBFHours: mtbf,
			Category:  record[4],
		})
	}
	return equipment, nil
}

// LoadMaintenanceCSV loads maintenance records from CSV file
func LoadMaintenanceCSV(path string) ([]MaintenanceRecord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open maintenance file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read maintenance CSV: %w", err)
	}

	var maintenanceRecords []MaintenanceRecord
	for i, record := range records[1:] { // Skip header
		if len(record) < 6 {
			return nil, fmt.Errorf("maintenance CSV row %d: expected 6 fields, got %d", i+2, len(record))
		}
		failureTime, _ := time.Parse("2006-01-02", record[2])
		repairHours, _ := strconv.ParseFloat(record[3], 64)
		cost, _ := strconv.ParseFloat(record[5], 64)
		maintenanceRecords = append(maintenanceRecords, MaintenanceRecord{
			ID:                  record[0],
			EquipmentID:         record[1],
			FailureTime:         failureTime,
			RepairDurationHours: repairHours,
			SparePartsUsed:      parseStringSlice(record[4]),
			Cost:                cost,
		})
	}
	return maintenanceRecords, nil
}

// LoadSparePartsCSV loads spare parts inventory from CSV file
func LoadSparePartsCSV(path string) ([]SparePart, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open spare parts file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read spare parts CSV: %w", err)
	}

	var spares []SparePart
	for i, record := range records[1:] { // Skip header
		if len(record) < 7 {
			return nil, fmt.Errorf("spare parts CSV row %d: expected 7 fields, got %d", i+2, len(record))
		}
		minStock, _ := strconv.ParseFloat(record[3], 64)
		currentStock, _ := strconv.ParseFloat(record[4], 64)
		leadTime, _ := strconv.Atoi(record[5])
		unitCost, _ := strconv.ParseFloat(record[6], 64)
		spares = append(spares, SparePart{
			ID:           record[0],
			Name:         record[1],
			EquipmentID:  record[2],
			MinStock:     minStock,
			CurrentStock: currentStock,
			LeadTimeDays: leadTime,
			UnitCost:     unitCost,
		})
	}
	return spares, nil
}

func parseStringSlice(s string) []string {
	if s == "" {
		return []string{}
	}
	return []string{s}
}
