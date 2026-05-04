package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAPIResponse tests the APIResponse structure
func TestAPIResponse(t *testing.T) {
	response := APIResponse{
		Success:   true,
		Data:      "test data",
		Timestamp: "2024-01-01T00:00:00Z",
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal APIResponse: %v", err)
	}

	var decoded APIResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal APIResponse: %v", err)
	}

	if decoded.Success != true {
		t.Errorf("Expected Success=true, got %v", decoded.Success)
	}
}

// TestWorkOrderResponse tests the WorkOrderResponse structure
func TestWorkOrderResponse(t *testing.T) {
	response := WorkOrderResponse{
		ID:             "WO-PM-eq001-2024",
		EquipmentID:    "eq001",
		EquipmentName:  "CT Scanner",
		Type:           "PREVENTIVE",
		Priority:       5,
		EstimatedHours: 2.0,
		DueDate:        "2024-01-15",
		Description:    "Preventive maintenance",
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal WorkOrderResponse: %v", err)
	}

	var decoded WorkOrderResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal WorkOrderResponse: %v", err)
	}

	if decoded.ID != response.ID {
		t.Errorf("Expected ID=%s, got %s", response.ID, decoded.ID)
	}
	if decoded.Priority != response.Priority {
		t.Errorf("Expected Priority=%d, got %d", response.Priority, decoded.Priority)
	}
}

// TestReorderAlertResponse tests the ReorderAlertResponse structure
func TestReorderAlertResponse(t *testing.T) {
	response := ReorderAlertResponse{
		PartID:       "sp001",
		PartName:     "X-ray Tube",
		EquipmentID:  "eq001",
		CurrentStock: 2.0,
		MinStock:     5.0,
		ReorderQty:   3.0,
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal ReorderAlertResponse: %v", err)
	}

	var decoded ReorderAlertResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal ReorderAlertResponse: %v", err)
	}

	if decoded.ReorderQty != 3.0 {
		t.Errorf("Expected ReorderQty=3.0, got %f", decoded.ReorderQty)
	}
}

// TestEquipmentHealthResponse tests the EquipmentHealthResponse structure
func TestEquipmentHealthResponse(t *testing.T) {
	response := EquipmentHealthResponse{
		ID:             "eq001",
		Name:           "MRI Scanner",
		Dept:           "Radiology",
		Category:       "Imaging",
		MTBF:           720.0,
		FailureRate:    0.0014,
		NextFailureEst: "2024-02-01 [600-850]",
		Status:         "healthy",
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal EquipmentHealthResponse: %v", err)
	}

	var decoded EquipmentHealthResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal EquipmentHealthResponse: %v", err)
	}

	if decoded.Status != "healthy" {
		t.Errorf("Expected Status=healthy, got %s", decoded.Status)
	}
}

// TestEquipmentDetailResponse tests the EquipmentDetailResponse structure
func TestEquipmentDetailResponse(t *testing.T) {
	response := EquipmentDetailResponse{
		ID:                 "eq001",
		Name:               "CT Scanner",
		Dept:               "Radiology",
		Category:           "Imaging",
		MTBFHours:          500.0,
		MTBFEstimate:       720.0,
		MTBFLower:          560.0,
		MTBFUpper:          920.0,
		FailureRate:        0.0014,
		FailureProbability: 0.34,
		NextFailureTime:    "2024-02-01 10:00:00",
		MaintenanceCount:   15,
		Status:             "warning",
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal EquipmentDetailResponse: %v", err)
	}

	var decoded EquipmentDetailResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal EquipmentDetailResponse: %v", err)
	}

	if decoded.MTBFLower != 560.0 {
		t.Errorf("Expected MTBFLower=560.0, got %f", decoded.MTBFLower)
	}
	if decoded.MTBFUpper != 920.0 {
		t.Errorf("Expected MTBFUpper=920.0, got %f", decoded.MTBFUpper)
	}
}

// TestComputeStatus tests the computeStatus function
func TestComputeStatus(t *testing.T) {
	tests := []struct {
		mtbf    float64
		want    string
	}{
		{1500.0, "healthy"},
		{1000.0, "healthy"},
		{800.0, "warning"},
		{600.0, "warning"},
		{400.0, "critical"},
		{100.0, "critical"},
	}

	for _, tt := range tests {
		got := computeStatus(tt.mtbf)
		if got != tt.want {
			t.Errorf("computeStatus(%f) = %s, want %s", tt.mtbf, got, tt.want)
		}
	}
}

// TestRootHandler tests the root endpoint
func TestRootHandler(t *testing.T) {
	req, _ := http.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	handleRoot(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response APIResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected Success=true")
	}
}

// TestWorkOrdersHandler tests the workorders endpoint
func TestWorkOrdersHandlerGET(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/workorders", nil)
	w := httptest.NewRecorder()
	handleWorkOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}
}

// TestWorkOrdersHandlerMethodNotAllowed tests that non-GET methods are rejected
func TestWorkOrdersHandlerMethodNotAllowed(t *testing.T) {
	req, _ := http.NewRequest("POST", "/api/workorders", nil)
	w := httptest.NewRecorder()
	handleWorkOrders(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

// TestAlertsHandlerGET tests the alerts endpoint
func TestAlertsHandlerGET(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/alerts", nil)
	w := httptest.NewRecorder()
	handleAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// TestHealthHandlerGET tests the health endpoint
func TestHealthHandlerGET(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()
	handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// TestEquipmentDetailHandlerGET tests the equipment detail endpoint
func TestEquipmentDetailHandlerGET(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/equipment/eq001", nil)
	w := httptest.NewRecorder()
	handleEquipmentDetail(w, req)

	// Without data loaded, this should return 404
	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 (no data), got %d", w.Code)
	}
}

// TestWriteJSON tests the writeJSON helper
func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"key": "value"}
	writeJSON(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}
}