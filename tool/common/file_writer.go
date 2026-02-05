package common

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// SaveJoinResult 保存连接结果到文件
func SaveJoinResult(result *JoinResult, filePath string) error {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".csv":
		return saveCSVResult(result, filePath)
	case ".xlsx":
		return saveXLSXResult(result, filePath)
	default:
		return fmt.Errorf("不支持的文件格式: %s，仅支持 CSV 和 XLSX 文件", ext)
	}
}

// saveCSVResult 保存结果为 CSV（使用UTF-8编码，带BOM以便Excel正确识别）
func saveCSVResult(result *JoinResult, filePath string) error {
	file, err := os.Create(filePath)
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
	// 使用UTF-8编码
	writer.UseCRLF = true // Windows换行符
	defer writer.Flush()

	// 写入表头
	if err := writer.Write(result.Headers); err != nil {
		return fmt.Errorf("写入表头失败: %v", err)
	}

	// 写入数据行
	for _, row := range result.Rows {
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("写入数据行失败: %v", err)
		}
	}

	return nil
}

// saveXLSXResult 保存结果为 XLSX
func saveXLSXResult(result *JoinResult, filePath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// 写入表头
	for i, header := range result.Headers {
		col := GetExcelColumnName(i)
		cell := fmt.Sprintf("%s1", col)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("写入表头失败: %v", err)
		}
	}

	// 写入数据行
	for rowIdx, row := range result.Rows {
		for colIdx, value := range row {
			col := GetExcelColumnName(colIdx)
			cell := fmt.Sprintf("%s%d", col, rowIdx+2)
			if err := f.SetCellValue(sheetName, cell, value); err != nil {
				return fmt.Errorf("写入数据失败: %v", err)
			}
		}
	}

	if err := f.SaveAs(filePath); err != nil {
		return fmt.Errorf("保存文件失败: %v", err)
	}

	return nil
}

// GetExcelColumnName 获取Excel列名（A-Z, AA-ZZ等）
// 这是一个公共函数，供其他包使用
func GetExcelColumnName(colIndex int) string {
	result := ""
	colIndex++ // Excel列从1开始
	for colIndex > 0 {
		colIndex--
		result = string(rune('A'+colIndex%26)) + result
		colIndex /= 26
	}
	return result
}

// SaveFileDataAsCsv 将FileData保存为CSV文件
func SaveFileDataAsCsv(data *FileData, csvPath string) error {
	if data == nil {
		return fmt.Errorf("数据为空")
	}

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

	return nil
}

// SaveFileDataAsXlsx 将FileData保存为XLSX文件
func SaveFileDataAsXlsx(data *FileData, xlsxPath string) error {
	if data == nil {
		return fmt.Errorf("数据为空")
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// 写入表头
	for i, header := range data.Headers {
		col := GetExcelColumnName(i)
		cell := fmt.Sprintf("%s1", col)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("写入表头失败: %v", err)
		}
	}

	// 写入数据行
	for rowIdx, row := range data.Rows {
		for colIdx, value := range row {
			col := GetExcelColumnName(colIdx)
			cell := fmt.Sprintf("%s%d", col, rowIdx+2)
			if err := f.SetCellValue(sheetName, cell, value); err != nil {
				return fmt.Errorf("写入数据失败: %v", err)
			}
		}
	}

	// 确保输出目录存在
	outDir := filepath.Dir(xlsxPath)
	if outDir != "" && outDir != "." {
		if err := os.MkdirAll(outDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %s: %v", outDir, err)
		}
	}

	if err := f.SaveAs(xlsxPath); err != nil {
		return fmt.Errorf("保存文件失败: %v", err)
	}

	return nil
}
