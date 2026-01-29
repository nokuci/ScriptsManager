package tool

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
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
		cell := fmt.Sprintf("%c1", 'A'+i)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("写入表头失败: %v", err)
		}
	}

	// 写入数据行
	for rowIdx, row := range data.Rows {
		for colIdx, value := range row {
			cell := fmt.Sprintf("%c%d", 'A'+colIdx, rowIdx+2)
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
func ConvertXlsxToCsv(xlsxPath, csvPath string) error {
	// 读取XLSX文件
	data, err := ReadFileData(xlsxPath)
	if err != nil {
		return fmt.Errorf("读取XLSX文件失败: %v", err)
	}

	// 保存为CSV
	return SaveFileDataAsCsv(data, csvPath)
}

// SaveFileDataAsCsv 将FileData保存为CSV文件
func SaveFileDataAsCsv(data *FileData, csvPath string) error {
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
