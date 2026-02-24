package file_converter

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"interlace-webhook-check/tool/common"
)

// ConvertCsvToXlsx 将CSV文件转换为XLSX文件
// 如果数据超过100万行，会自动分成多个工作表保存
func ConvertCsvToXlsx(csvPath, xlsxPath string) error {
	log.Printf("[INFO] CSV转XLSX开始: csv=%s, xlsx=%s", csvPath, xlsxPath)

	// 读取CSV文件
	data, err := common.ReadFileData(csvPath)
	if err != nil {
		return fmt.Errorf("读取CSV文件失败: %v", err)
	}
	log.Printf("[INFO] CSV读取成功: headers=%d, rows=%d", len(data.Headers), len(data.Rows))

	// Excel单工作表最大行数限制（Excel 2007+: 1,048,576行，这里设置为100万行）
	const maxRowsPerSheet = 1000000
	totalRows := len(data.Rows)

	// 创建Excel文件
	f := excelize.NewFile()
	defer f.Close()

	// 如果数据量小于等于100万行，使用单个工作表
	if totalRows <= maxRowsPerSheet {
		sheetName := "Sheet1"
		log.Printf("[INFO] 数据量 %d 行，使用单个工作表", totalRows)

		// 写入表头
		for i, header := range data.Headers {
			col := common.GetExcelColumnName(i)
			cell := fmt.Sprintf("%s1", col)
			if err := f.SetCellValue(sheetName, cell, header); err != nil {
				return fmt.Errorf("写入表头失败: %v", err)
			}
		}

		// 写入数据行
		for rowIdx, row := range data.Rows {
			for colIdx, value := range row {
				col := common.GetExcelColumnName(colIdx)
				cell := fmt.Sprintf("%s%d", col, rowIdx+2)
				if err := f.SetCellValue(sheetName, cell, value); err != nil {
					return fmt.Errorf("写入数据失败: %v", err)
				}
			}
		}
	} else {
		// 数据量超过100万行，分成多个工作表
		sheetCount := (totalRows + maxRowsPerSheet - 1) / maxRowsPerSheet // 向上取整
		log.Printf("[INFO] 数据量 %d 行，超过限制，将分成 %d 个工作表（每个最多 %d 行）", totalRows, sheetCount, maxRowsPerSheet)

		// 删除默认的Sheet1
		if err := f.DeleteSheet("Sheet1"); err != nil {
			log.Printf("[WARN] 删除默认Sheet1失败: %v", err)
		}

		// 为每个工作表写入数据
		for sheetIdx := 0; sheetIdx < sheetCount; sheetIdx++ {
			startRow := sheetIdx * maxRowsPerSheet
			endRow := startRow + maxRowsPerSheet
			if endRow > totalRows {
				endRow = totalRows
			}

			// 创建工作表
			sheetName := fmt.Sprintf("Sheet%d", sheetIdx+1)
			_, err := f.NewSheet(sheetName)
			if err != nil {
				return fmt.Errorf("创建工作表 %s 失败: %v", sheetName, err)
			}
			log.Printf("[INFO] 创建工作表 %s，行数范围: %d-%d", sheetName, startRow, endRow-1)

			// 写入表头
			for i, header := range data.Headers {
				col := common.GetExcelColumnName(i)
				cell := fmt.Sprintf("%s1", col)
				if err := f.SetCellValue(sheetName, cell, header); err != nil {
					return fmt.Errorf("写入表头失败（工作表 %s）: %v", sheetName, err)
				}
			}

			// 写入该工作表的数据行
			for rowIdx := startRow; rowIdx < endRow; rowIdx++ {
				row := data.Rows[rowIdx]
				excelRowNum := rowIdx - startRow + 2 // Excel中的行号（从2开始，第1行是表头）
				for colIdx, value := range row {
					col := common.GetExcelColumnName(colIdx)
					cell := fmt.Sprintf("%s%d", col, excelRowNum)
					if err := f.SetCellValue(sheetName, cell, value); err != nil {
						return fmt.Errorf("写入数据失败（工作表 %s，行 %d）: %v", sheetName, rowIdx+1, err)
					}
				}
			}
			log.Printf("[INFO] 工作表 %s 写入完成，共 %d 行数据", sheetName, endRow-startRow)
		}
	}

	// 确保输出目录存在（避免 SaveAs 因目录不存在而失败）
	outDir := filepath.Dir(xlsxPath)
	if outDir != "" && outDir != "." {
		if err := os.MkdirAll(outDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %s: %v", outDir, err)
		}
	}

	// 保存文件
	if err := f.SaveAs(xlsxPath); err != nil {
		return fmt.Errorf("保存XLSX文件失败: %v", err)
	}

	log.Printf("[INFO] CSV转XLSX完成: %s", xlsxPath)
	return nil
}

// ConvertXlsxToCsv 将XLSX文件转换为CSV文件
// 如果 sheetName 为空，则转换第一个工作表
// isRefundData 为 true 时进行退款数据转换：交易时间列格式化为 yyyy-mm-dd，交易状态列统一为 Completed
func ConvertXlsxToCsv(xlsxPath, csvPath string, sheetName string, isRefundData bool, timeColumn, statusColumn string) error {
	// 读取XLSX文件指定工作表
	data, err := common.ReadXlsxDataBySheet(xlsxPath, sheetName)
	if err != nil {
		return fmt.Errorf("读取XLSX文件失败: %v", err)
	}

	if isRefundData && timeColumn != "" && statusColumn != "" {
		// 查找交易时间列和交易状态列的索引
		timeColIdx := -1
		statusColIdx := -1
		for i, h := range data.Headers {
			if strings.TrimSpace(strings.ToLower(h)) == strings.TrimSpace(strings.ToLower(timeColumn)) {
				timeColIdx = i
			}
			if strings.TrimSpace(strings.ToLower(h)) == strings.TrimSpace(strings.ToLower(statusColumn)) {
				statusColIdx = i
			}
		}
		if timeColIdx < 0 {
			return fmt.Errorf("未找到交易时间列: %s", timeColumn)
		}
		if statusColIdx < 0 {
			return fmt.Errorf("未找到交易状态列: %s", statusColumn)
		}
		log.Printf("[退款数据] 交易时间列: %s (索引 %d), 交易状态列: %s (索引 %d), 数据行数: %d",
			timeColumn, timeColIdx, statusColumn, statusColIdx, len(data.Rows))
		// 处理每一行：时间转为 yyyy-mm-dd，状态设为 Completed
		const logSampleRows = 20 // 前 N 行打印详细日志
		for rowIdx, row := range data.Rows {
			if timeColIdx < len(row) && row[timeColIdx] != "" {
				rawVal := row[timeColIdx]
				converted := parseTimeToDateStr(rawVal)
				row[timeColIdx] = converted
				if rowIdx < logSampleRows {
					log.Printf("[退款数据] 行 %d - 读到的日期格式: %q -> 转换后: %q", rowIdx+1, rawVal, converted)
				} else if rowIdx == logSampleRows {
					log.Printf("[退款数据] ... 后续行不再逐行打印，共 %d 行数据", len(data.Rows))
				}
			}
			if statusColIdx < len(row) {
				row[statusColIdx] = "Completed"
			}
		}
	}

	// 保存为CSV
	return common.SaveFileDataAsCsv(data, csvPath)
}

// parseTimeToDateStr 将各种格式的时间字符串解析并格式化为 yyyy-mm-dd
func parseTimeToDateStr(cell string) string {
	cell = strings.TrimSpace(cell)
	if cell == "" {
		return ""
	}
	// 尝试 Excel 序列数（如 45311.57）
	if v, err := strconv.ParseFloat(cell, 64); err == nil && v > 0 {
		if t, err := excelize.ExcelDateToTime(v, false); err == nil {
			return t.Format("2006-01-02")
		}
		log.Printf("[退款数据-解析] 单元格 %q 为数字但 ExcelDateToTime 失败，尝试按字符串解析", cell)
	}
	// 常见时间格式
	formats := []string{
		"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02",
		"2006/01/02 15:04:05", "2006/01/02 15:04", "2006/01/02",
		"2006/1/2 15:04:05", "2006/1/2 15:04", "2006/1/2",
		time.RFC3339, "2006-01-02T15:04:05",
		// Excel 格式化输出常见：MM-DD-YY 或 M-D-YY（如 01-23-26 = 2026年1月23日）
		"01-02-06", "1-02-06", "01-2-06", "1-2-06",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, cell); err == nil {
			// 两位年份 00-99 转为 2000-2099
			if t.Year() >= 0 && t.Year() < 100 {
				t = time.Date(2000+t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
			}
			return t.Format("2006-01-02")
		}
	}
	// 解析失败时返回原值并打日志
	log.Printf("[退款数据-解析] 无法解析为日期，保持原值: %q", cell)
	return cell
}

// SaveFileData 将FileData保存为文件（根据扩展名自动选择CSV或XLSX）
func SaveFileData(data *common.FileData, filePath string) error {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".xlsx" || ext == ".xls" {
		return common.SaveFileDataAsXlsx(data, filePath)
	} else {
		return common.SaveFileDataAsCsv(data, filePath)
	}
}

// SaveMultiTableData 保存多个表到文件
// tablesData: map[string]*FileData，key为表名（如"2025-12"），value为表数据
// outputPath: 输出文件路径
func SaveMultiTableData(tablesData map[string]*common.FileData, outputPath string) error {
	ext := strings.ToLower(filepath.Ext(outputPath))
	if ext == ".xlsx" || ext == ".xls" {
		return SaveMultiTableDataAsXlsx(tablesData, outputPath)
	} else {
		return SaveMultiTableDataAsCsv(tablesData, outputPath)
	}
}

// SaveMultiTableDataAsXlsx 将多个表保存为XLSX文件（多个工作表）
func SaveMultiTableDataAsXlsx(tablesData map[string]*common.FileData, xlsxPath string) error {
	if len(tablesData) == 0 {
		return fmt.Errorf("没有数据可导出")
	}

	f := excelize.NewFile()
	defer f.Close()

	// 删除默认的Sheet1
	if err := f.DeleteSheet("Sheet1"); err != nil {
		// 如果删除失败，忽略错误（可能Sheet1不存在）
		log.Printf("[WARN] 删除默认Sheet1失败: %v", err)
	}

	// 为每个表创建一个工作表
	sheetIndex := 0
	for tableName, tableData := range tablesData {
		// Excel工作表名称限制：最多31个字符，不能包含某些特殊字符
		sheetName := sanitizeSheetName(tableName)
		if sheetName == "" {
			sheetName = fmt.Sprintf("Sheet%d", sheetIndex+1)
		}

		// 创建工作表
		_, err := f.NewSheet(sheetName)
		if err != nil {
			return fmt.Errorf("创建工作表 %s 失败: %v", sheetName, err)
		}

		// 写入表头
		for i, header := range tableData.Headers {
			col := common.GetExcelColumnName(i)
			cell := fmt.Sprintf("%s1", col)
			if err := f.SetCellValue(sheetName, cell, header); err != nil {
				return fmt.Errorf("写入表头失败: %v", err)
			}
		}

		// 写入数据行
		for rowIdx, row := range tableData.Rows {
			for colIdx, value := range row {
				col := common.GetExcelColumnName(colIdx)
				cell := fmt.Sprintf("%s%d", col, rowIdx+2)
				if err := f.SetCellValue(sheetName, cell, value); err != nil {
					return fmt.Errorf("写入数据失败: %v", err)
				}
			}
		}

		sheetIndex++
	}

	if sheetIndex == 0 {
		return fmt.Errorf("没有成功创建工作表")
	}

	log.Printf("[INFO] 准备保存XLSX文件: %s，共 %d 个工作表", xlsxPath, sheetIndex)
	if err := f.SaveAs(xlsxPath); err != nil {
		return fmt.Errorf("保存文件失败: %v", err)
	}

	log.Printf("[INFO] XLSX文件保存成功: %s", xlsxPath)
	return nil
}

// SaveMultiTableDataAsCsv 将多个表保存为多个CSV文件
func SaveMultiTableDataAsCsv(tablesData map[string]*common.FileData, basePath string) error {
	if len(tablesData) == 0 {
		return fmt.Errorf("没有数据可导出")
	}

	// 获取基础路径和扩展名
	ext := filepath.Ext(basePath)
	basePathWithoutExt := strings.TrimSuffix(basePath, ext)
	dir := filepath.Dir(basePathWithoutExt)
	baseName := filepath.Base(basePathWithoutExt)

	log.Printf("[INFO] 准备保存 %d 个CSV文件到目录: %s", len(tablesData), dir)

	savedCount := 0
	for tableName, tableData := range tablesData {
		// 构建文件名：基础名_表名.csv
		safeTableName := sanitizeFileName(tableName)
		fileName := fmt.Sprintf("%s_%s.csv", baseName, safeTableName)
		filePath := filepath.Join(dir, fileName)

		log.Printf("[INFO] 保存表 %s 到文件: %s", tableName, filePath)
		if err := common.SaveFileDataAsCsv(tableData, filePath); err != nil {
			return fmt.Errorf("保存表 %s 失败: %v", tableName, err)
		}
		savedCount++
		log.Printf("[INFO] 表 %s 保存成功", tableName)
	}

	log.Printf("[INFO] 所有CSV文件保存成功，共 %d 个文件", savedCount)
	return nil
}

// sanitizeSheetName 清理Excel工作表名称（Excel限制：最多31个字符，不能包含某些特殊字符）
func sanitizeSheetName(name string) string {
	// 替换不允许的字符
	invalidChars := []string{":", "\\", "/", "?", "*", "[", "]"}
	result := name
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "_")
	}

	// 限制长度为31个字符
	if len(result) > 31 {
		result = result[:31]
	}

	return result
}

// sanitizeFileName 清理文件名（移除不允许的字符）
func sanitizeFileName(name string) string {
	invalidChars := []string{":", "\\", "/", "?", "*", "\"", "<", ">", "|"}
	result := name
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "_")
	}
	return result
}

// SaveFileDataAsCsv 将FileData保存为CSV文件（已移动到common包，这里保留为兼容性）
func SaveFileDataAsCsv(data *common.FileData, csvPath string) error {
	return common.SaveFileDataAsCsv(data, csvPath)
}

// BatchConvertCsvToXlsx 批量将文件夹中的CSV文件转换为XLSX文件
func BatchConvertCsvToXlsx(inputFolder, outputFolder string) (string, error) {
	// 如果输出文件夹为空，使用输入文件夹
	if outputFolder == "" {
		outputFolder = inputFolder
	}

	// 规范化路径（处理 Windows 和 Unix 路径分隔符）
	inputFolder = filepath.Clean(inputFolder)
	outputFolder = filepath.Clean(outputFolder)

	// 读取文件夹中的所有CSV文件
	files, err := os.ReadDir(inputFolder)
	if err != nil {
		return "", fmt.Errorf("读取文件夹失败: %v", err)
	}

	var convertedCount int
	var errors []string

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fileName := file.Name()
		if !strings.HasSuffix(strings.ToLower(fileName), ".csv") {
			continue
		}

		// 构建输入和输出路径
		csvPath := filepath.Join(inputFolder, fileName)
		baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
		xlsxPath := filepath.Join(outputFolder, baseName+".xlsx")

		// 转换文件
		if err := ConvertCsvToXlsx(csvPath, xlsxPath); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", fileName, err))
			continue
		}

		convertedCount++
	}

	if len(errors) > 0 {
		return fmt.Sprintf("成功转换 %d 个文件，失败 %d 个文件。错误详情: %v", convertedCount, len(errors), errors), nil
	}

	return fmt.Sprintf("成功转换 %d 个CSV文件为XLSX格式", convertedCount), nil
}

// MergeCsvFilesFromFolder 合并指定文件夹内所有CSV文件为一个文件
// 按文件名排序后依次合并
func MergeCsvFilesFromFolder(folderPath, outputPath string) (string, error) {
	files, err := os.ReadDir(folderPath)
	if err != nil {
		return "", fmt.Errorf("读取文件夹失败: %v", err)
	}

	var csvPaths []string
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := strings.ToLower(f.Name())
		if strings.HasSuffix(name, ".csv") {
			csvPaths = append(csvPaths, filepath.Join(folderPath, f.Name()))
		}
	}

	if len(csvPaths) == 0 {
		return "", fmt.Errorf("文件夹内没有CSV文件")
	}

	// 按文件名排序，保证合并顺序可预期
	sort.Slice(csvPaths, func(i, j int) bool {
		return filepath.Base(csvPaths[i]) < filepath.Base(csvPaths[j])
	})
	return MergeCsvFiles(csvPaths, outputPath)
}

// MergeCsvFiles 合并多个CSV文件为一个文件
func MergeCsvFiles(inputFiles []string, outputPath string) (string, error) {
	if len(inputFiles) == 0 {
		return "", fmt.Errorf("没有输入文件")
	}

	var allHeaders []string
	var allRows [][]string
	var headersSet bool

	for _, inputFile := range inputFiles {
		// 读取文件
		data, err := common.ReadFileData(inputFile)
		if err != nil {
			return "", fmt.Errorf("读取文件 %s 失败: %v", inputFile, err)
		}

		// 第一个文件的表头作为合并后的表头
		if !headersSet {
			allHeaders = data.Headers
			headersSet = true
		} else {
			// 检查表头是否一致
			if len(data.Headers) != len(allHeaders) {
				return "", fmt.Errorf("文件 %s 的表头列数与第一个文件不一致", inputFile)
			}
		}

		// 添加数据行
		allRows = append(allRows, data.Rows...)
	}

	// 创建合并后的FileData
	mergedData := &common.FileData{
		Headers: allHeaders,
		Rows:    allRows,
	}

	// 保存合并后的文件
	if err := common.SaveFileDataAsCsv(mergedData, outputPath); err != nil {
		return "", fmt.Errorf("保存合并文件失败: %v", err)
	}

	return fmt.Sprintf("成功合并 %d 个CSV文件，共 %d 行数据", len(inputFiles), len(allRows)), nil
}

// MergeFilesByColumn 根据指定列合并多个文件
// 类似于 SQL 的 FULL OUTER JOIN，根据 keyColumn 列的值进行合并
// 合并后的文件包含所有唯一的 keyColumn 值，以及所有文件的指标列
func MergeFilesByColumn(inputFiles []string, keyColumn string, outputPath string) (string, error) {
	if len(inputFiles) == 0 {
		return "", fmt.Errorf("没有输入文件")
	}
	if keyColumn == "" {
		return "", fmt.Errorf("关键列不能为空")
	}

	log.Printf("[INFO] 开始按列合并文件: keyColumn=%s, files=%d", keyColumn, len(inputFiles))

	// 读取所有文件
	var fileDataList []*common.FileData
	for i, inputFile := range inputFiles {
		data, err := common.ReadFileData(inputFile)
		if err != nil {
			return "", fmt.Errorf("读取文件 %s 失败: %v", inputFile, err)
		}

		// 检查关键列是否存在
		keyIndex := -1
		for j, header := range data.Headers {
			if header == keyColumn {
				keyIndex = j
				break
			}
		}
		if keyIndex == -1 {
			return "", fmt.Errorf("文件 %s 中未找到关键列: %s", inputFile, keyColumn)
		}

		log.Printf("[INFO] 文件 %d: %s, headers=%d, rows=%d, keyIndex=%d", i+1, inputFile, len(data.Headers), len(data.Rows), keyIndex)
		fileDataList = append(fileDataList, data)
	}

	// 构建合并后的数据结构
	// 使用 map 存储每个 key 值对应的行数据
	keyToRow := make(map[string][]string) // key -> 合并后的行数据
	allHeaders := []string{keyColumn}     // 合并后的表头，第一个是 keyColumn

	// 记录每个文件对应的列名映射：文件索引 -> (原始列索引 -> 合并后列名)
	fileColumnMaps := make([]map[int]string, len(fileDataList))

	// 第一遍：收集所有列名，记录每个列名出现的文件索引
	headerToFiles := make(map[string][]int) // 列名 -> 出现该列名的文件索引列表
	for fileIdx, data := range fileDataList {
		for _, header := range data.Headers {
			if header != keyColumn {
				headerToFiles[header] = append(headerToFiles[header], fileIdx)
			}
		}
	}

	// 第二遍：为每个文件构建列名映射（处理重复列名）
	for fileIdx, data := range fileDataList {
		fileColumnMap := make(map[int]string) // 原始列索引 -> 合并后列名

		// 获取文件名（不含路径和扩展名）的后8个字符作为前缀
		fileName := filepath.Base(inputFiles[fileIdx])
		fileNameWithoutExt := strings.TrimSuffix(fileName, filepath.Ext(fileName))
		fileSuffix := ""
		if len(fileNameWithoutExt) >= 8 {
			fileSuffix = fileNameWithoutExt[len(fileNameWithoutExt)-8:]
		} else {
			fileSuffix = fileNameWithoutExt
		}

		for i, header := range data.Headers {
			if header == keyColumn {
				// keyColumn 始终使用原名，映射到第 0 列
				fileColumnMap[i] = keyColumn
			} else {
				// 检查该列名是否在多个文件中出现
				fileIndices := headerToFiles[header]
				if len(fileIndices) > 1 {
					// 重复列名，使用文件名后缀+原列名
					newHeader := fileSuffix + "_" + header
					fileColumnMap[i] = newHeader
					log.Printf("[INFO] 文件 %d 列 '%s' 重复，重命名为 '%s'", fileIdx+1, header, newHeader)
				} else {
					// 唯一列名，直接使用原名
					fileColumnMap[i] = header
				}
			}
		}

		fileColumnMaps[fileIdx] = fileColumnMap

		// 收集所有唯一的合并后列名
		for _, mergedHeader := range fileColumnMap {
			// 检查是否已添加到 allHeaders
			found := false
			for _, h := range allHeaders {
				if h == mergedHeader {
					found = true
					break
				}
			}
			if !found {
				allHeaders = append(allHeaders, mergedHeader)
			}
		}
	}

	log.Printf("[INFO] 合并后表头: %v (共 %d 列)", allHeaders, len(allHeaders))

	// 第三遍：填充数据
	for fileIdx, data := range fileDataList {
		// 找到 keyColumn 在当前文件中的索引
		keyIndex := -1
		for i, header := range data.Headers {
			if header == keyColumn {
				keyIndex = i
				break
			}
		}

		// 构建列索引映射：原始列索引 -> 合并后列索引
		columnMap := make(map[int]int) // 原始列索引 -> 合并后列索引
		fileColumnMap := fileColumnMaps[fileIdx]

		for i, mergedHeader := range fileColumnMap {
			// 找到合并后列名在 allHeaders 中的位置
			for j, h := range allHeaders {
				if h == mergedHeader {
					columnMap[i] = j
					break
				}
			}
		}

		// 处理每一行数据
		for _, row := range data.Rows {
			if len(row) <= keyIndex {
				continue // 跳过列数不足的行
			}

			keyValue := row[keyIndex]
			if keyValue == "" {
				continue // 跳过 key 值为空的行
			}

			// 如果该 key 值已存在，更新对应列的数据
			// 如果不存在，创建新行
			if mergedRow, exists := keyToRow[keyValue]; !exists {
				// 创建新行，初始化为空字符串
				mergedRow = make([]string, len(allHeaders))
				mergedRow[0] = keyValue // 第一列是 keyColumn

				// 填充当前文件的数据
				for i, val := range row {
					if targetIdx, ok := columnMap[i]; ok {
						mergedRow[targetIdx] = val
					}
				}

				keyToRow[keyValue] = mergedRow
			} else {
				// 更新已存在的行，只填充当前文件有但之前没有的列
				for i, val := range row {
					if targetIdx, ok := columnMap[i]; ok && targetIdx != 0 {
						// 如果目标位置为空，或者当前值不为空，则更新
						if mergedRow[targetIdx] == "" || val != "" {
							mergedRow[targetIdx] = val
						}
					}
				}
			}
		}

		log.Printf("[INFO] 文件 %d 处理完成，当前唯一 key 数量: %d", fileIdx+1, len(keyToRow))
	}

	// 将 map 转换为有序的行数组
	var mergedRows [][]string
	for _, row := range keyToRow {
		mergedRows = append(mergedRows, row)
	}

	log.Printf("[INFO] 合并完成: 唯一 key 数量=%d, 总列数=%d", len(mergedRows), len(allHeaders))

	// 创建合并后的 FileData
	mergedData := &common.FileData{
		Headers: allHeaders,
		Rows:    mergedRows,
	}

	// 根据输出文件扩展名选择保存格式
	ext := strings.ToLower(filepath.Ext(outputPath))
	if ext == ".xlsx" || ext == ".xls" {
		if err := common.SaveFileDataAsXlsx(mergedData, outputPath); err != nil {
			return "", fmt.Errorf("保存合并文件失败: %v", err)
		}
	} else {
		if err := common.SaveFileDataAsCsv(mergedData, outputPath); err != nil {
			return "", fmt.Errorf("保存合并文件失败: %v", err)
		}
	}

	return fmt.Sprintf("成功合并 %d 个文件，共 %d 个唯一 %s，%d 列指标", len(inputFiles), len(mergedRows), keyColumn, len(allHeaders)-1), nil
}
