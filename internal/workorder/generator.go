package workorder

import (
	"equipment-predictor/internal/failure"
	"equipment-predictor/internal/inventory"
	"equipment-predictor/internal/loader"
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"time"
)

// MaintenanceType represents the type of maintenance
type MaintenanceType string

const (
	PREVENTIVE   MaintenanceType = "PREVENTIVE"
	CORRECTIVE   MaintenanceType = "CORRECTIVE"
	INSPECTION   MaintenanceType = "INSPECTION"
)

// Priority represents work order priority (1-5, 5 being highest)
type Priority int

const (
	PRIORITY_LOW    Priority = 1
	PRIORITY_MEDIUM Priority = 3
	PRIORITY_HIGH   Priority = 5
)

// WorkOrder represents a maintenance work order
type WorkOrder struct {
	ID               string
	EquipmentID      string
	EquipmentName    string
	Type             MaintenanceType
	Priority         Priority
	EstimatedHours   float64
	SparePartsNeeded []string
	DueDate          time.Time
	Description      string
	ConfidencePct    float64 // Confidence percentage for MTBF prediction (e.g., 95 for 95%)
	MTBFCI          string  // Formatted confidence interval string (e.g., "720h [560, 920h] 95%CI")
}

// GeneratePreventiveWorkOrders generates preventive maintenance work orders
func GeneratePreventiveWorkOrders(equipment []loader.Equipment, records []loader.MaintenanceRecord, spares []loader.SparePart, daysAhead int) []WorkOrder {
	return GeneratePreventiveWorkOrdersWithCI(equipment, records, spares, daysAhead, 95.0)
}

// GeneratePreventiveWorkOrdersWithCI generates preventive maintenance work orders with confidence intervals
func GeneratePreventiveWorkOrdersWithCI(equipment []loader.Equipment, records []loader.MaintenanceRecord, spares []loader.SparePart, daysAhead int, confidencePct float64) []WorkOrder {
	var orders []WorkOrder
	hoursAhead := float64(daysAhead * 24)

	for _, eq := range equipment {
		// Compute MTBF with confidence interval
		ci := failure.ComputeMTBFConfidenceInterval(records, eq.ID, confidencePct)
		if ci.PointEstimate == 0 {
			continue
		}

		rate := failure.ComputeFailureRate(ci.PointEstimate)
		_ = rate // rate is used indirectly via PredictFailureProbabilityWithSeasonal

		// Apply seasonal adjustment to failure probability
		failProb, _, seasonalFactor := failure.PredictFailureProbabilityWithSeasonal(
			records, eq.ID, ci.PointEstimate, hoursAhead, confidencePct)

		// Check if spare parts are available
		hasSpare := false
		var neededSpares []string
		for _, spare := range spares {
			if spare.EquipmentID == eq.ID && spare.CurrentStock >= spare.MinStock {
				hasSpare = true
				neededSpares = append(neededSpares, spare.ID)
			}
		}

		priority := ComputePriority(eq, failProb, hasSpare)

		// Format seasonal note if factor != 1.0
		seasonalNote := ""
		if seasonalFactor != 1.0 {
			seasonalNote = fmt.Sprintf(" [季节因子: %.2f]", seasonalFactor)
		}

		orders = append(orders, WorkOrder{
			ID:               fmt.Sprintf("WO-PM-%s-%d", eq.ID, time.Now().Year()),
			EquipmentID:      eq.ID,
			EquipmentName:    eq.Name,
			Type:             PREVENTIVE,
			Priority:         priority,
			EstimatedHours:   2.0,
			SparePartsNeeded: neededSpares,
			DueDate:          time.Now().AddDate(0, 0, daysAhead),
			Description:      fmt.Sprintf("预防性维护 for %s. 故障概率(考虑季节性): %.2f%%%s", eq.Name, failProb*100, seasonalNote),
			ConfidencePct:    confidencePct,
			MTBFCI:          ci.FormatCI(),
		})
	}

	// Sort by priority (highest first)
	sort.Slice(orders, func(i, j int) bool {
		return orders[i].Priority > orders[j].Priority
	})

	return orders
}

// ComputePriority calculates priority based on equipment and failure probability
func ComputePriority(equipment loader.Equipment, failureProb float64, hasSpare bool) Priority {
	score := failureProb * 100

	if !hasSpare {
		score += 20 // Bonus for missing spare parts
	}

	switch {
	case score >= 70:
		return PRIORITY_HIGH
	case score >= 40:
		return PRIORITY_MEDIUM
	default:
		return PRIORITY_LOW
	}
}

// ToMarkdown converts work order to markdown format
func (wo WorkOrder) ToMarkdown() string {
	mtbfCI := wo.MTBFCI
	if mtbfCI == "" {
		mtbfCI = "-"
	}
	return fmt.Sprintf("## Work Order: %s\n\n- **Equipment**: %s (%s)\n- **Type**: %s\n- **Priority**: %d\n- **Estimated Hours**: %.1f\n- **Due Date**: %s\n- **MTBF Confidence Interval**: %s\n- **Description**: %s\n",
		wo.ID, wo.EquipmentName, wo.EquipmentID, wo.Type, wo.Priority, wo.EstimatedHours, wo.DueDate.Format("2006-01-02"), mtbfCI, wo.Description)
}

// ToHTML converts work order to HTML format
func (wo WorkOrder) ToHTML() string {
	color := "green"
	if wo.Priority >= 4 {
		color = "red"
	} else if wo.Priority >= 2 {
		color = "orange"
	}
	mtbfCI := wo.MTBFCI
	if mtbfCI == "" {
		mtbfCI = "-"
	}
	return fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td style="color:%s">%d</td><td>%.1f</td><td>%s</td><td>%s</td></tr>`,
		wo.ID, wo.EquipmentName, color, wo.Priority, wo.EstimatedHours, wo.DueDate.Format("2006-01-02"), mtbfCI)
}

// ExportWorkOrdersCSV exports work orders to CSV file
func ExportWorkOrdersCSV(orders []WorkOrder, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"ID", "EquipmentID", "EquipmentName", "Type", "Priority", "EstimatedHours", "DueDate", "MTBFConfInterval", "Description"}); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	// Write records
	for _, wo := range orders {
		mtbfCI := wo.MTBFCI
		if mtbfCI == "" {
			mtbfCI = "-"
		}
		record := []string{
			wo.ID,
			wo.EquipmentID,
			wo.EquipmentName,
			string(wo.Type),
			fmt.Sprintf("%d", wo.Priority),
			fmt.Sprintf("%.1f", wo.EstimatedHours),
			wo.DueDate.Format("2006-01-02"),
			mtbfCI,
			wo.Description,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("writing CSV record: %w", err)
		}
	}
	return nil
}

// GenerateMarkdownReport generates a markdown report and writes to file
func GenerateMarkdownReport(orders []WorkOrder, spares []loader.SparePart, equipment []loader.Equipment, path string) error {
	var content string

	content += "# 预防性维护工单报告\n\n"
	content += fmt.Sprintf("生成时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	// Summary statistics
	content += "## 摘要统计\n\n"
	content += fmt.Sprintf("- 工单总数: %d\n", len(orders))
	content += fmt.Sprintf("- 高优先级工单: %d\n", countPriority(orders, 5))
	content += fmt.Sprintf("- 中优先级工单: %d\n", countPriority(orders, 3))
	content += fmt.Sprintf("- 低优先级工单: %d\n", countPriority(orders, 1))
	content += fmt.Sprintf("- 配件总数: %d\n\n", len(spares))

	// Work order table
	content += "## 工单详情\n\n"
	content += "| ID | 设备 | 优先级 | 预计工时 | 截止日期 | 类型 |\n"
	content += "|----|------|--------|----------|----------|------|\n"
	for _, wo := range orders {
		priorityStr := "低"
		if wo.Priority >= 5 {
			priorityStr = "高"
		} else if wo.Priority >= 3 {
			priorityStr = "中"
		}
		content += fmt.Sprintf("| %s | %s | %s | %.1fh | %s | %s |\n",
			wo.ID, wo.EquipmentName, priorityStr, wo.EstimatedHours,
			wo.DueDate.Format("2006-01-02"), wo.Type)
	}

	// Reorder alerts
	content += "\n## 配件预警\n\n"
	hasAlerts := false
	for _, spare := range spares {
		if spare.CurrentStock < spare.MinStock {
			hasAlerts = true
			break
		}
	}
	if hasAlerts {
		content += "| 配件ID | 配件名称 | 当前库存 | 最低库存 | 需补货量 |\n"
		content += "|--------|----------|----------|----------|----------|\n"
		for _, spare := range spares {
			if spare.CurrentStock < spare.MinStock {
				reorderQty := spare.MinStock - spare.CurrentStock
				content += fmt.Sprintf("| %s | %s | %.2f | %.2f | %.2f |\n",
					spare.ID, spare.Name, spare.CurrentStock, spare.MinStock, reorderQty)
			}
		}
	} else {
		content += "暂无预警。\n"
	}

	// Equipment MTBF ranking
	content += "\n## 设备MTBF排名\n\n"
	content += "| 设备ID | 设备名称 | 科室 | MTBF(小时) |\n"
	content += "|--------|----------|------|------------|\n"
	type mtbfEntry struct {
		id    string
		name  string
		dept  string
		mtbf  float64
	}
	var mtbfList []mtbfEntry
	for _, eq := range equipment {
		mtbfList = append(mtbfList, mtbfEntry{eq.ID, eq.Name, eq.Dept, eq.MTBFHours})
	}
	sort.Slice(mtbfList, func(i, j int) bool {
		return mtbfList[i].mtbf > mtbfList[j].mtbf
	})
	for _, entry := range mtbfList {
		content += fmt.Sprintf("| %s | %s | %s | %.1f |\n", entry.id, entry.name, entry.dept, entry.mtbf)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating markdown file: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("writing markdown content: %w", err)
	}
	return nil
}

func countPriority(orders []WorkOrder, priority Priority) int {
	count := 0
	for _, wo := range orders {
		if wo.Priority == priority {
			count++
		}
	}
	return count
}

// GenerateHTMLReport generates an HTML report with inline CSS and writes to file
func GenerateHTMLReport(orders []WorkOrder, spares []loader.SparePart, path string) error {
	var html string

	html = "<!DOCTYPE html>\n<html lang=\"zh-CN\">\n<head>\n"
	html += "<meta charset=\"UTF-8\">\n"
	html += "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n"
	html += "<title>预防性维护工单报告</title>\n"
	html += "<style>\n"
	html += "body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 20px; background: #f5f5f5; }\n"
	html += "h1 { color: #333; border-bottom: 2px solid #1976D2; padding-bottom: 10px; }\n"
	html += "h2 { color: #1976D2; margin-top: 30px; }\n"
	html += "table { width: 100%; border-collapse: collapse; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.12); margin-top: 15px; }\n"
	html += "th { background: #1976D2; color: white; padding: 12px; text-align: left; }\n"
	html += "td { padding: 10px; border-bottom: 1px solid #ddd; }\n"
	html += "tr:hover { background: #f5f5f5; }\n"
	html += ".priority-high { color: #d32f2f; font-weight: bold; }\n"
	html += ".priority-medium { color: #f57c00; }\n"
	html += ".priority-low { color: #388e3c; }\n"
	html += ".alert-box { background: #ffebee; border-left: 4px solid #d32f2f; padding: 15px; margin: 15px 0; }\n"
	html += ".summary { background: white; padding: 20px; box-shadow: 0 1px 3px rgba(0,0,0,0.12); margin-bottom: 20px; }\n"
	html += ".stat { display: inline-block; margin-right: 30px; }\n"
	html += ".stat-value { font-size: 24px; font-weight: bold; color: #1976D2; }\n"
	html += ".stat-label { color: #666; }\n"
	html += "</style>\n"
	html += "</head>\n<body>\n"

	html += "<h1>🏥 预防性维护工单报告</h1>\n"
	html += fmt.Sprintf("<p>生成时间: %s</p>\n", time.Now().Format("2006-01-02 15:04:05"))

	// Summary section
	html += "<div class=\"summary\">\n"
	html += "<h2>📊 摘要统计</h2>\n"
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">工单总数</span></div>\n", len(orders))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">高优先级</span></div>\n", countPriority(orders, 5))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">中优先级</span></div>\n", countPriority(orders, 3))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">低优先级</span></div>\n", countPriority(orders, 1))
	html += "</div>\n"

	// Work orders table
	html += "<h2>📋 工单详情</h2>\n"
	html += "<table>\n"
	html += "<thead><tr><th>ID</th><th>设备</th><th>优先级</th><th>预计工时</th><th>截止日期</th><th>类型</th><th>说明</th></tr></thead>\n"
	html += "<tbody>\n"
	for _, wo := range orders {
		priorityClass := "priority-low"
		priorityStr := "低"
		if wo.Priority >= 5 {
			priorityClass = "priority-high"
			priorityStr = "高"
		} else if wo.Priority >= 3 {
			priorityClass = "priority-medium"
			priorityStr = "中"
		}
		html += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td class=\"%s\">%s</td><td>%.1fh</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			wo.ID, wo.EquipmentName, priorityClass, priorityStr, wo.EstimatedHours,
			wo.DueDate.Format("2006-01-02"), wo.Type, wo.Description)
	}
	html += "</tbody>\n</table>\n"

	// Reorder alerts
	html += "<h2>⚠️ 配件预警</h2>\n"
	hasAlerts := false
	for _, spare := range spares {
		if spare.CurrentStock < spare.MinStock {
			hasAlerts = true
			break
		}
	}
	if hasAlerts {
		html += "<div class=\"alert-box\">\n"
		html += "<table>\n"
		html += "<thead><tr><th>配件ID</th><th>配件名称</th><th>当前库存</th><th>最低库存</th><th>需补货量</th></tr></thead>\n"
		html += "<tbody>\n"
		for _, spare := range spares {
			if spare.CurrentStock < spare.MinStock {
				reorderQty := spare.MinStock - spare.CurrentStock
				html += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td style=\"color:#d32f2f\">%.2f</td><td>%.2f</td><td>%.2f</td></tr>\n",
					spare.ID, spare.Name, spare.CurrentStock, spare.MinStock, reorderQty)
			}
		}
		html += "</tbody>\n</table>\n"
		html += "</div>\n"
	} else {
		html += "<p>暂无预警，库存状态正常。</p>\n"
	}

	html += "</body>\n</html>\n"

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating HTML file: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(html); err != nil {
		return fmt.Errorf("writing HTML content: %w", err)
	}
	return nil
}
