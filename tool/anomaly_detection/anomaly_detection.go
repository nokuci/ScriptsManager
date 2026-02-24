package anomaly_detection

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"interlace-webhook-check/tool/common"
)

// Transaction 交易记录
type Transaction struct {
	Index              int
	Data               map[string]string
	TransactionTime    time.Time
	GroupKey           string // 分组键（卡号或类型）
	IsRapidTransaction bool
	GroupID            int
	TimeDiff           float64
}

// Config 配置
type Config struct {
	InputFile       string
	OutputFile      string
	GroupColumn     string // 分组列（卡号列或类型列）
	TimeColumn      string
	GroupByType     bool // 是否按类型分组（false表示按卡号分组）
	IntervalSeconds int
}

// ParseTime 解析时间字符串
func ParseTime(timeStr string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006/01/02 15:04:05", // 支持 2025/12/31 10:43:00 格式
		"2006/01/02 15:04",    // 支持 2025/12/31 10:43 格式（无秒）
		"2006/1/2 15:04:05",   // 支持 2025/12/2 2:02:00 格式（单数字月日时）
		"2006/1/2 15:04",      // 支持 2025/12/2 2:02 格式（单数字月日时，无秒）
		"2025-12-18T09:22:18.472Z",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间格式: %s", timeStr)
}

// DetectAnomalousTransactions 检测异常交易（根据分组列）
func DetectAnomalousTransactions(inputFile string, groupColumn string, timeColumn string, groupByType bool, intervalSeconds int, outputFile string) (string, error) {
	log.Printf("[INFO] 开始检测异常交易: inputFile=%s, groupColumn=%s, timeColumn=%s, groupByType=%v, intervalSeconds=%d",
		inputFile, groupColumn, timeColumn, groupByType, intervalSeconds)

	// 读取文件
	data, err := common.ReadFileData(inputFile)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	if len(data.Rows) == 0 {
		return "", fmt.Errorf("文件为空")
	}

	headers := data.Headers

	// 查找列索引
	groupColIdx := -1
	timeColIdx := -1

	for i, header := range headers {
		if header == groupColumn {
			groupColIdx = i
		}
		if header == timeColumn {
			timeColIdx = i
		}
	}

	if groupColIdx == -1 {
		return "", fmt.Errorf("未找到分组列: %s", groupColumn)
	}
	if timeColIdx == -1 {
		return "", fmt.Errorf("未找到时间列: %s", timeColumn)
	}

	log.Printf("[INFO] 解析交易数据...")

	// 解析交易数据
	transactions := make([]Transaction, 0, len(data.Rows))
	invalidTimeCount := 0
	headerCount := len(headers)

	for i, row := range data.Rows {
		// 确保行的列数与表头一致，不足的用空字符串填充
		normalizedRow := make([]string, headerCount)
		for j := 0; j < headerCount; j++ {
			if j < len(row) {
				normalizedRow[j] = row[j]
			} else {
				normalizedRow[j] = ""
			}
		}

		// 获取分组键和时间
		groupKey := ""
		timeStr := ""
		if groupColIdx < len(normalizedRow) {
			groupKey = normalizedRow[groupColIdx]
		}
		if timeColIdx < len(normalizedRow) {
			timeStr = normalizedRow[timeColIdx]
		}

		// 解析时间（如果解析失败，使用零值时间，但不跳过该行）
		transactionTime, err := ParseTime(timeStr)
		if err != nil {
			invalidTimeCount++
			transactionTime = time.Time{} // 使用零值时间
		}

		// 构建数据映射
		dataMap := make(map[string]string)
		for j, header := range headers {
			dataMap[header] = normalizedRow[j]
		}

		transactions = append(transactions, Transaction{
			Index:           i,
			Data:            dataMap,
			TransactionTime: transactionTime,
			GroupKey:        groupKey,
		})
	}

	log.Printf("[INFO] 解析完成，无效时间数据: %d 条记录", invalidTimeCount)
	log.Printf("[INFO] 按 %s 分组并按时间排序...", groupColumn)

	// 按分组键分组
	groups := make(map[string][]*Transaction)
	for i := range transactions {
		groupKey := transactions[i].GroupKey
		groups[groupKey] = append(groups[groupKey], &transactions[i])
	}

	// 对每组按时间排序（零值时间排到最后）
	for _, group := range groups {
		sort.Slice(group, func(i, j int) bool {
			ti := group[i].TransactionTime
			tj := group[j].TransactionTime
			// 如果两个都是零值，保持原顺序
			if ti.IsZero() && tj.IsZero() {
				return false
			}
			// 零值时间排到最后
			if ti.IsZero() {
				return false
			}
			if tj.IsZero() {
				return true
			}
			return ti.Before(tj)
		})
	}

	log.Printf("[INFO] 标识快速交易...")

	// 标识快速交易
	intervalSecondsFloat := float64(intervalSeconds)
	processedGroups := 0
	totalGroups := len(groups)

	for _, group := range groups {
		processedGroups++
		if processedGroups%100 == 0 {
			log.Printf("[INFO] 处理中... (%d/%d 组)", processedGroups, totalGroups)
		}

		// 遍历每笔交易，检查前后间隔
		for i := 0; i < len(group); i++ {
			txn := group[i]

			// 跳过时间无效的交易（零值时间）
			if txn.TransactionTime.IsZero() {
				continue
			}

			isRapid := false
			var timeDiff float64

			// 检查与前一笔订单的间隔
			if i > 0 {
				prevTxn := group[i-1]
				// 只检查有效时间的交易
				if !prevTxn.TransactionTime.IsZero() {
					timeDiff = txn.TransactionTime.Sub(prevTxn.TransactionTime).Seconds()
					// 如果与前一笔的间隔在阈值内，标记为快速交易
					if timeDiff <= intervalSecondsFloat {
						isRapid = true
					}
				}
			}

			// 检查与后一笔订单的间隔
			if i < len(group)-1 {
				nextTxn := group[i+1]
				// 只检查有效时间的交易
				if !nextTxn.TransactionTime.IsZero() {
					diff := nextTxn.TransactionTime.Sub(txn.TransactionTime).Seconds()
					// 如果与后一笔的间隔在阈值内，也标记为快速交易
					if diff <= intervalSecondsFloat {
						isRapid = true
					}
				}
			}

			if isRapid {
				txn.IsRapidTransaction = true
				// TimeDiffFromPrevious 始终记录与前一笔的间隔
				txn.TimeDiff = timeDiff
			}
		}
	}

	// 对快速交易进行分组（连续的快速交易归为一组）
	groupID := 0
	for _, group := range groups {
		currentGroup := make([]*Transaction, 0)
		for _, txn := range group {
			if txn.IsRapidTransaction {
				// 检查是否应该开始新组
				if len(currentGroup) == 0 {
					groupID++
				} else {
					// 检查与组内最后一个交易的间隔
					lastTxn := currentGroup[len(currentGroup)-1]
					diff := txn.TransactionTime.Sub(lastTxn.TransactionTime).Seconds()
					if diff > intervalSecondsFloat {
						// 间隔超过阈值，开始新组
						groupID++
						currentGroup = make([]*Transaction, 0)
					}
				}
				currentGroup = append(currentGroup, txn)
				txn.GroupID = groupID
			} else {
				// 遇到非快速交易，清空当前组（但不影响后续分组）
				if len(currentGroup) > 0 {
					currentGroup = make([]*Transaction, 0)
				}
			}
		}
	}

	log.Printf("[INFO] 生成结果...")

	// 构建结果
	resultHeaders := make([]string, len(headers))
	copy(resultHeaders, headers)
	resultHeaders = append(resultHeaders, "IsRapidTransaction", "RapidTransactionGroup", "TimeDiffFromPrevious")

	resultRows := make([][]string, 0, len(data.Rows))
	headerCount = len(headers)

	// 添加数据行
	for i, row := range data.Rows {
		// 确保行的列数与表头一致，不足的用空字符串填充
		newRow := make([]string, headerCount)
		for j := 0; j < headerCount; j++ {
			if j < len(row) {
				newRow[j] = row[j]
			} else {
				newRow[j] = ""
			}
		}

		// 查找对应的交易记录（通过索引匹配）
		var txn *Transaction
		if i < len(transactions) {
			txn = &transactions[i]
		}

		// 添加新列
		if txn != nil {
			newRow = append(newRow,
				strconv.FormatBool(txn.IsRapidTransaction),
				strconv.Itoa(txn.GroupID),
				fmt.Sprintf("%.2f", txn.TimeDiff),
			)
		} else {
			// 如果找不到对应的交易记录（理论上不应该发生），使用默认值
			newRow = append(newRow, "false", "0", "0.00")
		}

		resultRows = append(resultRows, newRow)
	}

	// 统计结果
	rapidCount := 0
	for _, txn := range transactions {
		if txn.IsRapidTransaction {
			rapidCount++
		}
	}

	log.Printf("[INFO] 处理完成! 总交易数: %d, 快速交易数: %d, 快速交易组数: %d",
		len(transactions), rapidCount, groupID)

	// 创建结果 FileData
	resultData := &common.FileData{
		Headers: resultHeaders,
		Rows:    resultRows,
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 根据文件扩展名选择保存方式
	ext := filepath.Ext(outputFile)
	if ext == ".xlsx" || ext == ".xls" {
		if err := common.SaveFileDataAsXlsx(resultData, outputFile); err != nil {
			return "", fmt.Errorf("保存文件失败: %v", err)
		}
	} else {
		if err := common.SaveFileDataAsCsv(resultData, outputFile); err != nil {
			return "", fmt.Errorf("保存文件失败: %v", err)
		}
	}

	return fmt.Sprintf("处理完成！总交易数: %d, 快速交易数: %d, 快速交易组数: %d",
		len(transactions), rapidCount, groupID), nil
}
