package tool

import (
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"interlace-webhook-check/tool/common"
)

// CalculateExchangeRateResult 汇率计算结果
type CalculateExchangeRateResult struct {
	Message string   `json:"message"`
	Logs    []string `json:"logs"`
}

// CalculateExchangeRate 计算汇率
// transactionFile: 交易文件路径
// rateFile: 汇率文件路径
// transactionAmountField: 交易金额字段名
// transactionCurrencyField: 交易货币字段名
// transactionTimeField: 交易时间字段名
// billAmountField: 账单金额字段名
// rateDateColumn: 汇率文件中的日期列名
// outputPath: 输出文件路径
func CalculateExchangeRate(
	transactionFile, rateFile string,
	transactionAmountField, transactionCurrencyField, transactionTimeField, billAmountField string,
	rateDateColumn, outputPath string,
) (*CalculateExchangeRateResult, error) {
	var logs []string

	logMsg := "[INFO] 开始汇率计算..."
	logs = append(logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 交易文件: %s", transactionFile)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 汇率文件: %s", rateFile)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	// 读取汇率文件
	logMsg = "[INFO] 正在读取汇率文件..."
	logs = append(logs, logMsg)
	log.Println(logMsg)

	rateMap, err := loadExchangeRates(rateFile, rateDateColumn, &logs)
	if err != nil {
		logMsg = fmt.Sprintf("[ERROR] 读取汇率文件失败: %v", err)
		logs = append(logs, logMsg)
		log.Println(logMsg)
		return &CalculateExchangeRateResult{Message: "", Logs: logs}, fmt.Errorf("读取汇率文件失败: %v", err)
	}

	logMsg = fmt.Sprintf("[INFO] 成功加载 %d 天的汇率数据", len(rateMap))
	logs = append(logs, logMsg)
	log.Println(logMsg)

	// 显示汇率文件中的币种
	if len(rateMap) > 0 {
		for date, currencies := range rateMap {
			if len(currencies) > 0 {
				var currencyList []string
				for currency := range currencies {
					currencyList = append(currencyList, currency)
				}
				logs = append(logs, fmt.Sprintf("[INFO] %s 的可用币种: %v", date.Format("2006-01-02"), currencyList))
				break // 只显示第一天的币种
			}
		}
	}

	// 读取交易文件
	logMsg = "[INFO] 正在读取交易文件..."
	logs = append(logs, logMsg)
	log.Println(logMsg)

	transactions, headers, err := loadTransactionsForExchangeRate(
		transactionFile,
		transactionCurrencyField, // 交易货币字段
		transactionAmountField,   // 交易金额字段
		transactionTimeField,
		billAmountField,
		&logs,
	)
	if err != nil {
		logMsg = fmt.Sprintf("[ERROR] 读取交易文件失败: %v", err)
		logs = append(logs, logMsg)
		log.Println(logMsg)
		return &CalculateExchangeRateResult{Message: "", Logs: logs}, fmt.Errorf("读取交易文件失败: %v", err)
	}

	logMsg = fmt.Sprintf("[INFO] 成功加载 %d 条交易记录", len(transactions))
	logs = append(logs, logMsg)
	log.Println(logMsg)

	// 处理交易记录
	logMsg = "[INFO] 开始处理交易记录..."
	logs = append(logs, logMsg)
	log.Println(logMsg)

	processedCount := 0
	failedCount := 0
	var failedReasons []string

	for i := range transactions {
		tx := &transactions[i]

		// 解析交易时间
		txDate, err := parseTransactionTime(tx.TransactionTime)
		if err != nil {
			failedCount++
			if i < 5 { // 只记录前5个失败案例
				failedReasons = append(failedReasons, fmt.Sprintf("第%d行: 无法解析交易时间 '%s' - %v", i+2, tx.TransactionTime, err))
			}
			continue
		}

		// 查找对应日期的汇率
		rate, found := findExchangeRate(rateMap, txDate, tx.TransactionCurrency)
		if !found {
			failedCount++
			if i < 5 { // 只记录前5个失败案例
				failedReasons = append(failedReasons, fmt.Sprintf("第%d行: 未找到 %s 在 %s 的汇率", i+2, tx.TransactionCurrency, txDate.Format("2006-01-02")))
			}
			continue
		}

		// 计算实汇金额和差额
		tx.ActualAmount = tx.TransactionAmount * rate
		tx.Difference = tx.BillAmount - tx.ActualAmount
		processedCount++

		if processedCount <= 3 { // 显示前3个成功案例
			logs = append(logs, fmt.Sprintf("[INFO] 第%d行处理成功: 金额=%s %s, 时间=%s, 汇率=%.6f, 实汇金额=%.6f, 汇率差=%.6f",
				i+2, fmt.Sprintf("%.2f", tx.TransactionAmount), tx.TransactionCurrency, tx.TransactionTime, rate, tx.ActualAmount, tx.Difference))
		}
	}

	// 记录失败原因
	if len(failedReasons) > 0 {
		logMsg = "[WARN] 处理失败案例（前5个）:"
		logs = append(logs, logMsg)
		log.Println(logMsg)
		for _, reason := range failedReasons {
			logs = append(logs, fmt.Sprintf("[WARN]   %s", reason))
			log.Println(fmt.Sprintf("[WARN]   %s", reason))
		}
	}

	logMsg = fmt.Sprintf("[INFO] 处理完成: 成功=%d, 失败=%d", processedCount, failedCount)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	// 创建新的表头（添加实汇金额和差额列）
	newHeaders := make([]string, len(headers))
	copy(newHeaders, headers)
	newHeaders = append(newHeaders, "实汇金额", "汇率差")

	// 创建新的数据行
	newRows := make([][]string, len(transactions))
	for i, tx := range transactions {
		row := make([]string, len(tx.OriginalRow))
		copy(row, tx.OriginalRow)
		// 添加实汇金额和汇率差
		row = append(row,
			fmt.Sprintf("%.6f", tx.ActualAmount),
			fmt.Sprintf("%.6f", tx.Difference),
		)
		newRows[i] = row
	}

	// 创建新的FileData
	newData := &common.FileData{
		Headers: newHeaders,
		Rows:    newRows,
	}

	// 保存文件
	logMsg = fmt.Sprintf("[INFO] 正在保存结果文件到: %s", outputPath)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	ext := strings.ToLower(filepath.Ext(outputPath))
	switch ext {
	case ".csv":
		if err := common.SaveFileDataAsCsv(newData, outputPath); err != nil {
			logMsg = fmt.Sprintf("[ERROR] 保存CSV文件失败: %v", err)
			logs = append(logs, logMsg)
			log.Println(logMsg)
			return &CalculateExchangeRateResult{Message: "", Logs: logs}, fmt.Errorf("保存CSV文件失败: %v", err)
		}
	case ".xlsx":
		if err := common.SaveFileDataAsXlsx(newData, outputPath); err != nil {
			logMsg = fmt.Sprintf("[ERROR] 保存XLSX文件失败: %v", err)
			logs = append(logs, logMsg)
			log.Println(logMsg)
			return &CalculateExchangeRateResult{Message: "", Logs: logs}, fmt.Errorf("保存XLSX文件失败: %v", err)
		}
	default:
		// 默认保存为CSV
		if err := common.SaveFileDataAsCsv(newData, outputPath); err != nil {
			logMsg = fmt.Sprintf("[ERROR] 保存文件失败: %v", err)
			logs = append(logs, logMsg)
			log.Println(logMsg)
			return &CalculateExchangeRateResult{Message: "", Logs: logs}, fmt.Errorf("保存文件失败: %v", err)
		}
	}

	logMsg = fmt.Sprintf("[INFO] 文件已保存到: %s", outputPath)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	successRate := float64(processedCount) / float64(processedCount+failedCount) * 100
	logMsg = fmt.Sprintf("[INFO] 处理完成！成功: %d 条, 失败: %d 条, 成功率: %.2f%%",
		processedCount, failedCount, successRate)
	logs = append(logs, logMsg)
	log.Println(logMsg)

	// 返回统计信息
	message := fmt.Sprintf(
		"汇率计算完成！\n文件已保存到: %s\n成功处理: %d 条记录\n处理失败: %d 条记录\n成功率: %.2f%%",
		outputPath,
		processedCount,
		failedCount,
		float64(processedCount)/float64(processedCount+failedCount)*100,
	)

	return &CalculateExchangeRateResult{Message: message, Logs: logs}, nil
}

// ExchangeRateTransaction 交易记录
type ExchangeRateTransaction struct {
	TransactionCurrency string
	TransactionAmount   float64
	TransactionTime     string
	BillAmount          float64
	ActualAmount        float64  // 实汇金额
	Difference          float64  // 汇率差
	OriginalRow         []string // 原始行数据
}

// ExchangeRateMap 汇率映射: 日期 -> 币种 -> 汇率
type ExchangeRateMap map[time.Time]map[string]float64

// loadExchangeRates 加载汇率文件
func loadExchangeRates(filename, dateColumn string, logs *[]string) (ExchangeRateMap, error) {
	// 读取文件数据
	logMsg := fmt.Sprintf("[INFO] 正在读取文件: %s", filename)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	data, err := common.ReadFileData(filename)
	if err != nil {
		logMsg = fmt.Sprintf("[ERROR] 读取文件失败: %v", err)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, err
	}

	logMsg = fmt.Sprintf("[INFO] 汇率文件表头: %v", data.Headers)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 汇率文件数据行数: %d", len(data.Rows))
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	rateMap := make(ExchangeRateMap)

	// 查找日期列索引
	dateColIndex := -1
	currencyCols := make(map[int]string) // 列索引 -> 币种名

	for i, header := range data.Headers {
		if header == dateColumn {
			dateColIndex = i
		} else if i != dateColIndex {
			// 其他列都视为币种列
			currencyCols[i] = header
		}
	}

	if dateColIndex == -1 {
		logMsg := fmt.Sprintf("[ERROR] 未找到日期列 '%s'，可用列: %v", dateColumn, data.Headers)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, fmt.Errorf("未找到日期列 '%s'", dateColumn)
	}

	logMsg = fmt.Sprintf("[INFO] 找到日期列 '%s' (索引: %d)", dateColumn, dateColIndex)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 找到 %d 个币种列: %v", len(currencyCols), getMapValues(currencyCols))
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	// 解析数据行
	parsedCount := 0
	for rowIdx, row := range data.Rows {
		if len(row) <= dateColIndex {
			if rowIdx < 3 {
				*logs = append(*logs, fmt.Sprintf("[WARN] 第%d行数据不完整，跳过", rowIdx+2))
			}
			continue
		}

		// 解析日期
		dateStr := strings.TrimSpace(row[dateColIndex])
		if dateStr == "" {
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行日期为空", rowIdx+2)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}

		date, err := parseDate(dateStr)
		if err != nil {
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行日期解析失败: '%s' - %v", rowIdx+2, dateStr, err)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}

		// 解析各币种汇率
		currencies := make(map[string]float64)
		for colIdx, currency := range currencyCols {
			if colIdx < len(row) {
				rateStr := strings.TrimSpace(row[colIdx])
				if rateStr != "" {
					rate, err := strconv.ParseFloat(rateStr, 64)
					if err == nil {
						currencies[currency] = rate
					} else if rowIdx < 3 {
						*logs = append(*logs, fmt.Sprintf("[WARN] 第%d行币种 '%s' 汇率解析失败: '%s'", rowIdx+2, currency, rateStr))
					}
				}
			}
		}

		if len(currencies) > 0 {
			rateMap[date] = currencies
			parsedCount++
			if parsedCount <= 3 {
				*logs = append(*logs, fmt.Sprintf("[INFO] 解析第%d行: 日期=%s, 币种数=%d", rowIdx+2, date.Format("2006-01-02"), len(currencies)))
			}
		}
	}

	logMsg = fmt.Sprintf("[INFO] 成功解析 %d 天的汇率数据", parsedCount)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	return rateMap, nil
}

// getMapValues 获取map的所有值
func getMapValues(m map[int]string) []string {
	values := make([]string, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// loadTransactionsForExchangeRate 加载交易文件
func loadTransactionsForExchangeRate(
	filename string,
	currencyField, amountField, timeField, billAmountField string,
	logs *[]string,
) ([]ExchangeRateTransaction, []string, error) {
	// 读取文件数据
	logMsg := fmt.Sprintf("[INFO] 正在读取交易文件: %s", filename)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	data, err := common.ReadFileData(filename)
	if err != nil {
		logMsg = fmt.Sprintf("[ERROR] 读取交易文件失败: %v", err)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, nil, err
	}

	logMsg = fmt.Sprintf("[INFO] 交易文件表头: %v", data.Headers)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	logMsg = fmt.Sprintf("[INFO] 交易文件数据行数: %d", len(data.Rows))
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	// 查找字段索引
	currencyIdx := -1
	amountIdx := -1
	timeIdx := -1
	billAmountIdx := -1

	for i, header := range data.Headers {
		switch header {
		case currencyField:
			currencyIdx = i
		case amountField:
			amountIdx = i
		case timeField:
			timeIdx = i
		case billAmountField:
			billAmountIdx = i
		}
	}

	if currencyIdx == -1 {
		logMsg := fmt.Sprintf("[ERROR] 未找到交易货币字段 '%s'，可用列: %v", currencyField, data.Headers)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, nil, fmt.Errorf("未找到交易货币字段 '%s'", currencyField)
	}
	if amountIdx == -1 {
		logMsg := fmt.Sprintf("[ERROR] 未找到交易金额字段 '%s'，可用列: %v", amountField, data.Headers)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, nil, fmt.Errorf("未找到交易金额字段 '%s'", amountField)
	}
	if timeIdx == -1 {
		logMsg := fmt.Sprintf("[ERROR] 未找到交易时间字段 '%s'，可用列: %v", timeField, data.Headers)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, nil, fmt.Errorf("未找到交易时间字段 '%s'", timeField)
	}
	if billAmountIdx == -1 {
		logMsg := fmt.Sprintf("[ERROR] 未找到账单金额字段 '%s'，可用列: %v", billAmountField, data.Headers)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)
		return nil, nil, fmt.Errorf("未找到账单金额字段 '%s'", billAmountField)
	}

	logMsg = fmt.Sprintf("[INFO] 字段映射: 交易货币=%s(索引%d), 交易金额=%s(索引%d), 交易时间=%s(索引%d), 账单金额=%s(索引%d)",
		currencyField, currencyIdx, amountField, amountIdx, timeField, timeIdx, billAmountField, billAmountIdx)
	*logs = append(*logs, logMsg)
	log.Println(logMsg)

	// 解析数据行
	var transactions []ExchangeRateTransaction
	skippedCount := 0
	amountParseFailCount := 0
	billAmountParseFailCount := 0

	for rowIdx, row := range data.Rows {
		if len(row) <= max(currencyIdx, amountIdx, timeIdx, billAmountIdx) {
			skippedCount++
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行数据不完整，跳过", rowIdx+2)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}

		tx := ExchangeRateTransaction{
			TransactionCurrency: strings.TrimSpace(row[currencyIdx]),
			TransactionTime:     strings.TrimSpace(row[timeIdx]),
			OriginalRow:         row,
		}

		// 解析交易金额
		amountStr := strings.TrimSpace(row[amountIdx])
		if amountStr == "" {
			skippedCount++
			amountParseFailCount++
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行交易金额为空 (字段: %s, 索引: %d)", rowIdx+2, data.Headers[amountIdx], amountIdx)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}

		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			skippedCount++
			amountParseFailCount++
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行交易金额解析失败: '%s' (字段: %s, 索引: %d) - %v", rowIdx+2, amountStr, data.Headers[amountIdx], amountIdx, err)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}
		tx.TransactionAmount = amount

		// 解析账单金额
		billAmountStr := strings.TrimSpace(row[billAmountIdx])
		if billAmountStr == "" {
			skippedCount++
			billAmountParseFailCount++
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行账单金额为空 (字段: %s, 索引: %d)", rowIdx+2, data.Headers[billAmountIdx], billAmountIdx)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}

		billAmount, err := strconv.ParseFloat(billAmountStr, 64)
		if err != nil {
			skippedCount++
			billAmountParseFailCount++
			if rowIdx < 3 {
				logMsg := fmt.Sprintf("[WARN] 第%d行账单金额解析失败: '%s' (字段: %s, 索引: %d) - %v", rowIdx+2, billAmountStr, data.Headers[billAmountIdx], billAmountIdx, err)
				*logs = append(*logs, logMsg)
				log.Println(logMsg)
			}
			continue
		}
		tx.BillAmount = billAmount

		transactions = append(transactions, tx)
	}

	// 输出详细的统计信息
	if skippedCount > 0 {
		logMsg := fmt.Sprintf("[WARN] 跳过了 %d 行无效数据 (交易金额解析失败: %d, 账单金额解析失败: %d)", skippedCount, amountParseFailCount, billAmountParseFailCount)
		*logs = append(*logs, logMsg)
		log.Println(logMsg)

		// 如果所有数据都被跳过，给出提示
		if len(transactions) == 0 && len(data.Rows) > 0 {
			logMsg = fmt.Sprintf("[ERROR] 所有数据行都被跳过！请检查字段映射是否正确。")
			logMsg += fmt.Sprintf("\n提示: 交易金额字段应该是数字类型，交易货币字段应该是币种代码（如PHP, TWD等）")
			*logs = append(*logs, logMsg)
			log.Println(logMsg)
		}
	}

	return transactions, data.Headers, nil
}

// parseTransactionTime 解析交易时间
func parseTransactionTime(timeStr string) (time.Time, error) {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return time.Time{}, fmt.Errorf("时间字符串为空")
	}

	// 尝试多种时间格式
	formats := []string{
		time.RFC3339Nano, // 2025-12-01T11:31:41.257Z
		time.RFC3339,     // 2025-12-01T11:31:41Z
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
	}

	for _, format := range formats {
		t, err := time.Parse(format, timeStr)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间格式: %s", timeStr)
}

// parseDate 解析多种日期格式
func parseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return time.Time{}, fmt.Errorf("日期字符串为空")
	}

	// 优先处理类似 "01-01-26" 这种短日期格式（两位年）
	// 约定为 MM-DD-YY（常见于 Excel/英文环境），其中 YY 表示 2000+YY 的年份
	// 示例: 01-07-26 -> 2026-01-07
	if len(dateStr) == 8 && strings.Count(dateStr, "-") == 2 {
		var mm, dd, yy int
		// 按 MM-DD-YY 解析
		if n, err := fmt.Sscanf(dateStr, "%02d-%02d-%02d", &mm, &dd, &yy); err == nil && n == 3 {
			// 简单校验月份/日期范围
			if mm >= 1 && mm <= 12 && dd >= 1 && dd <= 31 {
				year := 2000 + yy
				return time.Date(year, time.Month(mm), dd, 0, 0, 0, 0, time.UTC), nil
			}
		}
	}

	// 尝试多种日期格式
	formats := []string{
		// 中文格式
		"2006 年 1 月 2 日",
		"2006年1月2日",
		"2006 年 01 月 02 日",
		"2006年01月02日",
		// 标准格式（带前导零）
		"2006-01-02",
		"2006/01/02",
		"2006.01.02",
		// 标准格式（不带前导零）
		"2006-1-2",
		"2006/1/2",
		"2006.1.2",
		// 带时间的格式（只取日期部分，带前导零）
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		// 带时间的格式（不带前导零）
		"2006-1-2 15:4:5",
		"2006/1/2 15:4:5",
		"2006-1-2T15:4:5",
		"2006-1-2T15:4:5Z",
	}

	// 先尝试使用标准格式解析
	for _, format := range formats {
		t, err := time.Parse(format, dateStr)
		if err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}

	// 如果标准格式都失败，尝试使用Sscanf解析中文格式
	var year, month, day int
	n, err := fmt.Sscanf(dateStr, "%d 年 %d 月 %d 日", &year, &month, &day)
	if err == nil && n == 3 {
		return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
	}

	// 尝试不带空格的中文格式
	n, err = fmt.Sscanf(dateStr, "%d年%d月%d日", &year, &month, &day)
	if err == nil && n == 3 {
		return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
	}

	return time.Time{}, fmt.Errorf("无法解析日期格式: %s", dateStr)
}

// findExchangeRate 查找汇率
func findExchangeRate(rateMap ExchangeRateMap, date time.Time, currency string) (float64, bool) {
	// 只使用日期部分，忽略时间
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	currencies, found := rateMap[dateOnly]
	if !found {
		return 0, false
	}

	rate, found := currencies[currency]
	return rate, found
}

// max 返回多个整数中的最大值
func max(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}
	m := nums[0]
	for _, n := range nums[1:] {
		if n > m {
			m = n
		}
	}
	return m
}
