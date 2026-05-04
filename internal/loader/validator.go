package loader

import (
	"fmt"
	"time"
)

// Severity levels for warnings
const (
	WarningSeverityInfo     = "INFO"
	WarningSeverityWarning  = "WARNING"
	WarningSeverityCritical = "CRITICAL"
)

// Warning represents a data quality warning
type Warning struct {
	Severity  string // INFO, WARNING, CRITICAL
	Field     string // Field name where issue was found
	Message   string // Human-readable warning message
	RecordID  string // ID of the problematic record
	Timestamp string // When the warning was generated
}

// Validator provides data quality validation for equipment records
type Validator struct {
	// Configurable thresholds
	MaxRepairDurationHours float64 // Default: 72 hours
	MaxAnnualFailures      int     // Default: 3 per year
}

// NewValidator creates a new Validator with default thresholds
func NewValidator() *Validator {
	return &Validator{
		MaxRepairDurationHours: 72.0,
		MaxAnnualFailures:      3,
	}
}

// ValidateEquipment checks equipment data for quality issues
func (v *Validator) ValidateEquipment(eq []Equipment) []Warning {
	var warnings []Warning

	for _, e := range eq {
		// Check for empty required fields
		if e.ID == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "ID",
				Message:   "设备ID不能为空",
				RecordID:  "N/A",
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		if e.Name == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "Name",
				Message:   "设备名称不能为空",
				RecordID:  e.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check MTBF is positive
		if e.MTBFHours <= 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "MTBFHours",
				Message:   fmt.Sprintf("设备 %s 的MTBF小时数无效: %.2f（应大于0）", e.Name, e.MTBFHours),
				RecordID:  e.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for suspiciously low MTBF (less than 100 hours = less than 4 days)
		if e.MTBFHours > 0 && e.MTBFHours < 100 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "MTBFHours",
				Message:   fmt.Sprintf("设备 %s 的MTBF过低: %.2f小时（约%.1f天），可能数据录入错误", e.Name, e.MTBFHours, e.MTBFHours/24),
				RecordID:  e.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	}

	return warnings
}

// ValidateMaintenanceRecords checks maintenance record data for quality issues
func (v *Validator) ValidateMaintenanceRecords(records []MaintenanceRecord, equipmentMap map[string]Equipment) []Warning {
	var warnings []Warning

	// Count failures per equipment per year
	failureCountByYear := make(map[string]map[int]int) // equipmentID -> year -> count

	for _, r := range records {
		// Check for empty required fields
		if r.ID == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "ID",
				Message:   "工单ID不能为空",
				RecordID:  "N/A",
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		if r.EquipmentID == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "EquipmentID",
				Message:   "工单关联的设备ID不能为空",
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for zero/negative repair duration
		if r.RepairDurationHours <= 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "RepairDurationHours",
				Message:   fmt.Sprintf("工单 %s 的维修时长无效: %.2f小时（应大于0）", r.ID, r.RepairDurationHours),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for abnormally long repair duration (> 72 hours)
		if r.RepairDurationHours > v.MaxRepairDurationHours {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "RepairDurationHours",
				Message:   fmt.Sprintf("工单 %s 的维修时长异常: %.2f小时（超过%.0f小时阈值，可能需要关注）", r.ID, r.RepairDurationHours, v.MaxRepairDurationHours),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for future failure time
		if r.FailureTime.After(time.Now()) {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "FailureTime",
				Message:   fmt.Sprintf("工单 %s 的故障时间在未来: %s（请检查数据）", r.ID, r.FailureTime.Format("2006-01-02")),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for very old records (before 2000)
		if r.FailureTime.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityInfo,
				Field:     "FailureTime",
				Message:   fmt.Sprintf("工单 %s 的故障时间异常早: %s（数据可能来自历史归档）", r.ID, r.FailureTime.Format("2006-01-02")),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Track failure count per equipment per year
		year := r.FailureTime.Year()
		if failureCountByYear[r.EquipmentID] == nil {
			failureCountByYear[r.EquipmentID] = make(map[int]int)
		}
		failureCountByYear[r.EquipmentID][year]++
	}

	// Check for high frequency failures per equipment per year
	for equipID, yearCount := range failureCountByYear {
		for year, count := range yearCount {
			if count > v.MaxAnnualFailures {
				equipName := equipID
				if eq, ok := equipmentMap[equipID]; ok {
					equipName = eq.Name
				}
				warnings = append(warnings, Warning{
					Severity:  WarningSeverityWarning,
					Field:     "Frequency",
					Message:   fmt.Sprintf("设备 %s (%s) 在%d年发生%d次故障（超过阈值%d次），建议重点关注", equipName, equipID, year, count, v.MaxAnnualFailures),
					RecordID:  equipID,
					Timestamp: time.Now().Format(time.RFC3339),
				})
			}
		}
	}

	// Check for duplicate record IDs
	seenIDs := make(map[string]bool)
	for _, r := range records {
		if seenIDs[r.ID] {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "ID",
				Message:   fmt.Sprintf("工单ID %s 存在重复记录", r.ID),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
		seenIDs[r.ID] = true
	}

	// Check for negative cost
	for _, r := range records {
		if r.Cost < 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "Cost",
				Message:   fmt.Sprintf("工单 %s 的维修费用为负数: %.2f（请检查数据）", r.ID, r.Cost),
				RecordID:  r.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	}

	return warnings
}

// ValidateSpareParts checks spare parts inventory for quality issues
func (v *Validator) ValidateSpareParts(spares []SparePart) []Warning {
	var warnings []Warning

	for _, s := range spares {
		// Check for empty required fields
		if s.ID == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "ID",
				Message:   "配件ID不能为空",
				RecordID:  "N/A",
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		if s.Name == "" {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "Name",
				Message:   fmt.Sprintf("配件 %s 的名称为空", s.ID),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for negative stock
		if s.CurrentStock < 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "CurrentStock",
				Message:   fmt.Sprintf("配件 %s (%s) 的当前库存为负数: %.2f", s.ID, s.Name, s.CurrentStock),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for negative min stock
		if s.MinStock < 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityCritical,
				Field:     "MinStock",
				Message:   fmt.Sprintf("配件 %s (%s) 的最低库存为负数: %.2f", s.ID, s.Name, s.MinStock),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check if current stock is below min stock
		if s.CurrentStock < s.MinStock {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "CurrentStock",
				Message:   fmt.Sprintf("配件 %s (%s) 当前库存(%.2f)低于最低库存(%.2f)，需要补货", s.ID, s.Name, s.CurrentStock, s.MinStock),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for negative lead time
		if s.LeadTimeDays < 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "LeadTimeDays",
				Message:   fmt.Sprintf("配件 %s (%s) 的交付周期为负数: %d天", s.ID, s.Name, s.LeadTimeDays),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}

		// Check for negative unit cost
		if s.UnitCost < 0 {
			warnings = append(warnings, Warning{
				Severity:  WarningSeverityWarning,
				Field:     "UnitCost",
				Message:   fmt.Sprintf("配件 %s (%s) 的单位成本为负数: %.2f", s.ID, s.Name, s.UnitCost),
				RecordID:  s.ID,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	}

	return warnings
}

// ValidateAll runs all validation checks and returns combined warnings
func (v *Validator) ValidateAll(
	equipment []Equipment,
	records []MaintenanceRecord,
	spares []SparePart,
) []Warning {
	var allWarnings []Warning

	// Build equipment lookup map
	equipmentMap := make(map[string]Equipment)
	for _, e := range equipment {
		equipmentMap[e.ID] = e
	}

	// Run all validations
	allWarnings = append(allWarnings, v.ValidateEquipment(equipment)...)
	allWarnings = append(allWarnings, v.ValidateMaintenanceRecords(records, equipmentMap)...)
	allWarnings = append(allWarnings, v.ValidateSpareParts(spares)...)

	return allWarnings
}

// FormatWarningsForConsole formats warnings for console output with ANSI colors
func FormatWarningsForConsole(warnings []Warning) string {
	if len(warnings) == 0 {
		return ""
	}

	output := "\n\x1b[33m═══════════════════════════════════════════════════════════════\x1b[0m\n"
	output += "\x1b[33m⚠  数据质量警告 (共 " + fmt.Sprintf("%d", len(warnings)) + " 条)\x1b[0m\n"
	output += "\x1b[33m═══════════════════════════════════════════════════════════════\x1b[0m\n\n"

	for i, w := range warnings {
		// Color based on severity
		colorCode := "\x1b[33m" // Default yellow for warning
		if w.Severity == WarningSeverityCritical {
			colorCode = "\x1b[31m" // Red for critical
		} else if w.Severity == WarningSeverityInfo {
			colorCode = "\x1b[36m" // Cyan for info
		}

		output += fmt.Sprintf("%s[%d] %s [%s]\x1b[0m\n", colorCode, i+1, w.Severity, w.RecordID)
		output += fmt.Sprintf("   字段: %s\n", w.Field)
		output += fmt.Sprintf("   %s\n\n", w.Message)
	}

	output += "\x1b[33m═══════════════════════════════════════════════════════════════\x1b[0m\n"

	return output
}
