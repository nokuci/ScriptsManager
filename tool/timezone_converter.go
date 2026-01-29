package tool

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ConvertTimezone 将文件中的时间列从源时区转换为目标时区
func ConvertTimezone(inputFile, timeColumn, sourceTimezone, targetTimezone, outputPath string) (string, error) {
	// 读取文件数据
	data, err := ReadFileData(inputFile)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	// 查找时间列的索引
	timeColumnIndex := -1
	for i, header := range data.Headers {
		if header == timeColumn {
			timeColumnIndex = i
			break
		}
	}
	if timeColumnIndex == -1 {
		return "", fmt.Errorf("未找到时间列: %s", timeColumn)
	}

	// 加载时区
	sourceLoc, err := time.LoadLocation(sourceTimezone)
	if err != nil {
		return "", fmt.Errorf("加载源时区失败: %v", err)
	}

	targetLoc, err := time.LoadLocation(targetTimezone)
	if err != nil {
		return "", fmt.Errorf("加载目标时区失败: %v", err)
	}

	// 统计信息
	convertedCount := 0
	failedCount := 0
	convertedTimes := make([]string, len(data.Rows))

	// 转换时间列
	for i, row := range data.Rows {
		if timeColumnIndex >= len(row) {
			convertedTimes[i] = ""
			failedCount++
			continue
		}

		timeStr := strings.TrimSpace(row[timeColumnIndex])
		if timeStr == "" {
			convertedTimes[i] = ""
			failedCount++
			continue
		}

		// 解析时间字符串
		parsedTime, err := parseTimeString(timeStr, sourceLoc)
		if err != nil {
			convertedTimes[i] = ""
			failedCount++
			continue
		}

		// 转换时区
		convertedTime := parsedTime.In(targetLoc)
		// 格式化为标准格式：YYYY-MM-DD HH:MM:SS
		convertedTimes[i] = convertedTime.Format("2006-01-02 15:04:05")
		convertedCount++
	}

	// 创建新列名
	newColumnName := fmt.Sprintf("%s_%s", timeColumn, getTimezoneDisplayName(targetTimezone))

	// 在原始时间列之前插入新列
	newHeaders := make([]string, 0, len(data.Headers)+1)
	newHeaders = append(newHeaders, data.Headers[:timeColumnIndex]...)
	newHeaders = append(newHeaders, newColumnName)
	newHeaders = append(newHeaders, data.Headers[timeColumnIndex:]...)

	// 创建新的数据行
	newRows := make([][]string, len(data.Rows))
	for i, row := range data.Rows {
		newRow := make([]string, 0, len(row)+1)
		newRow = append(newRow, row[:timeColumnIndex]...)
		newRow = append(newRow, convertedTimes[i])
		newRow = append(newRow, row[timeColumnIndex:]...)
		newRows[i] = newRow
	}

	// 创建新的FileData
	newData := &FileData{
		Headers: newHeaders,
		Rows:    newRows,
	}

	// 保存文件
	ext := strings.ToLower(filepath.Ext(outputPath))
	switch ext {
	case ".csv":
		if err := SaveFileDataAsCsv(newData, outputPath); err != nil {
			return "", fmt.Errorf("保存CSV文件失败: %v", err)
		}
	case ".xlsx":
		if err := SaveFileDataAsXlsx(newData, outputPath); err != nil {
			return "", fmt.Errorf("保存XLSX文件失败: %v", err)
		}
	default:
		// 默认保存为CSV
		if err := SaveFileDataAsCsv(newData, outputPath); err != nil {
			return "", fmt.Errorf("保存文件失败: %v", err)
		}
	}

	// 返回统计信息
	successRate := float64(convertedCount) / float64(convertedCount+failedCount) * 100
	return fmt.Sprintf(
		"时区转换成功！\n文件已保存到: %s\n成功转换: %d 行\n转换失败: %d 行\n成功率: %.2f%%\n源时区: %s\n目标时区: %s",
		outputPath, convertedCount, failedCount, successRate, sourceTimezone, targetTimezone,
	), nil
}

// parseTimeString 解析时间字符串，支持多种格式
func parseTimeString(timeStr string, defaultLoc *time.Location) (time.Time, error) {
	timeStr = strings.TrimSpace(timeStr)

	// 尝试多种时间格式
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05.000000",
		"2006-01-02 15:04:05.000000+00:00",
		"2006-01-02 15:04:05.000000-00:00",
		"2006-01-02 15:04:05+00:00",
		"2006-01-02 15:04:05-00:00",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006/01/02",
	}

	// 处理Z后缀
	if strings.HasSuffix(timeStr, "Z") {
		timeStr = strings.TrimSuffix(timeStr, "Z") + "+00:00"
	}

	// 处理空格+T格式
	if strings.Contains(timeStr, " ") && !strings.Contains(timeStr, "T") {
		// 检查是否有时区信息
		if strings.Contains(timeStr, "+") || strings.Contains(timeStr, "-") {
			// 将空格替换为T
			timeStr = strings.Replace(timeStr, " ", "T", 1)
		}
	}

	// 尝试解析
	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			// 如果没有时区信息，使用默认时区
			if t.Location() == time.UTC && defaultLoc != nil {
				// 检查是否真的没有时区信息
				if !strings.Contains(timeStr, "+") && !strings.Contains(timeStr, "-") && !strings.HasSuffix(timeStr, "Z") {
					t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), defaultLoc)
				}
			}
			return t, nil
		}
	}

	// 如果所有格式都失败，尝试使用默认时区解析
	if defaultLoc != nil {
		for _, format := range formats {
			if t, err := time.ParseInLocation(format, timeStr, defaultLoc); err == nil {
				return t, nil
			}
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间格式: %s", timeStr)
}

// getTimezoneDisplayName 获取时区的显示名称
func getTimezoneDisplayName(timezone string) string {
	timezoneMap := map[string]string{
		"UTC":                 "UTC",
		"Asia/Shanghai":       "北京时间",
		"Asia/Bangkok":        "曼谷时间",
		"America/New_York":    "纽约时间",
		"America/Los_Angeles": "洛杉矶时间",
		"Europe/London":       "伦敦时间",
		"Europe/Paris":        "巴黎时间",
		"Asia/Tokyo":          "东京时间",
		"Asia/Seoul":          "首尔时间",
		"Australia/Sydney":    "悉尼时间",
	}

	if displayName, ok := timezoneMap[timezone]; ok {
		return displayName
	}
	return timezone
}

// SaveFileDataAsXlsx 将FileData保存为XLSX文件
func SaveFileDataAsXlsx(data *FileData, xlsxPath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// 写入表头
	for i, header := range data.Headers {
		col := getExcelColumnName(i)
		cell := fmt.Sprintf("%s1", col)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("写入表头失败: %v", err)
		}
	}

	// 写入数据行
	for rowIdx, row := range data.Rows {
		for colIdx, value := range row {
			col := getExcelColumnName(colIdx)
			cell := fmt.Sprintf("%s%d", col, rowIdx+2)
			if err := f.SetCellValue(sheetName, cell, value); err != nil {
				return fmt.Errorf("写入数据失败: %v", err)
			}
		}
	}

	if err := f.SaveAs(xlsxPath); err != nil {
		return fmt.Errorf("保存文件失败: %v", err)
	}

	return nil
}

// getExcelColumnName 获取Excel列名（A-Z, AA-ZZ等）
func getExcelColumnName(colIndex int) string {
	result := ""
	colIndex++ // Excel列从1开始
	for colIndex > 0 {
		colIndex--
		result = string(rune('A'+colIndex%26)) + result
		colIndex /= 26
	}
	return result
}
