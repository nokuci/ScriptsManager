package api_db_check

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"interlace-webhook-check/tool/common"
)

// TimeFormatConverter 时间格式转换器
type TimeFormatConverter struct {
	// 常见的时间格式模式
	timePatterns []timePattern
}

type timePattern struct {
	pattern     *regexp.Regexp
	layout      string
	description string
}

// NewTimeFormatConverter 创建时间格式转换器
func NewTimeFormatConverter() *TimeFormatConverter {
	return &TimeFormatConverter{
		timePatterns: []timePattern{
			// ISO 8601 / RFC3339 格式：yyyy-mm-ddThh:mm:ssZ
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`),
				layout:      "rfc3339",
				description: "ISO 8601 (yyyy-mm-ddThh:mm:ssZ)",
			},
			// ISO 8601 / RFC3339 格式：yyyy-mm-ddThh:mm:ss+hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}[+-]\d{2}:\d{2}$`),
				layout:      "rfc3339",
				description: "ISO 8601 with timezone",
			},
			// 带微秒和时区的格式：yyyy-mm-dd hh:mm:ss.ffffff+hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d+\+\d{2}:\d{2}$`),
				layout:      "rfc3339_nano_space",
				description: "yyyy-mm-dd hh:mm:ss.microseconds+timezone",
			},
			// 带微秒和时区的格式：yyyy-mm-dd hh:mm:ss.ffffff-hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d+-\d{2}:\d{2}$`),
				layout:      "rfc3339_nano_space",
				description: "yyyy-mm-dd hh:mm:ss.microseconds-timezone",
			},
			// yyyy-mm-dd hh:mm:ss
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}$`),
				layout:      "2006-01-02 15:04:05",
				description: "yyyy-mm-dd hh:mm:ss",
			},
			// yyyy/mm/dd hh:mm:ss
			{
				pattern:     regexp.MustCompile(`^\d{4}/\d{2}/\d{2}\s+\d{2}:\d{2}:\d{2}$`),
				layout:      "2006/01/02 15:04:05",
				description: "yyyy/mm/dd hh:mm:ss",
			},
			// yyyy-mm-dd hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}$`),
				layout:      "2006-01-02 15:04",
				description: "yyyy-mm-dd hh:mm",
			},
			// yyyy/mm/dd hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}/\d{2}/\d{2}\s+\d{2}:\d{2}$`),
				layout:      "2006/01/02 15:04",
				description: "yyyy/mm/dd hh:mm",
			},
			// yyyy-mm-dd
			{
				pattern:     regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`),
				layout:      "2006-01-02",
				description: "yyyy-mm-dd",
			},
			// yyyy/mm/dd
			{
				pattern:     regexp.MustCompile(`^\d{4}/\d{2}/\d{2}$`),
				layout:      "2006/01/02",
				description: "yyyy/mm/dd",
			},
			// yyyy.mm.dd hh:mm:ss
			{
				pattern:     regexp.MustCompile(`^\d{4}\.\d{2}\.\d{2}\s+\d{2}:\d{2}:\d{2}$`),
				layout:      "2006.01.02 15:04:05",
				description: "yyyy.mm.dd hh:mm:ss",
			},
			// yyyy.mm.dd hh:mm
			{
				pattern:     regexp.MustCompile(`^\d{4}\.\d{2}\.\d{2}\s+\d{2}:\d{2}$`),
				layout:      "2006.01.02 15:04",
				description: "yyyy.mm.dd hh:mm",
			},
			// yyyy.mm.dd
			{
				pattern:     regexp.MustCompile(`^\d{4}\.\d{2}\.\d{2}$`),
				layout:      "2006.01.02",
				description: "yyyy.mm.dd",
			},
			// Excel 日期时间格式 (数字格式，需要特殊处理)
			{
				pattern:     regexp.MustCompile(`^\d+\.\d+$`),
				layout:      "excel",
				description: "Excel日期时间",
			},
			// 时间戳格式（秒）
			{
				pattern:     regexp.MustCompile(`^\d{10}$`),
				layout:      "unix",
				description: "Unix时间戳(秒)",
			},
			// 时间戳格式（毫秒）
			{
				pattern:     regexp.MustCompile(`^\d{13}$`),
				layout:      "unix_ms",
				description: "Unix时间戳(毫秒)",
			},
		},
	}
}

// DetectTimeFormat 检测时间字符串的格式
func (tfc *TimeFormatConverter) DetectTimeFormat(timeStr string) (string, error) {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return "", fmt.Errorf("时间字符串为空")
	}

	// 优先尝试使用 Go 的标准时间格式解析（RFC3339 相关格式）
	// 先尝试标准 RFC3339（标准 ISO 8601，如 2025-09-06T18:21:20Z）
	if _, err := time.Parse(time.RFC3339, timeStr); err == nil {
		return "rfc3339", nil
	}

	// 尝试标准 RFC3339Nano（支持微秒和时区，如 2025-09-06T18:21:20.123456Z）
	if _, err := time.Parse(time.RFC3339Nano, timeStr); err == nil {
		return "rfc3339_nano", nil
	}

	// 尝试带空格的 RFC3339Nano 格式（2025-11-01 08:00:15.347000+08:00）
	// 这种格式需要特殊处理，因为标准 RFC3339 使用 T 而不是空格
	// 检查是否包含空格和时区信息（在末尾有 +/-hh:mm 格式）
	if strings.Contains(timeStr, " ") {
		// 检查是否包含时区信息（末尾有 +/-hh:mm 或 Z）
		hasTimezone := strings.HasSuffix(timeStr, "Z") ||
			regexp.MustCompile(`[+-]\d{2}:\d{2}$`).MatchString(timeStr) ||
			regexp.MustCompile(`[+-]\d{4}$`).MatchString(timeStr)

		if hasTimezone {
			// 将空格替换为 T 后尝试解析
			spaceTimeStr := strings.Replace(timeStr, " ", "T", 1)
			if _, err := time.Parse(time.RFC3339Nano, spaceTimeStr); err == nil {
				return "rfc3339_nano_space", nil
			}
			// 如果 RFC3339Nano 失败，尝试 RFC3339
			if _, err := time.Parse(time.RFC3339, spaceTimeStr); err == nil {
				return "rfc3339_space", nil
			}
		}
	}

	// 尝试匹配已知格式（按优先级，先匹配更具体的格式）
	// 注意：Excel 格式应该最后匹配，因为它可能误匹配其他数字
	for i := len(tfc.timePatterns) - 1; i >= 0; i-- {
		tp := tfc.timePatterns[i]
		// 跳过 Excel 格式，稍后特殊处理
		if tp.layout == "excel" {
			continue
		}
		if tp.pattern.MatchString(timeStr) {
			return tp.layout, nil
		}
	}

	// 最后尝试 Excel 格式（需要是纯数字且包含小数点）
	if matched, _ := regexp.MatchString(`^\d+\.\d+$`, timeStr); matched {
		// 检查是否可能是 Excel 日期（通常在 1-500000 范围内）
		var excelDays float64
		if _, err := fmt.Sscanf(timeStr, "%f", &excelDays); err == nil {
			if excelDays > 0 && excelDays < 500000 {
				return "excel", nil
			}
		}
	}

	// 尝试使用 Go 的常见时间格式解析
	commonLayouts := []string{
		"2006-01-02 15:04:05.999999999-07:00", // 带微秒和时区
		"2006-01-02 15:04:05.999999999+07:00", // 带微秒和时区
		"2006-01-02 15:04:05.999999-07:00",    // 带微秒和时区（6位）
		"2006-01-02 15:04:05.999999+07:00",    // 带微秒和时区（6位）
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		"2006-01-02 15:04",
		"2006/01/02 15:04",
		"2006-01-02",
		"2006/01/02",
		"2006.01.02 15:04:05",
		"2006.01.02 15:04",
		"2006.01.02",
		"01/02/2006 15:04:05",
		"01-02-2006 15:04:05",
		"02/01/2006 15:04:05",
		"02-01-2006 15:04:05",
	}

	for _, layout := range commonLayouts {
		if _, err := time.Parse(layout, timeStr); err == nil {
			return layout, nil
		}
	}

	return "", fmt.Errorf("无法识别的时间格式: %s", timeStr)
}

// ConvertToStandardFormat 将时间字符串转换为标准格式 yyyy-mm-dd:hh:mm:ss
func (tfc *TimeFormatConverter) ConvertToStandardFormat(timeStr string) (string, error) {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return "", nil
	}

	layout, err := tfc.DetectTimeFormat(timeStr)
	if err != nil {
		return "", err
	}

	var t time.Time

	switch layout {
	case "excel":
		// Excel 日期时间格式处理
		var excelDays float64
		if _, err := fmt.Sscanf(timeStr, "%f", &excelDays); err != nil {
			return "", fmt.Errorf("无法解析 Excel 日期: %v", err)
		}
		// Excel 日期从 1900-01-01 开始计算
		excelEpoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		t = excelEpoch.Add(time.Duration(excelDays * float64(24*time.Hour)))
	case "unix":
		// Unix 时间戳（秒）
		var timestamp int64
		if _, err := fmt.Sscanf(timeStr, "%d", &timestamp); err != nil {
			return "", fmt.Errorf("无法解析时间戳: %v", err)
		}
		t = time.Unix(timestamp, 0)
	case "unix_ms":
		// Unix 时间戳（毫秒）
		var timestamp int64
		if _, err := fmt.Sscanf(timeStr, "%d", &timestamp); err != nil {
			return "", fmt.Errorf("无法解析时间戳: %v", err)
		}
		t = time.Unix(timestamp/1000, (timestamp%1000)*1000000)
	case "rfc3339", "rfc3339_space":
		// RFC3339 / ISO 8601 格式
		// 如果是空格格式，先转换为标准格式
		parseStr := timeStr
		if layout == "rfc3339_space" {
			parseStr = strings.Replace(timeStr, " ", "T", 1)
		}
		parsedTime, err := time.Parse(time.RFC3339, parseStr)
		if err != nil {
			return "", fmt.Errorf("解析 RFC3339 时间失败: %v", err)
		}
		t = parsedTime
	case "rfc3339_nano", "rfc3339_nano_space":
		// RFC3339Nano 格式（带微秒和时区）
		// 如果是空格格式，先转换为标准格式
		parseStr := timeStr
		if layout == "rfc3339_nano_space" {
			parseStr = strings.Replace(timeStr, " ", "T", 1)
		}
		parsedTime, err := time.Parse(time.RFC3339Nano, parseStr)
		if err != nil {
			// 如果 RFC3339Nano 失败，尝试 RFC3339
			parsedTime, err = time.Parse(time.RFC3339, parseStr)
			if err != nil {
				return "", fmt.Errorf("解析 RFC3339Nano 时间失败: %v", err)
			}
		}
		t = parsedTime
	default:
		// 使用检测到的格式解析
		parsedTime, err := time.Parse(layout, timeStr)
		if err != nil {
			// 如果标准格式解析失败，尝试 RFC3339 相关格式
			if strings.Contains(timeStr, "T") || (strings.Contains(timeStr, "+") && len(timeStr) > 19) {
				// 尝试 RFC3339Nano
				if parsedTime, err = time.Parse(time.RFC3339Nano, timeStr); err != nil {
					// 尝试 RFC3339
					if parsedTime, err = time.Parse(time.RFC3339, timeStr); err != nil {
						return "", fmt.Errorf("解析时间失败: %v", err)
					}
				}
				t = parsedTime
			} else if strings.Contains(timeStr, " ") && (strings.Contains(timeStr, "+") || (strings.Contains(timeStr, "-") && len(timeStr) > 19)) {
				// 带空格的时区格式，尝试转换为标准格式
				spaceTimeStr := strings.Replace(timeStr, " ", "T", 1)
				if parsedTime, err = time.Parse(time.RFC3339Nano, spaceTimeStr); err != nil {
					if parsedTime, err = time.Parse(time.RFC3339, spaceTimeStr); err != nil {
						return "", fmt.Errorf("解析时间失败: %v", err)
					}
				}
				t = parsedTime
			} else {
				return "", fmt.Errorf("解析时间失败: %v", err)
			}
		} else {
			t = parsedTime
		}
	}

	// 转换为标准格式 yyyy-mm-dd hh:mm:ss
	return t.Format("2006-01-02 15:04:05"), nil
}

// ConvertTimeColumn 转换文件数据中指定列的时间格式
func (tfc *TimeFormatConverter) ConvertTimeColumn(data *common.FileData, columnName string) error {
	// 查找列索引
	colIndex := -1
	for i, h := range data.Headers {
		if h == columnName {
			colIndex = i
			break
		}
	}
	if colIndex == -1 {
		return fmt.Errorf("未找到列: %s", columnName)
	}

	// 转换每一行的时间
	for i, row := range data.Rows {
		if colIndex < len(row) {
			originalValue := row[colIndex]
			converted, err := tfc.ConvertToStandardFormat(originalValue)
			if err != nil {
				// 如果转换失败，保留原值
				// 这样可以避免数据丢失
				continue
			}
			// 确保行有足够的列
			for len(row) <= colIndex {
				row = append(row, "")
			}
			row[colIndex] = converted
			data.Rows[i] = row
		} else {
			// 如果列索引超出范围，扩展行
			for len(row) <= colIndex {
				row = append(row, "")
			}
			data.Rows[i] = row
		}
	}

	return nil
}
