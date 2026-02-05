package transaction_statistics

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"interlace-webhook-check/tool/common"
)

// AmountRange 金额范围配置
type AmountRange struct {
	Min *float64 `json:"min"` // nil表示无下限
	Max *float64 `json:"max"` // nil表示无上限
}

// StatisticsItem 统计结果项
type StatisticsItem struct {
	Email       string  `json:"email,omitempty"` // 邮箱（可选，按邮箱分组时使用）
	Type        string  `json:"type"`
	AmountRange string  `json:"amountRange"`
	Count       int     `json:"count"`
	TotalAmount float64 `json:"totalAmount"`
}

// CalculateTransactionStatisticsResult 交易统计结果
type CalculateTransactionStatisticsResult struct {
	Message        string                      `json:"message"`
	Logs           []string                    `json:"logs"`
	Results        []StatisticsItem            `json:"results"`
	ResultsByMonth map[string][]StatisticsItem `json:"resultsByMonth,omitempty"` // 按年-月分组的结果
}

// CalculateTransactionStatistics 计算交易统计
// transactionFile: 交易文件路径
// amountField: 交易金额字段名
// typeField: 交易类型字段名
// statusField: 交易状态字段名
// emailField: 邮箱字段名（可选）
// timeField: 交易时间字段名（可选）
// excludeStatuses: 要排除的状态列表
// includeTypes: 要统计的类型列表
// amountRangesJSON: 金额范围配置的JSON字符串，格式：{"Type1": [{"min": 0, "max": 10}, {"min": null, "max": null}], ...}
// groupBy: 分组方式（"none", "email", "month", "month_email", "type"）
func CalculateTransactionStatistics(
	transactionFile string,
	amountField, typeField, statusField, emailField, timeField string,
	excludeStatuses, includeTypes []string,
	amountRangesJSON string,
	groupBy string,
) (*CalculateTransactionStatisticsResult, error) {
	result := &CalculateTransactionStatisticsResult{
		Logs:    []string{},
		Results: []StatisticsItem{},
	}

	// 解析金额范围配置
	amountRanges := make(map[string][]AmountRange)
	if err := json.Unmarshal([]byte(amountRangesJSON), &amountRanges); err != nil {
		return nil, fmt.Errorf("解析金额范围配置失败: %v", err)
	}

	// 读取交易文件
	logMsg := fmt.Sprintf("[INFO] 开始读取交易文件: %s", transactionFile)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	fileData, err := common.ReadFileData(transactionFile)
	if err != nil {
		errMsg := fmt.Sprintf("[ERROR] 读取交易文件失败: %v", err)
		result.Logs = append(result.Logs, errMsg)
		log.Println(errMsg)
		return nil, err
	}

	logMsg = fmt.Sprintf("[INFO] 文件表头: %v", fileData.Headers)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 文件总行数: %d", len(fileData.Rows))
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	// 查找字段索引
	amountIndex := -1
	typeIndex := -1
	statusIndex := -1
	emailIndex := -1
	timeIndex := -1

	for i, header := range fileData.Headers {
		if header == amountField {
			amountIndex = i
		}
		if header == typeField {
			typeIndex = i
		}
		if header == statusField {
			statusIndex = i
		}
		if emailField != "" && header == emailField {
			emailIndex = i
		}
		if timeField != "" && header == timeField {
			timeIndex = i
		}
	}

	if amountIndex == -1 {
		errMsg := fmt.Sprintf("[ERROR] 未找到交易金额字段: %s", amountField)
		result.Logs = append(result.Logs, errMsg)
		log.Println(errMsg)
		return nil, fmt.Errorf("未找到交易金额字段: %s", amountField)
	}
	if typeIndex == -1 {
		errMsg := fmt.Sprintf("[ERROR] 未找到交易类型字段: %s", typeField)
		result.Logs = append(result.Logs, errMsg)
		log.Println(errMsg)
		return nil, fmt.Errorf("未找到交易类型字段: %s", typeField)
	}
	if statusIndex == -1 {
		errMsg := fmt.Sprintf("[ERROR] 未找到交易状态字段: %s", statusField)
		result.Logs = append(result.Logs, errMsg)
		log.Println(errMsg)
		return nil, fmt.Errorf("未找到交易状态字段: %s", statusField)
	}

	logMsg = fmt.Sprintf("[INFO] 字段映射: 交易金额=%s(索引%d), 交易类型=%s(索引%d), 交易状态=%s(索引%d)",
		amountField, amountIndex, typeField, typeIndex, statusField, statusIndex)
	if emailIndex != -1 {
		logMsg += fmt.Sprintf(", 邮箱=%s(索引%d)", emailField, emailIndex)
	}
	if timeIndex != -1 {
		logMsg += fmt.Sprintf(", 交易时间=%s(索引%d)", timeField, timeIndex)
	}
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	// 构建排除状态集合（用于快速查找）
	excludeStatusSet := make(map[string]bool)
	for _, status := range excludeStatuses {
		excludeStatusSet[status] = true
	}

	// 构建包含类型集合（用于快速查找）
	includeTypeSet := make(map[string]bool)
	for _, t := range includeTypes {
		includeTypeSet[t] = true
	}

	// 输出初始统计信息
	totalRows := len(fileData.Rows)
	logMsg = fmt.Sprintf("[INFO] 文件总记录数: %d", totalRows)
	result.Logs = append(result.Logs, logMsg)
	log.Printf("[INFO] 文件总记录数: %d", totalRows)

	// 统计每个类型的原始条数
	typeCountMap := make(map[string]int)
	statusCountMap := make(map[string]int)
	for _, row := range fileData.Rows {
		if len(row) > typeIndex {
			typeValue := strings.TrimSpace(row[typeIndex])
			if typeValue != "" {
				typeCountMap[typeValue]++
			}
		}
		if len(row) > statusIndex {
			statusValue := strings.TrimSpace(row[statusIndex])
			if statusValue != "" {
				statusCountMap[statusValue]++
			}
		}
	}

	logMsg = "[INFO] 各类型原始记录数:"
	for typeName, count := range typeCountMap {
		logMsg += fmt.Sprintf(" %s=%d", typeName, count)
	}
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = "[INFO] 各状态原始记录数:"
	for statusName, count := range statusCountMap {
		logMsg += fmt.Sprintf(" %s=%d", statusName, count)
	}
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 筛选条件: 排除状态=%v, 包含类型=%v", excludeStatuses, includeTypes)
	result.Logs = append(result.Logs, logMsg)
	log.Printf("[INFO] 筛选条件: 排除状态=%v, 包含类型=%v", excludeStatuses, includeTypes)

	// 如果选择了时间字段，按年-月分组统计
	// 结构：monthKey -> email -> type -> rangeKey -> {count, totalAmount}
	// 如果没有选择时间字段，monthKey 使用空字符串 ""
	monthStatsMap := make(map[string]map[string]map[string]map[string]*StatisticsItem)

	processedCount := 0
	skippedCount := 0
	skippedByStatusCount := 0
	skippedByTypeCount := 0
	skippedByAmountParseCount := 0
	skippedByTimeParseCount := 0
	skippedByNoRangeCount := 0
	skippedByNoRangeMatchCount := 0
	typeAfterFilterCount := make(map[string]int) // 筛选后每个类型的条数

	// 遍历所有行
	for rowIndex, row := range fileData.Rows {
		if len(row) <= amountIndex || len(row) <= typeIndex || len(row) <= statusIndex {
			skippedCount++
			continue
		}

		// 获取状态
		status := strings.TrimSpace(row[statusIndex])
		if excludeStatusSet[status] {
			skippedCount++
			skippedByStatusCount++
			continue
		}

		// 获取类型
		transactionType := strings.TrimSpace(row[typeIndex])
		if !includeTypeSet[transactionType] {
			skippedCount++
			skippedByTypeCount++
			continue
		}

		// 解析金额
		amountStr := strings.TrimSpace(row[amountIndex])
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			logMsg := fmt.Sprintf("[WARN] 第%d行交易金额解析失败: '%s' (类型: %s)", rowIndex+2, amountStr, transactionType)
			result.Logs = append(result.Logs, logMsg)
			log.Println(logMsg)
			skippedCount++
			skippedByAmountParseCount++
			continue
		}

		// 取绝对值，确保金额为正数
		amount = math.Abs(amount)

		// 获取邮箱（如果选择了邮箱字段）
		email := ""
		if emailIndex != -1 && len(row) > emailIndex {
			email = strings.TrimSpace(row[emailIndex])
		}

		// 获取年-月（如果选择了时间字段）
		monthKey := ""
		if timeIndex != -1 && len(row) > timeIndex {
			timeStr := strings.TrimSpace(row[timeIndex])
			if timeStr != "" {
				// 解析时间并提取年-月
				t, err := parseTimeForMonth(timeStr)
				if err != nil {
					logMsg := fmt.Sprintf("[WARN] 第%d行时间解析失败: '%s'，跳过该行", rowIndex+2, timeStr)
					result.Logs = append(result.Logs, logMsg)
					log.Println(logMsg)
					skippedCount++
					skippedByTimeParseCount++
					continue
				}
				monthKey = t.Format("2006-01")
			}
		}

		// 获取该类型的金额范围配置
		ranges, exists := amountRanges[transactionType]
		if !exists || len(ranges) == 0 {
			logMsg := fmt.Sprintf("[WARN] 类型 %s 没有配置金额范围，跳过", transactionType)
			result.Logs = append(result.Logs, logMsg)
			log.Println(logMsg)
			skippedCount++
			skippedByNoRangeCount++
			continue
		}

		// 初始化统计结构（按年-月分组）
		if monthStatsMap[monthKey] == nil {
			monthStatsMap[monthKey] = make(map[string]map[string]map[string]*StatisticsItem)
		}
		if monthStatsMap[monthKey][email] == nil {
			monthStatsMap[monthKey][email] = make(map[string]map[string]*StatisticsItem)
		}
		if monthStatsMap[monthKey][email][transactionType] == nil {
			monthStatsMap[monthKey][email][transactionType] = make(map[string]*StatisticsItem)
		}

		// 检查金额是否在某个范围内
		// 注意：一条数据可能同时匹配多个范围（如0-10、0-30、0-无上限），需要统计到所有匹配的范围
		matchedRange := false
		for _, r := range ranges {
			// 检查最小值
			if r.Min != nil && amount < *r.Min {
				continue
			}
			// 检查最大值
			if r.Max != nil && amount > *r.Max {
				continue
			}

			// 金额在这个范围内，统计到该范围
			matchedRange = true

			// 生成范围键
			rangeKey := formatAmountRange(r)

			// 初始化统计项
			if monthStatsMap[monthKey][email][transactionType][rangeKey] == nil {
				monthStatsMap[monthKey][email][transactionType][rangeKey] = &StatisticsItem{
					Email:       email,
					Type:        transactionType,
					AmountRange: rangeKey,
					Count:       0,
					TotalAmount: 0,
				}
			}

			// 累加统计（注意：同一条数据会统计到多个范围）
			monthStatsMap[monthKey][email][transactionType][rangeKey].Count++
			monthStatsMap[monthKey][email][transactionType][rangeKey].TotalAmount += amount
			// 不break，继续检查其他范围
		}

		if !matchedRange {
			// 金额不在任何配置的范围内
			skippedCount++
			skippedByNoRangeMatchCount++
			continue
		}

		// 统计筛选后每个类型的条数
		typeAfterFilterCount[transactionType]++
		processedCount++
	}

	// 输出详细的筛选统计
	logMsg = "[INFO] 筛选统计详情:"
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 总记录数: %d", totalRows)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 因状态被排除: %d 条", skippedByStatusCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 因类型不在包含列表: %d 条", skippedByTypeCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 因金额解析失败: %d 条", skippedByAmountParseCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	if timeIndex != -1 {
		logMsg = fmt.Sprintf("[INFO]   - 因时间解析失败: %d 条", skippedByTimeParseCount)
		result.Logs = append(result.Logs, logMsg)
		log.Println(logMsg)
	}

	logMsg = fmt.Sprintf("[INFO]   - 因类型未配置金额范围: %d 条", skippedByNoRangeCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 因金额不在任何配置范围内: %d 条", skippedByNoRangeMatchCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 成功处理: %d 条", processedCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO]   - 总跳过: %d 条", skippedCount)
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	// 输出筛选后各类型的条数
	logMsg = "[INFO] 筛选后各类型记录数:"
	for _, t := range includeTypes {
		count := typeAfterFilterCount[t]
		logMsg += fmt.Sprintf(" %s=%d", t, count)
	}
	result.Logs = append(result.Logs, logMsg)
	log.Println(logMsg)

	// 如果选择了时间字段，按年-月分组返回结果
	if timeIndex != -1 {
		result.ResultsByMonth = make(map[string][]StatisticsItem)

		// 遍历所有年-月
		for monthKey := range monthStatsMap {
			monthResults := []StatisticsItem{}

			// 构建该年-月的结果列表
			for _, t := range includeTypes {
				ranges := amountRanges[t]

				// 如果没有选择邮箱字段，只统计总数（email为空字符串）
				if emailIndex == -1 {
					email := ""
					if monthStatsMap[monthKey][email] != nil && monthStatsMap[monthKey][email][t] != nil {
						for _, r := range ranges {
							rangeKey := formatAmountRange(r)
							if item, exists := monthStatsMap[monthKey][email][t][rangeKey]; exists {
								monthResults = append(monthResults, *item)
							} else {
								monthResults = append(monthResults, StatisticsItem{
									Type:        t,
									AmountRange: rangeKey,
									Count:       0,
									TotalAmount: 0,
								})
							}
						}
					} else {
						for _, r := range ranges {
							rangeKey := formatAmountRange(r)
							monthResults = append(monthResults, StatisticsItem{
								Type:        t,
								AmountRange: rangeKey,
								Count:       0,
								TotalAmount: 0,
							})
						}
					}
				} else {
					// 选择了邮箱字段，按邮箱分组统计
					for email := range monthStatsMap[monthKey] {
						if monthStatsMap[monthKey][email][t] == nil {
							continue
						}
						for _, r := range ranges {
							rangeKey := formatAmountRange(r)
							if item, exists := monthStatsMap[monthKey][email][t][rangeKey]; exists {
								monthResults = append(monthResults, *item)
							} else {
								monthResults = append(monthResults, StatisticsItem{
									Email:       email,
									Type:        t,
									AmountRange: rangeKey,
									Count:       0,
									TotalAmount: 0,
								})
							}
						}
					}
				}
			}

			result.ResultsByMonth[monthKey] = monthResults
		}

		logMsg = fmt.Sprintf("[INFO] 按年-月分组完成，共 %d 个月份的数据", len(result.ResultsByMonth))
		result.Logs = append(result.Logs, logMsg)
		log.Println(logMsg)
	} else {
		// 没有选择时间字段，按原来的逻辑返回结果
		// 构建结果列表
		for _, t := range includeTypes {
			ranges := amountRanges[t]

			// 如果没有选择邮箱字段，只统计总数（email为空字符串）
			if emailIndex == -1 {
				email := ""
				monthKey := "" // 没有选择时间字段时，monthKey为空字符串
				if monthStatsMap[monthKey] != nil && monthStatsMap[monthKey][email] != nil && monthStatsMap[monthKey][email][t] != nil {
					for _, r := range ranges {
						rangeKey := formatAmountRange(r)
						if item, exists := monthStatsMap[monthKey][email][t][rangeKey]; exists && item != nil {
							result.Results = append(result.Results, *item)
						} else {
							result.Results = append(result.Results, StatisticsItem{
								Type:        t,
								AmountRange: rangeKey,
								Count:       0,
								TotalAmount: 0,
							})
						}
					}
				} else {
					for _, r := range ranges {
						rangeKey := formatAmountRange(r)
						result.Results = append(result.Results, StatisticsItem{
							Type:        t,
							AmountRange: rangeKey,
							Count:       0,
							TotalAmount: 0,
						})
					}
				}
			} else {
				// 选择了邮箱字段，按邮箱分组统计
				monthKey := "" // 没有选择时间字段时，monthKey为空字符串
				for email := range monthStatsMap[monthKey] {
					if monthStatsMap[monthKey][email] == nil || monthStatsMap[monthKey][email][t] == nil {
						continue
					}
					for _, r := range ranges {
						rangeKey := formatAmountRange(r)
						if item, exists := monthStatsMap[monthKey][email][t][rangeKey]; exists && item != nil {
							result.Results = append(result.Results, *item)
						} else {
							result.Results = append(result.Results, StatisticsItem{
								Email:       email,
								Type:        t,
								AmountRange: rangeKey,
								Count:       0,
								TotalAmount: 0,
							})
						}
					}
				}
			}
		}
	}

	if len(result.Results) == 0 {
		errMsg := "[WARN] 没有匹配的统计结果，请检查过滤条件和金额范围配置"
		result.Logs = append(result.Logs, errMsg)
		log.Println(errMsg)
		result.Message = errMsg
		return result, nil
	}

	result.Message = fmt.Sprintf("统计完成！共生成 %d 条统计结果", len(result.Results))
	log.Println(result.Message)
	result.Logs = append(result.Logs, result.Message)

	return result, nil
}

// formatAmountRange 格式化金额范围为字符串
func formatAmountRange(r AmountRange) string {
	if r.Min == nil && r.Max == nil {
		return "全部"
	}
	if r.Min == nil {
		return fmt.Sprintf("≤%.2f", *r.Max)
	}
	if r.Max == nil {
		return fmt.Sprintf("≥%.2f", *r.Min)
	}
	return fmt.Sprintf("%.2f-%.2f", *r.Min, *r.Max)
}

// parseTimeForMonth 解析时间字符串并提取年-月
func parseTimeForMonth(timeStr string) (time.Time, error) {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return time.Time{}, fmt.Errorf("时间字符串为空")
	}

	// 尝试多种时间格式
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		"2006.01.02 15:04:05",
		"2006.01.02",
		"2006-1-2 15:04:05",
		"2006-1-2",
		"2006/1/2",
		"2006.1.2",
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间格式: %s", timeStr)
}

// ExportStatisticsResult 导出统计结果到文件
func ExportStatisticsResult(results []StatisticsItem, outputPath string) error {
	// 构建文件数据
	// 检查是否有邮箱字段
	hasEmail := false
	for _, item := range results {
		if item.Email != "" {
			hasEmail = true
			break
		}
	}

	headers := []string{}
	if hasEmail {
		headers = []string{"邮箱", "交易类型", "金额范围", "交易记录数", "总金额"}
	} else {
		headers = []string{"交易类型", "金额范围", "交易记录数", "总金额"}
	}
	rows := make([][]string, 0, len(results))

	for _, item := range results {
		row := []string{}
		if hasEmail {
			row = []string{
				item.Email,
				item.Type,
				item.AmountRange,
				strconv.Itoa(item.Count),
				fmt.Sprintf("%.2f", item.TotalAmount),
			}
		} else {
			row = []string{
				item.Type,
				item.AmountRange,
				strconv.Itoa(item.Count),
				fmt.Sprintf("%.2f", item.TotalAmount),
			}
		}
		rows = append(rows, row)
	}

	fileData := &common.FileData{
		Headers: headers,
		Rows:    rows,
	}

	// 根据文件扩展名选择保存方式
	ext := strings.ToLower(filepath.Ext(outputPath))
	if ext == ".xlsx" || ext == ".xls" {
		return common.SaveFileDataAsXlsx(fileData, outputPath)
	} else {
		return common.SaveFileDataAsCsv(fileData, outputPath)
	}
}
