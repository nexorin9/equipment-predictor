package dept

import (
	"equipment-predictor/internal/failure"
	"equipment-predictor/internal/inventory"
	"equipment-predictor/internal/loader"
	"equipment-predictor/internal/workorder"
	"fmt"
	"sort"
)

// DeptView represents the aggregated view for a department
type DeptView struct {
	Dept           string            // Department name
	EquipmentCount int               // Number of equipment in this department
	PendingOrders  []workorder.WorkOrder  // Work orders for this department's equipment
	ReorderAlerts  []inventory.ReorderAlert // Reorder alerts for this department's spare parts
	AvgMTBF        float64           // Average MTBF across equipment in this department
	TotalCost      float64           // Estimated maintenance cost
}

// GroupByDepartment groups equipment, work orders, and alerts by department
func GroupByDepartment(equipment []loader.Equipment, records []loader.MaintenanceRecord, spares []loader.SparePart, orders []workorder.WorkOrder, alerts []inventory.ReorderAlert) map[string]DeptView {
	deptMap := make(map[string]DeptView)

	// First, initialize department views from equipment
	for _, eq := range equipment {
		if _, exists := deptMap[eq.Dept]; !exists {
			deptMap[eq.Dept] = DeptView{
				Dept:           eq.Dept,
				EquipmentCount: 0,
				PendingOrders:  []workorder.WorkOrder{},
				ReorderAlerts:  []inventory.ReorderAlert{},
				AvgMTBF:        0,
				TotalCost:      0,
			}
		}
		// Increment equipment count
		dv := deptMap[eq.Dept]
		dv.EquipmentCount++
		deptMap[eq.Dept] = dv
	}

	// Group work orders by equipment's department
	for _, wo := range orders {
		for _, eq := range equipment {
			if eq.ID == wo.EquipmentID {
				if dv, exists := deptMap[eq.Dept]; exists {
					dv.PendingOrders = append(dv.PendingOrders, wo)
					deptMap[eq.Dept] = dv
				}
				break
			}
		}
	}

	// Group reorder alerts by equipment's department
	for _, alert := range alerts {
		for _, eq := range equipment {
			if eq.ID == alert.EquipmentID {
				if dv, exists := deptMap[eq.Dept]; exists {
					dv.ReorderAlerts = append(dv.ReorderAlerts, alert)
					deptMap[eq.Dept] = dv
				}
				break
			}
		}
	}

	// Compute average MTBF per department
	for dept, dv := range deptMap {
		var totalMTBF float64
		var deptEquipmentCount int
		for _, eq := range equipment {
			if eq.Dept == dept {
				mtbf, _ := failure.ComputeMTBF(records, eq.ID)
				if mtbf > 0 {
					totalMTBF += mtbf
					deptEquipmentCount++
				}
			}
		}
		if deptEquipmentCount > 0 {
			dv.AvgMTBF = totalMTBF / float64(deptEquipmentCount)
		}
		deptMap[dept] = dv
	}

	// Compute total estimated cost per department
	for dept, dv := range deptMap {
		var totalCost float64
		for _, wo := range dv.PendingOrders {
			totalCost += wo.EstimatedHours * 200 // Assume 200 yuan per hour
		}
		dv.TotalCost = totalCost
		deptMap[dept] = dv
	}

	return deptMap
}

// FilterByDepartment filters a map of department views to a specific department
func FilterByDepartment(deptViews map[string]DeptView, deptName string) (DeptView, bool) {
	if deptName == "" || deptName == "all" {
		// Return aggregated view of all departments
		return AggregateAllDepts(deptViews), true
	}
	dv, exists := deptViews[deptName]
	return dv, exists
}

// AggregateAllDepts combines all department views into one
func AggregateAllDepts(deptViews map[string]DeptView) DeptView {
	agg := DeptView{
		Dept:           "全院",
		EquipmentCount: 0,
		PendingOrders:  []workorder.WorkOrder{},
		ReorderAlerts:  []inventory.ReorderAlert{},
		AvgMTBF:        0,
		TotalCost:      0,
	}

	var totalMTBF float64
	for _, dv := range deptViews {
		agg.EquipmentCount += dv.EquipmentCount
		agg.PendingOrders = append(agg.PendingOrders, dv.PendingOrders...)
		agg.ReorderAlerts = append(agg.ReorderAlerts, dv.ReorderAlerts...)
		totalMTBF += dv.AvgMTBF * float64(dv.EquipmentCount)
		agg.TotalCost += dv.TotalCost
	}

	if agg.EquipmentCount > 0 {
		agg.AvgMTBF = totalMTBF / float64(agg.EquipmentCount)
	}

	return agg
}

// GetAllDepts returns a sorted list of department names
func GetAllDepts(deptViews map[string]DeptView) []string {
	depts := make([]string, 0, len(deptViews))
	for dept := range deptViews {
		depts = append(depts, dept)
	}
	sort.Strings(depts)
	return depts
}

// ToMarkdown generates a markdown table for department views
func ToMarkdown(deptViews map[string]DeptView) string {
	var content string
	content += "# 科室视图报告\n\n"
	content += fmt.Sprintf("生成时间: %s\n\n", "2026-01-01")

	depts := GetAllDepts(deptViews)

	content += "## 科室总览\n\n"
	content += "| 科室 | 设备数 | 工单数 | 预警数 | 平均MTBF(小时) | 预估成本(元) |\n"
	content += "|------|--------|--------|--------------|-------------|\n"

	for _, dept := range depts {
		dv := deptViews[dept]
		content += fmt.Sprintf("| %s | %d | %d | %d | %.1f | %.2f |\n",
			dept, dv.EquipmentCount, len(dv.PendingOrders), len(dv.ReorderAlerts), dv.AvgMTBF, dv.TotalCost)
	}

	// Add summary row
	agg := AggregateAllDepts(deptViews)
	content += fmt.Sprintf("| **总计** | **%d** | **%d** | **%d** | **%.1f** | **%.2f** |\n",
		agg.EquipmentCount, len(agg.PendingOrders), len(agg.ReorderAlerts), agg.AvgMTBF, agg.TotalCost)

	// Add detailed sections for each department
	content += "\n## 科室详情\n\n"
	for _, dept := range depts {
		dv := deptViews[dept]
		content += fmt.Sprintf("### %s\n\n", dept)
		content += fmt.Sprintf("- 设备数量: %d\n", dv.EquipmentCount)
		content += fmt.Sprintf("- 待处理工单: %d\n", len(dv.PendingOrders))
		content += fmt.Sprintf("- 配件预警: %d\n", len(dv.ReorderAlerts))
		content += fmt.Sprintf("- 平均MTBF: %.1f 小时\n", dv.AvgMTBF)
		content += fmt.Sprintf("- 预估成本: %.2f 元\n\n", dv.TotalCost)

		if len(dv.PendingOrders) > 0 {
			content += "#### 工单列表\n\n"
			content += "| ID | 设备 | 优先级 | 预计工时 | 截止日期 | MTBF置信区间 |\n"
			content += "|----|------|--------|----------|----------|--------------|\n"
			for _, wo := range dv.PendingOrders {
				priorityStr := "低"
				if wo.Priority >= 5 {
					priorityStr = "高"
				} else if wo.Priority >= 3 {
					priorityStr = "中"
				}
				mtbfCI := wo.MTBFCI
				if mtbfCI == "" {
					mtbfCI = "-"
				}
				content += fmt.Sprintf("| %s | %s | %s | %.1fh | %s | %s |\n",
					wo.ID, wo.EquipmentName, priorityStr, wo.EstimatedHours, wo.DueDate.Format("2006-01-02"), mtbfCI)
			}
			content += "\n"
		}

		if len(dv.ReorderAlerts) > 0 {
			content += "#### 配件预警\n\n"
			content += "| 配件ID | 配件名称 | 当前库存 | 最低库存 | 需补货量 |\n"
			content += "|--------|----------|----------|----------|----------|\n"
			for _, alert := range dv.ReorderAlerts {
				content += fmt.Sprintf("| %s | %s | %.2f | %.2f | %.2f |\n",
					alert.PartID, alert.PartName, alert.CurrentStock, alert.MinStock, alert.ReorderQty)
			}
			content += "\n"
		}
	}

	return content
}

// ToHTML generates an HTML table for department views
func ToHTML(deptViews map[string]DeptView) string {
	var html string

	html = "<!DOCTYPE html>\n<html lang=\"zh-CN\">\n<head>\n"
	html += "<meta charset=\"UTF-8\">\n"
	html += "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n"
	html += "<title>科室视图报告</title>\n"
	html += "<style>\n"
	html += "body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 20px; background: #f5f5f5; }\n"
	html += "h1 { color: #333; border-bottom: 2px solid #1976D2; padding-bottom: 10px; }\n"
	html += "h2 { color: #1976D2; margin-top: 30px; }\n"
	html += "h3 { color: #333; margin-top: 20px; }\n"
	html += "table { width: 100%; border-collapse: collapse; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.12); margin-top: 15px; }\n"
	html += "th { background: #1976D2; color: white; padding: 12px; text-align: left; }\n"
	html += "td { padding: 10px; border-bottom: 1px solid #ddd; }\n"
	html += "tr:hover { background: #f5f5f5; }\n"
	html += ".dept-card { background: white; padding: 20px; box-shadow: 0 1px 3px rgba(0,0,0,0.12); margin-bottom: 20px; border-radius: 8px; }\n"
	html += ".stat { display: inline-block; margin-right: 30px; }\n"
	html += ".stat-value { font-size: 24px; font-weight: bold; color: #1976D2; }\n"
	html += ".stat-label { color: #666; }\n"
	html += ".alert-box { background: #ffebee; border-left: 4px solid #d32f2f; padding: 15px; margin: 15px 0; }\n"
	html += ".priority-high { color: #d32f2f; font-weight: bold; }\n"
	html += ".priority-medium { color: #f57c00; }\n"
	html += ".priority-low { color: #388e3c; }\n"
	html += "</style>\n"
	html += "</head>\n<body>\n"

	html += "<h1>🏥 科室视图报告</h1>\n"
	html += fmt.Sprintf("<p>生成时间: %s</p>\n", "2026-01-01")

	depts := GetAllDepts(deptViews)

	// Summary statistics
	agg := AggregateAllDepts(deptViews)
	html += "<div class=\"dept-card\">\n"
	html += "<h2>全院概览</h2>\n"
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">科室数</span></div>\n", len(depts))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">设备总数</span></div>\n", agg.EquipmentCount)
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">待处理工单</span></div>\n", len(agg.PendingOrders))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%d</span><br><span class=\"stat-label\">配件预警</span></div>\n", len(agg.ReorderAlerts))
	html += fmt.Sprintf("<div class=\"stat\"><span class=\"stat-value\">%.1f</span><br><span class=\"stat-label\">平均MTBF(小时)</span></div>\n", agg.AvgMTBF)
	html += "</div>\n"

	// Department overview table
	html += "<h2>科室总览</h2>\n"
	html += "<table>\n"
	html += "<thead><tr><th>科室</th><th>设备数</th><th>工单数</th><th>预警数</th><th>平均MTBF(小时)</th><th>预估成本(元)</th></tr></thead>\n"
	html += "<tbody>\n"
	for _, dept := range depts {
		dv := deptViews[dept]
		html += fmt.Sprintf("<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td>%.1f</td><td>%.2f</td></tr>\n",
			dept, dv.EquipmentCount, len(dv.PendingOrders), len(dv.ReorderAlerts), dv.AvgMTBF, dv.TotalCost)
	}
	html += fmt.Sprintf("<tr style=\"font-weight:bold;background:#e3f2fd;\"><td>总计</td><td>%d</td><td>%d</td><td>%d</td><td>%.1f</td><td>%.2f</td></tr>\n",
		agg.EquipmentCount, len(agg.PendingOrders), len(agg.ReorderAlerts), agg.AvgMTBF, agg.TotalCost)
	html += "</tbody>\n</table>\n"

	// Detailed sections for each department
	for _, dept := range depts {
		dv := deptViews[dept]
		html += "<div class=\"dept-card\">\n"
		html += fmt.Sprintf("<h2>📋 %s</h2>\n", dept)
		html += fmt.Sprintf("<p>设备数量: %d | 工单: %d | 预警: %d | 平均MTBF: %.1f小时 | 预估成本: %.2f元</p>\n",
			dv.EquipmentCount, len(dv.PendingOrders), len(dv.ReorderAlerts), dv.AvgMTBF, dv.TotalCost)

		if len(dv.PendingOrders) > 0 {
			html += "<h3>工单列表</h3>\n"
			html += "<table>\n"
			html += "<thead><tr><th>ID</th><th>设备</th><th>优先级</th><th>预计工时</th><th>截止日期</th><th>MTBF置信区间</th></tr></thead>\n"
			html += "<tbody>\n"
			for _, wo := range dv.PendingOrders {
				priorityClass := "priority-low"
				priorityStr := "低"
				if wo.Priority >= 5 {
					priorityClass = "priority-high"
					priorityStr = "高"
				} else if wo.Priority >= 3 {
					priorityClass = "priority-medium"
					priorityStr = "中"
				}
				mtbfCI := wo.MTBFCI
				if mtbfCI == "" {
					mtbfCI = "-"
				}
				html += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td class=\"%s\">%s</td><td>%.1fh</td><td>%s</td><td><code>%s</code></td></tr>\n",
					wo.ID, wo.EquipmentName, priorityClass, priorityStr, wo.EstimatedHours, wo.DueDate.Format("2006-01-02"), mtbfCI)
			}
			html += "</tbody>\n</table>\n"
		}

		if len(dv.ReorderAlerts) > 0 {
			html += "<div class=\"alert-box\">\n"
			html += "<h3>⚠️ 配件预警</h3>\n"
			html += "<table>\n"
			html += "<thead><tr><th>配件ID</th><th>配件名称</th><th>当前库存</th><th>最低库存</th><th>需补货量</th></tr></thead>\n"
			html += "<tbody>\n"
			for _, alert := range dv.ReorderAlerts {
				html += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td style=\"color:#d32f2f\">%.2f</td><td>%.2f</td><td>%.2f</td></tr>\n",
					alert.PartID, alert.PartName, alert.CurrentStock, alert.MinStock, alert.ReorderQty)
			}
			html += "</tbody>\n</table>\n"
			html += "</div>\n"
		}

		html += "</div>\n"
	}

	html += "</body>\n</html>\n"

	return html
}