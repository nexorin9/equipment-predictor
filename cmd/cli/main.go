package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"equipment-predictor/internal/config"
	"equipment-predictor/internal/dept"
	"equipment-predictor/internal/failure"
	"equipment-predictor/internal/inventory"
	"equipment-predictor/internal/loader"
	"equipment-predictor/internal/output"
	"equipment-predictor/internal/workorder"
)

// validateFlags checks that required flags are provided and files exist
func validateFlags(equipment, maintenance, spares string) error {
	if equipment == "" || maintenance == "" || spares == "" {
		return fmt.Errorf("missing required flags: --equipment, --maintenance, and --spares are all required")
	}
	for _, path := range []string{equipment, maintenance, spares} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", path)
		}
	}
	return nil
}

// loadAllData loads equipment, maintenance records, and spare parts from CSV files
func loadAllData(equipmentPath, maintenancePath, sparesPath string) ([]loader.Equipment, []loader.MaintenanceRecord, []loader.SparePart, error) {
	equipment, err := loader.LoadEquipmentCSV(equipmentPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("loading equipment: %w", err)
	}

	records, err := loader.LoadMaintenanceCSV(maintenancePath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("loading maintenance records: %w", err)
	}

	spares, err := loader.LoadSparePartsCSV(sparesPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("loading spare parts: %w", err)
	}

	return equipment, records, spares, nil
}

// run is the main execution flow: load data -> predict failures -> compute inventory -> generate work orders -> output
func run(cfg *config.Config, equipmentPath, maintenancePath, sparesPath, outputDir string, daysAhead int, format string, department string) error {
	// Load all data
	equipment, records, spares, err := loadAllData(equipmentPath, maintenancePath, sparesPath)
	if err != nil {
		return err
	}

	if len(equipment) == 0 {
		return fmt.Errorf("no equipment records found")
	}
	if len(records) == 0 {
		return fmt.Errorf("no maintenance records found")
	}

	// Validate data quality and display warnings
	validator := loader.NewValidator()
	warnings := validator.ValidateAll(equipment, records, spares)
	if len(warnings) > 0 {
		warningOutput := loader.FormatWarningsForConsole(warnings)
		fmt.Print(warningOutput)
	}

	// Compute MTBF for each equipment
	mtbfMap := make(map[string]float64)
	for _, eq := range equipment {
		mtbf, _ := failure.ComputeMTBF(records, eq.ID)
		mtbfMap[eq.ID] = mtbf
	}

	// Generate preventive work orders
	orders := workorder.GeneratePreventiveWorkOrders(equipment, records, spares, daysAhead)

	// Generate reorder alerts
	var alerts []inventory.ReorderAlert
	for _, spare := range spares {
		rate := mtbfMap[spare.EquipmentID]
		if inventory.NeedsReorder(spare, rate) {
			minStock := inventory.MinStock(spare, rate)
			alert := inventory.ReorderAlert{
				PartID:       spare.ID,
				PartName:     spare.Name,
				EquipmentID:  spare.EquipmentID,
				CurrentStock: spare.CurrentStock,
				MinStock:     minStock,
				ReorderQty:   minStock - spare.CurrentStock,
			}
			alerts = append(alerts, alert)
		}
	}

	// Group data by department
	deptViews := dept.GroupByDepartment(equipment, records, spares, orders, alerts)

	// Apply department filter if specified
	if department != "" && department != "all" {
		filteredDV, exists := dept.FilterByDepartment(deptViews, department)
		if !exists {
			return fmt.Errorf("department '%s' not found", department)
		}
		// Filter orders and alerts to only include those from the specified department
		orders = filteredDV.PendingOrders
		alerts = filteredDV.ReorderAlerts
		fmt.Printf("Showing data for department: %s\n", department)
	} else if department == "all" || department == "" {
		// Show all departments summary
		allDepts := dept.GetAllDepts(deptViews)
		fmt.Printf("All departments: %v\n", allDepts)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Output based on format flag
	switch format {
	case "csv":
		if err := workorder.ExportWorkOrdersCSV(orders, filepath.Join(outputDir, "workorders.csv")); err != nil {
			return fmt.Errorf("exporting work orders CSV: %w", err)
		}
		if err := inventory.ExportReorderAlertsCSV(alerts, filepath.Join(outputDir, "alerts.csv")); err != nil {
			return fmt.Errorf("exporting reorder alerts CSV: %w", err)
		}
	case "markdown":
		if err := output.GenerateMarkdownReport(orders, spares, equipment, records, filepath.Join(outputDir, "report.md")); err != nil {
			return fmt.Errorf("generating markdown report: %w", err)
		}
	case "html":
		if err := output.GenerateHTMLReport(orders, spares, equipment, records, filepath.Join(outputDir, "report.html")); err != nil {
			return fmt.Errorf("generating HTML report: %w", err)
		}
	case "console":
		// Console output handled separately
	case "all":
		if err := workorder.ExportWorkOrdersCSV(orders, filepath.Join(outputDir, "workorders.csv")); err != nil {
			return fmt.Errorf("exporting work orders CSV: %w", err)
		}
		if err := inventory.ExportReorderAlertsCSV(alerts, filepath.Join(outputDir, "alerts.csv")); err != nil {
			return fmt.Errorf("exporting reorder alerts CSV: %w", err)
		}
		if err := output.GenerateMarkdownReport(orders, spares, equipment, records, filepath.Join(outputDir, "report.md")); err != nil {
			return fmt.Errorf("generating markdown report: %w", err)
		}
		if err := output.GenerateHTMLReport(orders, spares, equipment, records, filepath.Join(outputDir, "report.html")); err != nil {
			return fmt.Errorf("generating HTML report: %w", err)
		}
	default:
		return fmt.Errorf("unknown format: %s (valid values: csv, markdown, html, console, all)", format)
	}

	fmt.Printf("Generated %d work orders and %d reorder alerts\n", len(orders), len(alerts))
	fmt.Printf("Reports saved to %s\n", outputDir)
	return nil
}

// CLI main entry point for equipment-predictor
func main() {
	// Command line flags
	equipmentFile := flag.String("equipment", "", "Path to equipment CSV file (required)")
	maintenanceFile := flag.String("maintenance", "", "Path to maintenance records CSV file (required)")
	sparesFile := flag.String("spares", "", "Path to spare parts CSV file (required)")
	daysAhead := flag.Int("days-ahead", 30, "Number of days to forecast")
	outputDir := flag.String("output-dir", "output/", "Output directory for reports")
	format := flag.String("format", "console", "Output format: csv, markdown, html, console, all (default: console)")
	configFile := flag.String("config", "config.yaml", "Path to configuration file")
	department := flag.String("department", "", "Filter by department name (default: all departments)")

	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load config file: %v (using defaults)\n", err)
		cfg = config.DefaultConfig()
	}

	// Override defaults with CLI flags if provided
	if *daysAhead != 30 { // flag was explicitly set
		cfg.DefaultForecastDays = *daysAhead
	}

	// Validate required flags
	if err := validateFlags(*equipmentFile, *maintenanceFile, *sparesFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Run main流程
	if err := run(cfg, *equipmentFile, *maintenanceFile, *sparesFile, *outputDir, *daysAhead, *format, *department); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
