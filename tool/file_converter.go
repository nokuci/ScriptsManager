package tool

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ConvertCsvToXlsx 将CSV文件转换为XLSX文件
func ConvertCsvToXlsx(csvPath, xlsxPath string) error {
	// 读取CSV文件
	data, err := ReadFileData(csvPath)
	if err != nil {
		return fmt.Errorf("读取CSV文件失败: %v", err)
	}

	// 创建Excel文件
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

	// 保存文件
	if err := f.SaveAs(xlsxPath); err != nil {
		return fmt.Errorf("保存XLSX文件失败: %v", err)
	}

	return nil
}

// ConvertXlsxToCsv 将XLSX文件转换为CSV文件
// 如果 sheetName 为空，则转换第一个工作表
func ConvertXlsxToCsv(xlsxPath, csvPath string, sheetName string) error {
	// 读取XLSX文件指定工作表
	data, err := readXLSXDataBySheet(xlsxPath, sheetName)
	if err != nil {
		return fmt.Errorf("读取XLSX文件失败: %v", err)
	}

	// 保存为CSV
	return SaveFileDataAsCsv(data, csvPath)
}

// SaveFileData 将FileData保存为文件（根据扩展名自动选择CSV或XLSX）
func SaveFileData(data *FileData, filePath string) error {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".xlsx" || ext == ".xls" {
		return SaveFileDataAsXlsx(data, filePath)
	} else {
		return SaveFileDataAsCsv(data, filePath)
	}
}

// SaveMultiTableData 保存多个表到文件
// tablesData: map[string]*FileData，key为表名（如"2025-12"），value为表数据
// outputPath: 输出文件路径
func SaveMultiTableData(tablesData map[string]*FileData, outputPath string) error {
	ext := strings.ToLower(filepath.Ext(outputPath))
	if ext == ".xlsx" || ext == ".xls" {
		return SaveMultiTableDataAsXlsx(tablesData, outputPath)
	} else {
		return SaveMultiTableDataAsCsv(tablesData, outputPath)
	}
}

// SaveMultiTableDataAsXlsx 将多个表保存为XLSX文件（多个工作表）
func SaveMultiTableDataAsXlsx(tablesData map[string]*FileData, xlsxPath string) error {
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
			col := getExcelColumnName(i)
			cell := fmt.Sprintf("%s1", col)
			if err := f.SetCellValue(sheetName, cell, header); err != nil {
				return fmt.Errorf("写入表头失败: %v", err)
			}
		}

		// 写入数据行
		for rowIdx, row := range tableData.Rows {
			for colIdx, value := range row {
				col := getExcelColumnName(colIdx)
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
func SaveMultiTableDataAsCsv(tablesData map[string]*FileData, basePath string) error {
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
		if err := SaveFileDataAsCsv(tableData, filePath); err != nil {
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

// SaveFileDataAsCsv 将FileData保存为CSV文件
func SaveFileDataAsCsv(data *FileData, csvPath string) error {
	if data == nil {
		return fmt.Errorf("数据为空")
	}

	log.Printf("[INFO] 准备保存CSV文件: %s，表头数: %d，数据行数: %d", csvPath, len(data.Headers), len(data.Rows))

	file, err := os.Create(csvPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	// 写入UTF-8 BOM，以便Excel正确识别编码
	bom := []byte{0xEF, 0xBB, 0xBF}
	if _, err := file.Write(bom); err != nil {
		return fmt.Errorf("写入BOM失败: %v", err)
	}

	writer := csv.NewWriter(file)
	writer.Comma = ','    // 明确使用逗号作为分隔符，确保格式统一
	writer.UseCRLF = true // Windows换行符
	defer writer.Flush()

	// 写入表头
	if err := writer.Write(data.Headers); err != nil {
		return fmt.Errorf("写入表头失败: %v", err)
	}

	// 写入数据行
	for _, row := range data.Rows {
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("写入数据行失败: %v", err)
		}
	}

	log.Printf("[INFO] CSV文件保存成功: %s", csvPath)
	return nil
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
		data, err := ReadFileData(inputFile)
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
	mergedData := &FileData{
		Headers: allHeaders,
		Rows:    allRows,
	}

	// 保存合并后的文件
	if err := SaveFileDataAsCsv(mergedData, outputPath); err != nil {
		return "", fmt.Errorf("保存合并文件失败: %v", err)
	}

	return fmt.Sprintf("成功合并 %d 个CSV文件，共 %d 行数据", len(inputFiles), len(allRows)), nil
}
