package tool

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"

	"github.com/xuri/excelize/v2"
)

// ReadFileHeaders 读取文件表头（支持 CSV 和 XLSX）
func ReadFileHeaders(filePath string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".csv":
		return readCSVHeaders(filePath)
	case ".xlsx", ".xls":
		return readXLSXHeaders(filePath)
	default:
		return nil, fmt.Errorf("不支持的文件格式: %s，仅支持 CSV 和 XLSX 文件", ext)
	}
}

// readCSVHeaders 读取 CSV 文件表头
func readCSVHeaders(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开文件: %v", err)
	}
	defer file.Close()

	// 尝试多种编码读取
	return tryReadCSVHeaders(file)
}

// tryReadCSVHeaders 尝试多种编码读取CSV表头
func tryReadCSVHeaders(file *os.File) ([]string, error) {
	// 先读取一些字节来检测编码
	preview := make([]byte, 4096)
	n, _ := file.Read(preview)
	preview = preview[:n]
	file.Seek(0, io.SeekStart)

	// 检测 UTF-8 BOM
	hasUTF8BOM := n >= 3 && preview[0] == 0xEF && preview[1] == 0xBB && preview[2] == 0xBF

	// 定义要尝试的编码列表（按优先级排序）
	type encoding struct {
		name    string
		decoder transform.Transformer
		isUTF8  bool
	}

	var encodings []encoding

	if hasUTF8BOM {
		// 检测到 UTF-8 BOM，优先使用 UTF-8
		encodings = []encoding{
			{"UTF-8 (BOM)", nil, true},
		}
		// 跳过 BOM
		file.Seek(3, io.SeekStart)
	} else {
		// 没有 BOM，按优先级尝试多种编码
		encodings = []encoding{
			{"UTF-8", nil, true},
			{"GB18030", simplifiedchinese.GB18030.NewDecoder(), false},
			{"GBK", simplifiedchinese.GBK.NewDecoder(), false},
			{"Big5", traditionalchinese.Big5.NewDecoder(), false},
			{"Windows-1252", charmap.Windows1252.NewDecoder(), false},
		}
	}

	var lastErr error
	for _, enc := range encodings {
		if !hasUTF8BOM || enc.isUTF8 {
			file.Seek(0, io.SeekStart)
			if hasUTF8BOM && enc.isUTF8 {
				file.Seek(3, io.SeekStart)
			}
		}

		var reader *csv.Reader
		if enc.isUTF8 {
			reader = csv.NewReader(file)
		} else {
			reader = csv.NewReader(transform.NewReader(file, enc.decoder))
		}

		reader.LazyQuotes = true
		reader.TrimLeadingSpace = true

		headers, err := reader.Read()
		if err == nil && len(headers) > 0 {
			// 验证读取的数据是否包含有效字符并且编码正确
			if isValidContent(headers) {
				return headers, nil
			}
		}
		if err != nil {
			lastErr = err
		}
	}

	return nil, fmt.Errorf("无法使用任何编码读取CSV文件: %v", lastErr)
}

// readXLSXHeaders 读取 XLSX 文件表头
func readXLSXHeaders(filePath string) ([]string, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()

	// 获取第一个工作表
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("XLSX 文件中没有工作表")
	}

	// 读取第一行作为表头
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败: %v", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("工作表为空")
	}

	return rows[0], nil
}

// isValidContent 验证内容是否有效（包含可打印字符且编码正确）
func isValidContent(row []string) bool {
	for _, cell := range row {
		cell = strings.TrimSpace(cell)
		if cell == "" {
			continue
		}
		
		// 检查是否包含有效的 UTF-8 字符
		if !utf8.ValidString(cell) {
			return false
		}
		
		// 检查是否包含可打印字符（包括中文）
		hasValidChar := false
		for _, r := range cell {
			if unicode.IsPrint(r) || unicode.Is(unicode.Han, r) {
				hasValidChar = true
				break
			}
		}
		
		if hasValidChar {
			return true
		}
	}
	return false
}

// ReadFileData 读取完整文件数据（支持 CSV 和 XLSX）
func ReadFileData(filePath string) (*FileData, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".csv":
		return readCSVData(filePath)
	case ".xlsx", ".xls":
		return readXLSXData(filePath)
	default:
		return nil, fmt.Errorf("不支持的文件格式: %s，仅支持 CSV 和 XLSX 文件", ext)
	}
}

// readCSVData 读取 CSV 文件完整数据
func readCSVData(filePath string) (*FileData, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开文件: %v", err)
	}
	defer file.Close()

	// 尝试多种编码读取
	allRows, err := tryReadCSVData(file)
	if err != nil {
		return nil, err
	}

	if len(allRows) == 0 {
		return nil, fmt.Errorf("CSV 文件为空")
	}

	headers := allRows[0]
	rows := allRows[1:]

	return &FileData{
		Headers: headers,
		Rows:    rows,
	}, nil
}

// tryReadCSVData 尝试多种编码读取CSV数据
func tryReadCSVData(file *os.File) ([][]string, error) {
	// 先读取一些字节来检测编码
	preview := make([]byte, 4096)
	n, _ := file.Read(preview)
	preview = preview[:n]
	file.Seek(0, io.SeekStart)

	// 检测 UTF-8 BOM
	hasUTF8BOM := n >= 3 && preview[0] == 0xEF && preview[1] == 0xBB && preview[2] == 0xBF

	// 定义要尝试的编码列表（按优先级排序）
	type encoding struct {
		name    string
		decoder transform.Transformer
		isUTF8  bool
	}

	var encodings []encoding

	if hasUTF8BOM {
		// 检测到 UTF-8 BOM，优先使用 UTF-8
		encodings = []encoding{
			{"UTF-8 (BOM)", nil, true},
		}
		// 跳过 BOM
		file.Seek(3, io.SeekStart)
	} else {
		// 没有 BOM，按优先级尝试多种编码
		encodings = []encoding{
			{"UTF-8", nil, true},
			{"GB18030", simplifiedchinese.GB18030.NewDecoder(), false},
			{"GBK", simplifiedchinese.GBK.NewDecoder(), false},
			{"Big5", traditionalchinese.Big5.NewDecoder(), false},
			{"Windows-1252", charmap.Windows1252.NewDecoder(), false},
		}
	}

	var lastErr error
	for _, enc := range encodings {
		if !hasUTF8BOM || enc.isUTF8 {
			file.Seek(0, io.SeekStart)
			if hasUTF8BOM && enc.isUTF8 {
				file.Seek(3, io.SeekStart)
			}
		}

		var reader *csv.Reader
		if enc.isUTF8 {
			reader = csv.NewReader(file)
		} else {
			reader = csv.NewReader(transform.NewReader(file, enc.decoder))
		}

		reader.LazyQuotes = true
		reader.TrimLeadingSpace = true

		allRows, err := reader.ReadAll()
		if err == nil && len(allRows) > 0 {
			// 验证读取的数据是否包含有效字符并且编码正确
			for _, row := range allRows {
				if isValidContent(row) {
					return allRows, nil
				}
			}
		}
		if err != nil {
			lastErr = err
		}
	}

	return nil, fmt.Errorf("无法使用任何编码读取CSV文件: %v", lastErr)
}

// readXLSXData 读取 XLSX 文件完整数据
func readXLSXData(filePath string) (*FileData, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()

	// 获取第一个工作表
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("XLSX 文件中没有工作表")
	}

	// 读取所有行
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败: %v", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("工作表为空")
	}

	headers := rows[0]
	dataRows := rows[1:]

	return &FileData{
		Headers: headers,
		Rows:    dataRows,
	}, nil
}

