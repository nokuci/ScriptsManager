package common

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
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
	return ReadFileHeadersBySheet(filePath, "")
}

// ReadFileHeadersBySheet 按文件路径与工作表读取表头
// 支持 CSV 和 XLSX；CSV 时 sheetName 忽略；XLSX 时 sheetName 为空则取第一个工作表
func ReadFileHeadersBySheet(filePath string, sheetName string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".csv":
		return readCSVHeaders(filePath)
	case ".xlsx", ".xls":
		return readXLSXHeadersBySheet(filePath, sheetName)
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

		// 自动检测分隔符
		detectDelimiter(reader, file, enc.isUTF8, enc.decoder)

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

// readXLSXHeaders 读取 XLSX 文件表头（第一个工作表）
func readXLSXHeaders(filePath string) ([]string, error) {
	return readXLSXHeadersBySheet(filePath, "")
}

// readXLSXHeadersBySheet 读取 XLSX 指定工作表的表头
func readXLSXHeadersBySheet(filePath string, sheetName string) ([]string, error) {
	f, err := excelize.OpenFile(filePath, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()

	if sheetName == "" {
		sheetName = f.GetSheetName(0)
	}
	if sheetName == "" {
		return nil, fmt.Errorf("XLSX 文件中没有工作表")
	}
	sheetList := f.GetSheetList()
	found := false
	for _, s := range sheetList {
		if s == sheetName {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("工作表 '%s' 不存在，可用: %v", sheetName, sheetList)
	}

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

		// 自动检测分隔符
		detectDelimiter(reader, file, enc.isUTF8, enc.decoder)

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

// GetXlsxSheetNames 获取 XLSX 文件中的所有工作表名称列表
func GetXlsxSheetNames(filePath string) ([]string, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()

	// 获取所有工作表名称
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("XLSX 文件中没有工作表")
	}

	return sheetList, nil
}

// ReadFileRowsRaw 读取文件全部行（不区分表头与数据），CSV 时 sheetName 忽略
func ReadFileRowsRaw(filePath string, sheetName string) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".csv":
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("无法打开文件: %v", err)
		}
		defer file.Close()
		return tryReadCSVData(file)
	case ".xlsx", ".xls":
		return readXLSXAllRows(filePath, sheetName)
	default:
		return nil, fmt.Errorf("不支持的文件格式: %s", ext)
	}
}

func readXLSXAllRows(filePath string, sheetName string) ([][]string, error) {
	f, err := excelize.OpenFile(filePath, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()
	if sheetName == "" {
		sheetName = f.GetSheetName(0)
	}
	if sheetName == "" {
		return nil, fmt.Errorf("XLSX 文件中没有工作表")
	}
	sheetList := f.GetSheetList()
	found := false
	for _, s := range sheetList {
		if s == sheetName {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("工作表 '%s' 不存在", sheetName)
	}
	return f.GetRows(sheetName)
}

// ReadFileDataWithHeaderRow 按指定行号读取表头与数据（表头行号为 1-based，如 2 表示第 2 行为表头）
func ReadFileDataWithHeaderRow(filePath string, sheetName string, headerRow1Based int) (*FileData, error) {
	rows, err := ReadFileRowsRaw(filePath, sheetName)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("文件为空")
	}
	if headerRow1Based < 1 || headerRow1Based > len(rows) {
		return nil, fmt.Errorf("表头行号 %d 无效（共 %d 行）", headerRow1Based, len(rows))
	}
	headers := rows[headerRow1Based-1]
	dataRows := rows[headerRow1Based:]
	return &FileData{Headers: headers, Rows: dataRows}, nil
}

// GetFileHeadersWithHeaderRow 按指定表头行号读取表头（1-based）
func GetFileHeadersWithHeaderRow(filePath string, sheetName string, headerRow1Based int) ([]string, error) {
	rows, err := ReadFileRowsRaw(filePath, sheetName)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("文件为空")
	}
	if headerRow1Based < 1 || headerRow1Based > len(rows) {
		return nil, fmt.Errorf("表头行号 %d 无效（共 %d 行）", headerRow1Based, len(rows))
	}
	return rows[headerRow1Based-1], nil
}

// readXLSXData 读取 XLSX 文件完整数据
func readXLSXData(filePath string) (*FileData, error) {
	return readXLSXDataBySheet(filePath, "")
}

// readXLSXDataBySheet 读取 XLSX 文件指定工作表的数据
// 如果 sheetName 为空，则读取第一个工作表
// ReadXlsxDataBySheet 读取XLSX文件的指定工作表数据（公共函数）
func ReadXlsxDataBySheet(filePath string, sheetName string) (*FileData, error) {
	return readXLSXDataBySheet(filePath, sheetName)
}

func readXLSXDataBySheet(filePath string, sheetName string) (*FileData, error) {
	// 使用 RawCellValue: true，日期单元格会返回 Excel 序列数而非格式化字符串（如 01-23-26），便于后续统一转为 yyyy-mm-dd
	f, err := excelize.OpenFile(filePath, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("无法打开 XLSX 文件: %v", err)
	}
	defer f.Close()

	// 如果未指定工作表名称，使用第一个工作表
	if sheetName == "" {
		sheetName = f.GetSheetName(0)
		if sheetName == "" {
			return nil, fmt.Errorf("XLSX 文件中没有工作表")
		}
	} else {
		// 验证工作表是否存在
		sheetList := f.GetSheetList()
		found := false
		for _, s := range sheetList {
			if s == sheetName {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("工作表 '%s' 不存在，可用工作表: %v", sheetName, sheetList)
		}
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

// detectDelimiter 自动检测CSV分隔符
func detectDelimiter(reader *csv.Reader, file *os.File, isUTF8 bool, decoder transform.Transformer) {
	// 保存当前位置
	currentPos, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return
	}

	// 读取前几行样本（最多1KB）
	sample := make([]byte, 1024)
	n, _ := file.Read(sample)
	sample = sample[:n]

	// 重置文件指针
	file.Seek(currentPos, io.SeekStart)

	if n == 0 {
		return
	}

	// 转换样本编码（如果需要）
	sampleStr := string(sample)
	if !isUTF8 && decoder != nil {
		result, _, err := transform.Bytes(decoder, sample)
		if err == nil {
			sampleStr = string(result)
		}
	}

	// 候选分隔符
	delimiters := []rune{',', ';', '\t', '|'}

	// 统计每个分隔符在每行中出现的次数
	type delimScore struct {
		delim       rune
		avgCount    float64
		consistency float64
	}

	var scores []delimScore

	for _, delim := range delimiters {
		lines := strings.Split(sampleStr, "\n")
		if len(lines) < 2 {
			continue
		}

		// 计算前几行的分隔符数量
		counts := []int{}
		for i := 0; i < len(lines) && i < 5; i++ {
			line := strings.TrimSpace(lines[i])
			if line == "" {
				continue
			}
			count := strings.Count(line, string(delim))
			if count > 0 {
				counts = append(counts, count)
			}
		}

		if len(counts) == 0 {
			continue
		}

		// 计算平均值和一致性
		sum := 0
		for _, c := range counts {
			sum += c
		}
		avg := float64(sum) / float64(len(counts))

		// 计算方差（一致性指标）
		variance := 0.0
		for _, c := range counts {
			variance += math.Pow(float64(c)-avg, 2)
		}
		variance /= float64(len(counts))

		// 一致性越高（方差越小）越好
		consistency := 1.0 / (1.0 + variance)

		scores = append(scores, delimScore{
			delim:       delim,
			avgCount:    avg,
			consistency: consistency,
		})
	}

	// 选择最佳分隔符（优先选择一致性高且平均数量大于0的）
	if len(scores) > 0 {
		bestScore := scores[0]
		for _, score := range scores[1:] {
			// 优先考虑一致性，其次考虑平均数量
			if score.consistency > bestScore.consistency ||
				(score.consistency == bestScore.consistency && score.avgCount > bestScore.avgCount) {
				bestScore = score
			}
		}

		// 只有当平均数量大于0且一致性合理时才更改分隔符
		if bestScore.avgCount > 0 && bestScore.consistency > 0.5 {
			reader.Comma = bestScore.delim
		}
	}
}
