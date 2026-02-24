package fb_consumption

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"interlace-webhook-check/tool/common"
)

// isDateColumnHeader 判断表头是否为日期列（如 1月23日、12月5日，或 Excel 序列数 46054）
func isDateColumnHeader(h string) bool {
	return rawHeaderToDateKey(h) != ""
}

// rawHeaderToDateKey 将原始表表头转为统一的日期列键（xx月xx日），用于与消耗汇总表匹配
// 若表头已是「x月x日」则原样返回；若为数字（Excel 日期序列）则转为「x月x日」；否则返回空
func rawHeaderToDateKey(h string) string {
	h = strings.TrimSpace(h)
	if h == "" {
		return ""
	}
	if strings.Contains(h, "月") && strings.Contains(h, "日") {
		return h
	}
	v, err := strconv.ParseFloat(h, 64)
	if err != nil || v <= 0 {
		return ""
	}
	t, err := excelize.ExcelDateToTime(v, false)
	if err != nil {
		return ""
	}
	return dateToMonthDay(t.Format("2006-01-02"))
}

// CalcConsumptionPivot 读取消耗表，按账户编号+单日汇总已花费金额，输出 XLSX（表头：账户名称、账户编号、xx月xx日...）
// consumptionPath: 消耗表文件路径；sheetName: XLSX 时的工作表名，CSV 时传空
func CalcConsumptionPivot(consumptionPath, sheetName, accountNameCol, accountCodeCol, dateCol, amountCol, outputPath string) error {
	var data *common.FileData
	var err error
	ext := strings.ToLower(filepath.Ext(consumptionPath))
	if ext == ".xlsx" || ext == ".xls" {
		data, err = common.ReadXlsxDataBySheet(consumptionPath, sheetName)
	} else {
		data, err = common.ReadFileData(consumptionPath)
	}
	if err != nil {
		return fmt.Errorf("读取消耗表失败: %v", err)
	}
	if len(data.Headers) == 0 || len(data.Rows) == 0 {
		return fmt.Errorf("消耗表无数据")
	}

	// 列名匹配（去空格、不区分大小写）
	findCol := func(name string) (int, error) {
		name = strings.TrimSpace(name)
		for i, h := range data.Headers {
			if strings.TrimSpace(strings.ToLower(h)) == strings.ToLower(name) {
				return i, nil
			}
		}
		return -1, fmt.Errorf("未找到列: %s", name)
	}
	idxName, err := findCol(accountNameCol)
	if err != nil {
		return err
	}
	idxCode, err := findCol(accountCodeCol)
	if err != nil {
		return err
	}
	idxDate, err := findCol(dateCol)
	if err != nil {
		return err
	}
	idxAmount, err := findCol(amountCol)
	if err != nil {
		return err
	}

	// (账户编号, 日期 key "2006-01-02") -> 已花费金额汇总；账户编号 -> 账户名称（取第一个）
	type key struct {
		code string
		date string // yyyy-mm-dd
	}
	sumMap := make(map[key]float64)
	accountNames := make(map[string]string)

	for _, row := range data.Rows {
		if idxCode >= len(row) || idxDate >= len(row) || idxAmount >= len(row) {
			continue
		}
		code := strings.TrimSpace(row[idxCode])
		dateStr := strings.TrimSpace(row[idxDate])
		amountStr := strings.TrimSpace(row[idxAmount])
		if code == "" || dateStr == "" || amountStr == "" {
			continue
		}
		dateNorm := parseDateToYMD(dateStr)
		if dateNorm == "" {
			continue
		}
		amount, err := parseAmount(amountStr)
		if err != nil {
			continue
		}
		k := key{code: code, date: dateNorm}
		sumMap[k] += amount
		if idxName < len(row) && strings.TrimSpace(row[idxName]) != "" {
			if _, ok := accountNames[code]; !ok {
				accountNames[code] = strings.TrimSpace(row[idxName])
			}
		}
	}

	if len(sumMap) == 0 {
		return fmt.Errorf("没有可汇总的数据，请检查列选择与数据格式")
	}

	// 收集所有账户编号、所有日期并排序
	codeSet := make(map[string]struct{})
	dateSet := make(map[string]struct{})
	for k := range sumMap {
		codeSet[k.code] = struct{}{}
		dateSet[k.date] = struct{}{}
	}
	var codes []string
	for c := range codeSet {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	var dates []string
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	// 表头：账户名称、账户编号、xx月xx日...
	headers := []string{"账户名称", "账户编号"}
	for _, d := range dates {
		headers = append(headers, dateToMonthDay(d))
	}

	// 数据行
	var rows [][]string
	for _, code := range codes {
		name := accountNames[code]
		if name == "" {
			name = code
		}
		row := []string{name, code}
		for _, d := range dates {
			v := sumMap[key{code: code, date: d}]
			row = append(row, formatAmount(v))
		}
		rows = append(rows, row)
	}

	out := &common.FileData{Headers: headers, Rows: rows}
	if err := common.SaveFileDataAsXlsx(out, outputPath); err != nil {
		return fmt.Errorf("保存 XLSX 失败: %v", err)
	}
	return nil
}

func parseDateToYMD(cell string) string {
	cell = strings.TrimSpace(cell)
	if cell == "" {
		return ""
	}
	if v, err := strconv.ParseFloat(cell, 64); err == nil && v > 0 {
		if t, err := excelize.ExcelDateToTime(v, false); err == nil {
			return t.Format("2006-01-02")
		}
	}
	formats := []string{
		"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02",
		"2006/01/02 15:04:05", "2006/01/02 15:04", "2006/01/02",
		"2006/1/2 15:04:05", "2006/1/2 15:04", "2006/1/2",
		time.RFC3339, "2006-01-02T15:04:05",
		"01-02-06", "1-02-06", "01-2-06", "1-2-06",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, cell); err == nil {
			if t.Year() >= 0 && t.Year() < 100 {
				t = time.Date(2000+t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			}
			return t.Format("2006-01-02")
		}
	}
	return ""
}

func dateToMonthDay(ymd string) string {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return ymd
	}
	return t.Format("1月2日")
}

func parseAmount(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	return strconv.ParseFloat(s, 64)
}

func formatAmount(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// UpdateRawFromPivot 用消耗汇总表更新原始表：按账户编号匹配，更新每日消耗；缺失的日期列新增；原始表有而汇总没有的账户标记丢失数据
// pivotPath: 消耗汇总 XLSX 路径；rawPath/rawSheetName: 原始表路径与工作表；rawHeaderRow1Based: 原始表表头行号（1-based，默认 2）
// rawAccountNameCol, rawAccountCodeCol: 原始表中账户名称、账户编号的列名
func UpdateRawFromPivot(pivotPath, rawPath, rawSheetName string, rawHeaderRow1Based int, rawAccountNameCol, rawAccountCodeCol, outputPath string) error {
	if rawHeaderRow1Based < 1 {
		rawHeaderRow1Based = 2
	}
	// 读取消耗汇总表（第一行为表头）
	pivotData, err := common.ReadFileData(pivotPath)
	if err != nil {
		return fmt.Errorf("读取消耗汇总表失败: %v", err)
	}
	if len(pivotData.Headers) == 0 || len(pivotData.Rows) == 0 {
		return fmt.Errorf("消耗汇总表无数据")
	}
	pivotCodeIdx := findCol(pivotData.Headers, "账户编号")
	if pivotCodeIdx < 0 {
		return fmt.Errorf("消耗汇总表中未找到列：账户编号")
	}
	pivotDateCols := make(map[string]int) // dateHeader -> col index
	for i, h := range pivotData.Headers {
		if isDateColumnHeader(h) {
			pivotDateCols[h] = i
		}
	}
	// pivotMap[accountCode][dateHeader] = value
	pivotMap := make(map[string]map[string]string)
	for _, row := range pivotData.Rows {
		if pivotCodeIdx >= len(row) {
			continue
		}
		code := strings.TrimSpace(row[pivotCodeIdx])
		if code == "" {
			continue
		}
		if pivotMap[code] == nil {
			pivotMap[code] = make(map[string]string)
		}
		for h, idx := range pivotDateCols {
			if idx < len(row) {
				pivotMap[code][h] = strings.TrimSpace(row[idx])
			}
		}
	}

	// 读取原始表（按表头行）
	rawData, err := common.ReadFileDataWithHeaderRow(rawPath, rawSheetName, rawHeaderRow1Based)
	if err != nil {
		return fmt.Errorf("读取原始表失败: %v", err)
	}
	rawCodeIdx := findCol(rawData.Headers, rawAccountCodeCol)
	if rawCodeIdx < 0 {
		return fmt.Errorf("原始表中未找到列：%s", rawAccountCodeCol)
	}
	// 原始表日期列：表头可能是数字(46054)或已为「x月x日」，统一转为 dateKey 以便与汇总表匹配
	rawDateIdxByHeader := make(map[string]int)
	for i, h := range rawData.Headers {
		if key := rawHeaderToDateKey(h); key != "" {
			rawDateIdxByHeader[key] = i
		}
	}

	// 新表头：原始表头（日期列用 xx月xx日 显示）+ 汇总有但原始没有的日期列 + 丢失数据
	seenDate := make(map[string]struct{})
	newHeaders := make([]string, 0, len(rawData.Headers)+20)
	for _, h := range rawData.Headers {
		if key := rawHeaderToDateKey(h); key != "" {
			newHeaders = append(newHeaders, key)
			seenDate[key] = struct{}{}
		} else {
			newHeaders = append(newHeaders, h)
		}
	}
	var pivotDateOrder []string
	for h := range pivotDateCols {
		pivotDateOrder = append(pivotDateOrder, h)
	}
	sort.Strings(pivotDateOrder)
	for _, h := range pivotDateOrder {
		if _, ok := seenDate[h]; !ok {
			newHeaders = append(newHeaders, h)
		}
	}
	newHeaders = append(newHeaders, "丢失数据")

	// 构建新行
	newRows := make([][]string, 0, len(rawData.Rows))
	for _, row := range rawData.Rows {
		// 先填充到与 rawData.Headers 等长
		newRow := make([]string, len(rawData.Headers))
		for i := range newRow {
			if i < len(row) {
				newRow[i] = row[i]
			}
		}
		code := ""
		if rawCodeIdx < len(row) {
			code = strings.TrimSpace(row[rawCodeIdx])
		}
		pivotRow, inPivot := pivotMap[code]
		// 更新已有日期列 + 填充新增日期列
		for _, h := range pivotDateOrder {
			val := ""
			if inPivot {
				val = pivotRow[h]
			}
			if idx, ok := rawDateIdxByHeader[h]; ok {
				if idx < len(newRow) {
					newRow[idx] = val
				}
			} else {
				newRow = append(newRow, val)
			}
		}
		missing := ""
		if code != "" && !inPivot {
			missing = "是"
		}
		newRow = append(newRow, missing)
		newRows = append(newRows, newRow)
	}

	out := &common.FileData{Headers: newHeaders, Rows: newRows}
	if err := common.SaveFileDataAsXlsx(out, outputPath); err != nil {
		return fmt.Errorf("保存失败: %v", err)
	}
	return nil
}

func findCol(headers []string, name string) int {
	name = strings.TrimSpace(strings.ToLower(name))
	for i, h := range headers {
		if strings.TrimSpace(strings.ToLower(h)) == name {
			return i
		}
	}
	return -1
}
