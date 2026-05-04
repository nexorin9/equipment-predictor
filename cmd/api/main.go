package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"equipment-predictor/internal/config"
	"equipment-predictor/internal/failure"
	"equipment-predictor/internal/inventory"
	"equipment-predictor/internal/loader"
	"equipment-predictor/internal/workorder"
)

// Global data store for API
var (
	equipmentData []loader.Equipment
	recordsData   []loader.MaintenanceRecord
	sparesData    []loader.SparePart
	workOrders    []workorder.WorkOrder
	alerts        []inventory.ReorderAlert
	appConfig     *config.Config
)

// API response structures

// WorkOrderResponse represents a work order in JSON API response
type WorkOrderResponse struct {
	ID               string  `json:"id"`
	EquipmentID      string  `json:"equipment_id"`
	EquipmentName    string  `json:"equipment_name"`
	Type             string  `json:"type"`
	Priority         int     `json:"priority"`
	EstimatedHours   float64 `json:"estimated_hours"`
	SparePartsNeeded []string `json:"spare_parts_needed,omitempty"`
	DueDate          string  `json:"due_date"`
	Description      string  `json:"description"`
}

// ReorderAlertResponse represents a reorder alert in JSON API response
type ReorderAlertResponse struct {
	PartID       string  `json:"part_id"`
	PartName     string  `json:"part_name"`
	EquipmentID  string  `json:"equipment_id"`
	CurrentStock float64 `json:"current_stock"`
	MinStock     float64 `json:"min_stock"`
	ReorderQty   float64 `json:"reorder_qty"`
}

// EquipmentHealthResponse represents equipment health status in JSON API response
type EquipmentHealthResponse struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Dept           string  `json:"dept"`
	Category       string  `json:"category"`
	MTBF           float64 `json:"mtbf_hours"`
	FailureRate    float64 `json:"failure_rate_per_hour"`
	NextFailureEst string  `json:"next_failure_estimate"`
	Status         string  `json:"status"` // healthy, warning, critical
}

// EquipmentDetailResponse represents detailed equipment info
type EquipmentDetailResponse struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	Dept                string  `json:"dept"`
	Category            string  `json:"category"`
	MTBFHours           float64 `json:"mtbf_hours"`
	MTBFEstimate        float64 `json:"mtbf_estimate"`
	MTBFLower          float64 `json:"mtbf_lower"`
	MTBFUpper          float64 `json:"mtbf_upper"`
	FailureRate          float64 `json:"failure_rate_per_hour"`
	FailureProbability  float64 `json:"failure_probability_30d"`
	NextFailureTime     string  `json:"next_failure_time"`
	MaintenanceCount     int     `json:"maintenance_count"`
	Status              string  `json:"status"`
}

// APIResponse is a generic API response wrapper
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// writeJSON writes JSON response with proper headers
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// computeStatus determines equipment status based on MTBF and config thresholds
func computeStatus(mtbf float64) string {
	if appConfig == nil {
		// Fallback to defaults if config not loaded
		switch {
		case mtbf > 1000:
			return "healthy"
		case mtbf > 500:
			return "warning"
		default:
			return "critical"
		}
	}
	switch {
	case mtbf > appConfig.MTBFWarningThreshold:
		return "healthy"
	case mtbf > appConfig.MTBFCriticalThreshold:
		return "warning"
	default:
		return "critical"
	}
}

// loadData loads all data from CSV files
func loadData(equipmentPath, maintenancePath, sparesPath string) error {
	var err error
	equipmentData, err = loader.LoadEquipmentCSV(equipmentPath)
	if err != nil {
		return fmt.Errorf("loading equipment: %w", err)
	}

	recordsData, err = loader.LoadMaintenanceCSV(maintenancePath)
	if err != nil {
		return fmt.Errorf("loading maintenance records: %w", err)
	}

	sparesData, err = loader.LoadSparePartsCSV(sparesPath)
	if err != nil {
		return fmt.Errorf("loading spare parts: %w", err)
	}

	// Pre-compute work orders and alerts
	workOrders = workorder.GeneratePreventiveWorkOrders(equipmentData, recordsData, sparesData, 30)

	for _, spare := range sparesData {
		mtbf, _ := failure.ComputeMTBF(recordsData, spare.EquipmentID)
		rate := failure.ComputeFailureRate(mtbf)
		if inventory.NeedsReorder(spare, rate) {
			minStock := inventory.MinStock(spare, rate)
			alerts = append(alerts, inventory.ReorderAlert{
				PartID:       spare.ID,
				PartName:     spare.Name,
				EquipmentID:  spare.EquipmentID,
				CurrentStock: spare.CurrentStock,
				MinStock:     minStock,
				ReorderQty:   minStock - spare.CurrentStock,
			})
		}
	}

	return nil
}

// handleWorkOrders returns all work orders as JSON
func handleWorkOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success:   false,
			Error:     "Method not allowed",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		return
	}

	response := make([]WorkOrderResponse, 0, len(workOrders))
	for _, wo := range workOrders {
		response = append(response, WorkOrderResponse{
			ID:               wo.ID,
			EquipmentID:      wo.EquipmentID,
			EquipmentName:    wo.EquipmentName,
			Type:             string(wo.Type),
			Priority:         int(wo.Priority),
			EstimatedHours:   wo.EstimatedHours,
			SparePartsNeeded: wo.SparePartsNeeded,
			DueDate:          wo.DueDate.Format("2006-01-02"),
			Description:      wo.Description,
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success:   true,
		Data:      response,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// handleAlerts returns all reorder alerts as JSON
func handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success:   false,
			Error:     "Method not allowed",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		return
	}

	response := make([]ReorderAlertResponse, 0, len(alerts))
	for _, a := range alerts {
		response = append(response, ReorderAlertResponse{
			PartID:       a.PartID,
			PartName:     a.PartName,
			EquipmentID:  a.EquipmentID,
			CurrentStock: a.CurrentStock,
			MinStock:     a.MinStock,
			ReorderQty:   a.ReorderQty,
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success:   true,
		Data:      response,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// handleHealth returns equipment health status as JSON
func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success:   false,
			Error:     "Method not allowed",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		return
	}

	response := make([]EquipmentHealthResponse, 0, len(equipmentData))
	for _, eq := range equipmentData {
		mtbf, _ := failure.ComputeMTBF(recordsData, eq.ID)
		rate := failure.ComputeFailureRate(mtbf)
		_, mtbfLower, mtbfUpper := failure.NextFailureEstimate(recordsData, eq.ID)

		var nextFailure string
		if mtbf > 0 {
			nextFailure = time.Now().Add(time.Duration(mtbf) * time.Hour).Format("2006-01-02")
		}

		response = append(response, EquipmentHealthResponse{
			ID:             eq.ID,
			Name:           eq.Name,
			Dept:           eq.Dept,
			Category:       eq.Category,
			MTBF:           mtbf,
			FailureRate:    rate,
			NextFailureEst: fmt.Sprintf("%s [%.0f-%.0f]", nextFailure, mtbfLower, mtbfUpper),
			Status:         computeStatus(mtbf),
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success:   true,
		Data:      response,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// handleEquipmentDetail returns detailed info for a specific equipment
func handleEquipmentDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success:   false,
			Error:     "Method not allowed",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		return
	}

	// Extract equipment ID from path: /api/equipment/:id
	path := strings.TrimPrefix(r.URL.Path, "/api/equipment/")
	equipmentID := strings.TrimSuffix(path, "/")

	// Find equipment
	var equipment loader.Equipment
	found := false
	for _, eq := range equipmentData {
		if eq.ID == equipmentID {
			equipment = eq
			found = true
			break
		}
	}

	if !found {
		writeJSON(w, http.StatusNotFound, APIResponse{
			Success:   false,
			Error:     fmt.Sprintf("Equipment not found: %s", equipmentID),
			Timestamp: time.Now().Format(time.RFC3339),
		})
		return
	}

	// Compute detailed info
	mtbf, _ := failure.ComputeMTBF(recordsData, equipment.ID)
	mtbfEst, mtbfLower, mtbfUpper := failure.NextFailureEstimate(recordsData, equipment.ID)
	rate := failure.ComputeFailureRate(mtbf)
	failProb := failure.PredictFailureProbability(rate, 30*24) // 30 days

	// Count maintenance records
	maintCount := 0
	for _, rec := range recordsData {
		if rec.EquipmentID == equipment.ID {
			maintCount++
		}
	}

	// Calculate next failure time
	var nextFailureTime string
	if mtbf > 0 {
		nextFailureTime = time.Now().Add(time.Duration(mtbf) * time.Hour).Format("2006-01-02 15:04:05")
	}

	response := EquipmentDetailResponse{
		ID:                 equipment.ID,
		Name:               equipment.Name,
		Dept:               equipment.Dept,
		Category:           equipment.Category,
		MTBFHours:          equipment.MTBFHours,
		MTBFEstimate:       mtbfEst,
		MTBFLower:          mtbfLower,
		MTBFUpper:          mtbfUpper,
		FailureRate:        rate,
		FailureProbability: failProb,
		NextFailureTime:    nextFailureTime,
		MaintenanceCount:   maintCount,
		Status:             computeStatus(mtbf),
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success:   true,
		Data:      response,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// handleRoot handles the root path
func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	response := map[string]interface{}{
		"service": "equipment-predictor API",
		"version": "1.0.0",
		"endpoints": []map[string]string{
			{"path": "/api/workorders", "method": "GET", "description": "List all preventive maintenance work orders"},
			{"path": "/api/alerts", "method": "GET", "description": "List all spare part reorder alerts"},
			{"path": "/api/health", "method": "GET", "description": "List equipment health status"},
			{"path": "/api/equipment/:id", "method": "GET", "description": "Get detailed info for specific equipment"},
		},
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success:   true,
		Data:      response,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// main is the API server entry point
func main() {
	// Command line flags
	equipmentFile := flag.String("equipment", "", "Path to equipment CSV file (required)")
	maintenanceFile := flag.String("maintenance", "", "Path to maintenance records CSV file (required)")
	sparesFile := flag.String("spares", "", "Path to spare parts CSV file (required)")
	port := flag.String("port", "", "HTTP server port (overrides config)")
	configFile := flag.String("config", "config.yaml", "Path to configuration file")

	flag.Parse()

	// Load configuration
	var err error
	appConfig, err = config.LoadConfig(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load config file: %v (using defaults)\n", err)
		appConfig = config.DefaultConfig()
	}

	// Override port from CLI flag if provided, otherwise use config
	listenPort := *port
	if listenPort == "" {
		listenPort = appConfig.HttpPort
	}

	// Validate required flags
	if *equipmentFile == "" || *maintenanceFile == "" || *sparesFile == "" {
		fmt.Fprintf(os.Stderr, "Error: --equipment, --maintenance, and --spares are all required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	// Load data
	fmt.Printf("Loading data from %s, %s, %s...\n", *equipmentFile, *maintenanceFile, *sparesFile)
	if err := loadData(*equipmentFile, *maintenanceFile, *sparesFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading data: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d equipment, %d maintenance records, %d spare parts\n",
		len(equipmentData), len(recordsData), len(sparesData))
	fmt.Printf("Generated %d work orders and %d reorder alerts\n", len(workOrders), len(alerts))

	// Register HTTP handlers
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/api/workorders", handleWorkOrders)
	http.HandleFunc("/api/alerts", handleAlerts)
	http.HandleFunc("/api/health", handleHealth)
	http.HandleFunc("/api/equipment/", handleEquipmentDetail)

	// Start server
	addr := fmt.Sprintf(":%s", listenPort)
	fmt.Printf("Starting API server on %s\n", addr)
	fmt.Printf("Endpoints:\n")
	fmt.Printf("  GET /api/workorders  - List work orders\n")
	fmt.Printf("  GET /api/alerts     - List reorder alerts\n")
	fmt.Printf("  GET /api/health     - Equipment health status\n")
	fmt.Printf("  GET /api/equipment/:id - Equipment details\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}