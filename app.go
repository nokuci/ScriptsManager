package main

import (
	"context"
	"fmt"

	"interlace-webhook-check/tool"
	"interlace-webhook-check/tool/anomaly_detection"
	"interlace-webhook-check/tool/api_db_check"
	"interlace-webhook-check/tool/common"
	"interlace-webhook-check/tool/fb_consumption"
	"interlace-webhook-check/tool/file_converter"
	"interlace-webhook-check/tool/transaction_statistics"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// OpenFileDialog 打开文件选择对话框
func (a *App) OpenFileDialog() (string, error) {
	selection, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择文件",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Excel 和 CSV 文件",
				Pattern:     "*.csv;*.xlsx;*.xls",
			},
			{
				DisplayName: "CSV 文件",
				Pattern:     "*.csv",
			},
			{
				DisplayName: "Excel 文件",
				Pattern:     "*.xlsx;*.xls",
			},
			{
				DisplayName: "所有文件",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", err
	}
	return selection, nil
}

// OpenDirectoryDialog 打开文件夹选择对话框
func (a *App) OpenDirectoryDialog() (string, error) {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择文件夹",
	})
	if err != nil {
		return "", err
	}
	return selection, nil
}

// SaveFileDialog 打开文件保存对话框
func (a *App) SaveFileDialog(defaultName string) (string, error) {
	selection, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存文件",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{
				DisplayName: "CSV 文件",
				Pattern:     "*.csv",
			},
			{
				DisplayName: "Excel 文件",
				Pattern:     "*.xlsx",
			},
			{
				DisplayName: "所有文件",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", err
	}
	return selection, nil
}

// FileData 和 JoinResult 类型定义在 common 包中
// 为了保持向后兼容，这里使用类型别名
type FileData = common.FileData
type JoinResult = common.JoinResult

// PrepareFilesForJoin 准备文件进行连接（包括时间格式转换等前置处理）
// file1Path: 第一个文件路径
// file2Path: 第二个文件路径
// timeColumn1: 第一个文件的时间列名（可选，为空则不转换）
// timeColumn2: 第二个文件的时间列名（可选，为空则不转换）
func (a *App) PrepareFilesForJoin(file1Path, file2Path, timeColumn1, timeColumn2 string) error {
	converter := api_db_check.NewTimeFormatConverter()

	// 转换第一个文件的时间格式
	if timeColumn1 != "" {
		data1, err := common.ReadFileData(file1Path)
		if err != nil {
			return fmt.Errorf("读取第一个文件失败: %v", err)
		}

		if err := converter.ConvertTimeColumn(data1, timeColumn1); err != nil {
			return fmt.Errorf("转换第一个文件时间格式失败: %v", err)
		}

		// 将转换后的数据写回临时文件（这里需要实现一个临时文件保存功能）
		// 或者我们可以修改 ReadFileData 来支持内存中的数据
		// 暂时先跳过，因为我们需要修改架构来支持这个功能
	}

	// 转换第二个文件的时间格式
	if timeColumn2 != "" {
		data2, err := common.ReadFileData(file2Path)
		if err != nil {
			return fmt.Errorf("读取第二个文件失败: %v", err)
		}

		if err := converter.ConvertTimeColumn(data2, timeColumn2); err != nil {
			return fmt.Errorf("转换第二个文件时间格式失败: %v", err)
		}
	}

	return nil
}

// FullJoinFilesWithTimeConversion 全连接两个文件（带时间格式转换）
// file1Path: 第一个文件路径
// file2Path: 第二个文件路径
// joinColumn1: 第一个文件的连接列名
// joinColumn2: 第二个文件的连接列名
// timeColumn1: 第一个文件的时间列名（可选）
// timeColumn2: 第二个文件的时间列名（可选）
func (a *App) FullJoinFilesWithTimeConversion(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2 string) (*JoinResult, error) {
	// 读取两个文件的数据
	data1, err := common.ReadFileData(file1Path)
	if err != nil {
		return nil, fmt.Errorf("读取第一个文件失败: %v", err)
	}

	data2, err := common.ReadFileData(file2Path)
	if err != nil {
		return nil, fmt.Errorf("读取第二个文件失败: %v", err)
	}

	// 转换时间格式（如果指定了时间列）
	converter := api_db_check.NewTimeFormatConverter()
	if timeColumn1 != "" {
		if err := converter.ConvertTimeColumn(data1, timeColumn1); err != nil {
			return nil, fmt.Errorf("转换第一个文件时间格式失败: %v", err)
		}
	}
	if timeColumn2 != "" {
		if err := converter.ConvertTimeColumn(data2, timeColumn2); err != nil {
			return nil, fmt.Errorf("转换第二个文件时间格式失败: %v", err)
		}
	}

	// 执行全连接（使用内存中的数据）
	return api_db_check.FullJoinData(data1, data2, joinColumn1, joinColumn2)
}

// FullJoinFilesWithPreprocessing 全连接两个文件（带时间格式转换和列映射）
// file1Path: 第一个文件路径
// file2Path: 第二个文件路径
// joinColumn1: 第一个文件的连接列名
// joinColumn2: 第二个文件的连接列名
// timeColumn1: 第一个文件的时间列名（可选）
// timeColumn2: 第二个文件的时间列名（可选）
// statusColumn1: 第一个文件的状态列名（必选）
// statusColumn2: 第二个文件的状态列名（必选）
// typeColumn1: 第一个文件的类型列名（必选）
// typeColumn2: 第二个文件的类型列名（必选）
// enableMapping1: 文件1是否启用转换
// enableMapping2: 文件2是否启用转换
func (a *App) FullJoinFilesWithPreprocessing(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2, statusColumn1, statusColumn2, typeColumn1, typeColumn2 string, enableMapping1, enableMapping2 bool) (*JoinResult, error) {
	// 读取两个文件的数据
	data1, err := common.ReadFileData(file1Path)
	if err != nil {
		return nil, fmt.Errorf("读取第一个文件失败: %v", err)
	}

	data2, err := common.ReadFileData(file2Path)
	if err != nil {
		return nil, fmt.Errorf("读取第二个文件失败: %v", err)
	}

	// 转换时间格式（如果指定了时间列）
	converter := api_db_check.NewTimeFormatConverter()
	if timeColumn1 != "" {
		if err := converter.ConvertTimeColumn(data1, timeColumn1); err != nil {
			return nil, fmt.Errorf("转换第一个文件时间格式失败: %v", err)
		}
	}
	if timeColumn2 != "" {
		if err := converter.ConvertTimeColumn(data2, timeColumn2); err != nil {
			return nil, fmt.Errorf("转换第二个文件时间格式失败: %v", err)
		}
	}

	// 验证必选列
	if statusColumn1 == "" || statusColumn2 == "" {
		return nil, fmt.Errorf("状态列是必选的")
	}
	if typeColumn1 == "" || typeColumn2 == "" {
		return nil, fmt.Errorf("类型列是必选的")
	}

	// 映射状态列和类型列（如果启用了转换）
	mapper := api_db_check.NewColumnMapper()
	if enableMapping1 {
		if err := mapper.MapStatusColumn(data1, statusColumn1); err != nil {
			return nil, fmt.Errorf("映射第一个文件状态列失败: %v", err)
		}
		if err := mapper.MapTypeColumn(data1, typeColumn1); err != nil {
			return nil, fmt.Errorf("映射第一个文件类型列失败: %v", err)
		}
	}
	if enableMapping2 {
		if err := mapper.MapStatusColumn(data2, statusColumn2); err != nil {
			return nil, fmt.Errorf("映射第二个文件状态列失败: %v", err)
		}
		if err := mapper.MapTypeColumn(data2, typeColumn2); err != nil {
			return nil, fmt.Errorf("映射第二个文件类型列失败: %v", err)
		}
	}

	// 执行全连接（使用内存中的数据，带核对列）
	return api_db_check.FullJoinDataWithVerification(data1, data2, joinColumn1, joinColumn2, statusColumn1, statusColumn2, typeColumn1, typeColumn2, enableMapping1, enableMapping2)
}

// ReadFileHeaders 读取文件表头（支持 CSV 和 XLSX）
func (a *App) ReadFileHeaders(filePath string) ([]string, error) {
	return common.ReadFileHeaders(filePath)
}

// GetFileHeaders 按文件路径与工作表读取表头（XLSX 时 sheetName 指定工作表，CSV 时忽略）
func (a *App) GetFileHeaders(filePath string, sheetName string) ([]string, error) {
	return common.ReadFileHeadersBySheet(filePath, sheetName)
}

// GetFileHeadersWithHeaderRow 按指定表头行号读取表头（1-based，如 2 表示第 2 行为表头）
func (a *App) GetFileHeadersWithHeaderRow(filePath string, sheetName string, headerRow1Based int) ([]string, error) {
	return common.GetFileHeadersWithHeaderRow(filePath, sheetName, headerRow1Based)
}

// CalcConsumptionPivot 消耗表按账户编号+单日汇总已花费金额，输出 XLSX（表头：账户名称、账户编号、xx月xx日...）
func (a *App) CalcConsumptionPivot(consumptionPath, sheetName, accountNameCol, accountCodeCol, dateCol, amountCol, outputPath string) (string, error) {
	if err := fb_consumption.CalcConsumptionPivot(consumptionPath, sheetName, accountNameCol, accountCodeCol, dateCol, amountCol, outputPath); err != nil {
		return "", err
	}
	return fmt.Sprintf("导出成功！文件已保存到: %s", outputPath), nil
}

// UpdateRawFromPivot 用消耗汇总表更新原始表：按账户编号匹配更新每日消耗，缺失日期列新增，原始表有而汇总没有的账户标记丢失数据
func (a *App) UpdateRawFromPivot(pivotPath, rawPath, rawSheetName string, rawHeaderRow1Based int, rawAccountNameCol, rawAccountCodeCol, outputPath string) (string, error) {
	if err := fb_consumption.UpdateRawFromPivot(pivotPath, rawPath, rawSheetName, rawHeaderRow1Based, rawAccountNameCol, rawAccountCodeCol, outputPath); err != nil {
		return "", err
	}
	return fmt.Sprintf("原始表已更新并保存到: %s", outputPath), nil
}

// ReadFileData 读取完整文件数据（支持 CSV 和 XLSX）
func (a *App) ReadFileData(filePath string) (*FileData, error) {
	return common.ReadFileData(filePath)
}

// FullJoinFiles 全连接两个文件
func (a *App) FullJoinFiles(file1Path, file2Path, joinColumn1, joinColumn2 string) (*JoinResult, error) {
	return api_db_check.FullJoinFiles(file1Path, file2Path, joinColumn1, joinColumn2)
}

// SaveJoinResult 保存连接结果到文件
func (a *App) SaveJoinResult(result *JoinResult, filePath string) error {
	return common.SaveJoinResult(result, filePath)
}

// FullJoinAndSave 全连接两个文件并保存结果
func (a *App) FullJoinAndSave(file1Path, file2Path, joinColumn1, joinColumn2, savePath string) (string, error) {
	// 执行全连接
	result, err := api_db_check.FullJoinFiles(file1Path, file2Path, joinColumn1, joinColumn2)
	if err != nil {
		return "", err
	}

	// 保存结果
	if err := common.SaveJoinResult(result, savePath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	return fmt.Sprintf("连接成功！结果已保存到: %s\n包含 %d 列，%d 行", savePath, len(result.Headers), len(result.Rows)), nil
}

// FullJoinAndSaveWithTimeConversion 全连接两个文件并保存结果（带时间格式转换）
func (a *App) FullJoinAndSaveWithTimeConversion(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2, savePath string) (string, error) {
	// 执行全连接（带时间格式转换）
	result, err := a.FullJoinFilesWithTimeConversion(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2)
	if err != nil {
		return "", err
	}

	// 保存结果
	if err := common.SaveJoinResult(result, savePath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	return fmt.Sprintf("连接成功！结果已保存到: %s\n包含 %d 列，%d 行", savePath, len(result.Headers), len(result.Rows)), nil
}

// FullJoinAndSaveWithPreprocessing 全连接两个文件并保存结果（带时间格式转换和列映射）
func (a *App) FullJoinAndSaveWithPreprocessing(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2, statusColumn1, statusColumn2, typeColumn1, typeColumn2, savePath string, enableMapping1, enableMapping2 bool) (string, error) {
	// 执行全连接（带预处理）
	result, err := a.FullJoinFilesWithPreprocessing(file1Path, file2Path, joinColumn1, joinColumn2, timeColumn1, timeColumn2, statusColumn1, statusColumn2, typeColumn1, typeColumn2, enableMapping1, enableMapping2)
	if err != nil {
		return "", err
	}

	// 保存结果
	if err := common.SaveJoinResult(result, savePath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	return fmt.Sprintf("连接成功！结果已保存到: %s\n包含 %d 列，%d 行", savePath, len(result.Headers), len(result.Rows)), nil
}

// ConvertCsvToXlsx 将CSV文件转换为XLSX文件
func (a *App) ConvertCsvToXlsx(csvPath, xlsxPath string) (string, error) {
	if err := file_converter.ConvertCsvToXlsx(csvPath, xlsxPath); err != nil {
		return "", err
	}
	return fmt.Sprintf("转换成功！文件已保存到: %s", xlsxPath), nil
}

// GetXlsxSheetNames 获取 XLSX 文件中的所有工作表名称
func (a *App) GetXlsxSheetNames(xlsxPath string) ([]string, error) {
	return common.GetXlsxSheetNames(xlsxPath)
}

// ConvertXlsxToCsv 将XLSX文件转换为CSV文件
// sheetName: 要转换的工作表名称，如果为空则转换第一个工作表
// isRefundData: 是否为退款数据转换（是则把交易时间转为 yyyy-mm-dd，交易状态设为 Completed）
// timeColumn: 交易时间列名，默认 transactionTime
// statusColumn: 交易状态列名，默认 status
func (a *App) ConvertXlsxToCsv(xlsxPath, csvPath string, sheetName string, isRefundData bool, timeColumn, statusColumn string) (string, error) {
	if err := file_converter.ConvertXlsxToCsv(xlsxPath, csvPath, sheetName, isRefundData, timeColumn, statusColumn); err != nil {
		return "", err
	}
	return fmt.Sprintf("转换成功！文件已保存到: %s", csvPath), nil
}

// BatchConvertCsvToXlsx 批量将文件夹中的CSV文件转换为XLSX文件
func (a *App) BatchConvertCsvToXlsx(inputFolder, outputFolder string) (string, error) {
	return file_converter.BatchConvertCsvToXlsx(inputFolder, outputFolder)
}

// MergeCsvFiles 合并多个CSV文件为一个文件
func (a *App) MergeCsvFiles(inputFiles []string, outputPath string) (string, error) {
	return file_converter.MergeCsvFiles(inputFiles, outputPath)
}

// MergeCsvFilesFromFolder 合并指定文件夹内所有CSV文件为一个文件
func (a *App) MergeCsvFilesFromFolder(folderPath, outputPath string) (string, error) {
	return file_converter.MergeCsvFilesFromFolder(folderPath, outputPath)
}

// MergeFilesByColumn 根据指定列合并多个文件
func (a *App) MergeFilesByColumn(inputFiles []string, keyColumn string, outputPath string) (string, error) {
	return file_converter.MergeFilesByColumn(inputFiles, keyColumn, outputPath)
}

// DetectAnomalousTransactions 检测异常交易
func (a *App) DetectAnomalousTransactions(inputFile string, groupColumn string, timeColumn string, groupByType bool, intervalSeconds int, outputFile string) (string, error) {
	return anomaly_detection.DetectAnomalousTransactions(inputFile, groupColumn, timeColumn, groupByType, intervalSeconds, outputFile)
}

// ConvertTimezone 将文件中的时间列从源时区转换为目标时区
func (a *App) ConvertTimezone(inputFile, timeColumn, sourceTimezone, targetTimezone, outputPath string) (string, error) {
	return file_converter.ConvertTimezone(inputFile, timeColumn, sourceTimezone, targetTimezone, outputPath)
}

// CalculateExchangeRate 计算汇率
func (a *App) CalculateExchangeRate(
	transactionFile, rateFile string,
	transactionAmountField, transactionCurrencyField, transactionTimeField, billAmountField string,
	rateDateColumn, outputPath string,
) (*tool.CalculateExchangeRateResult, error) {
	return tool.CalculateExchangeRate(
		transactionFile, rateFile,
		transactionAmountField, transactionCurrencyField, transactionTimeField, billAmountField,
		rateDateColumn, outputPath,
	)
}

// CalculateTransactionStatistics 计算交易统计
func (a *App) CalculateTransactionStatistics(
	transactionFile string,
	amountField, typeField, statusField, emailField, timeField string,
	excludeStatuses, includeTypes []string,
	amountRangesJSON string,
	groupBy string,
) (*transaction_statistics.CalculateTransactionStatisticsResult, error) {
	return transaction_statistics.CalculateTransactionStatistics(
		transactionFile,
		amountField, typeField, statusField, emailField, timeField,
		excludeStatuses, includeTypes,
		amountRangesJSON,
		groupBy,
	)
}

// ExportStatisticsResult 导出统计结果
func (a *App) ExportStatisticsResult(results []transaction_statistics.StatisticsItem, outputPath string) error {
	return transaction_statistics.ExportStatisticsResult(results, outputPath)
}

// ExportPivotedStatisticsResult 导出透视后的统计结果
func (a *App) ExportPivotedStatisticsResult(fileData *common.FileData, outputPath string) error {
	return file_converter.SaveFileData(fileData, outputPath)
}

// ExportMultiTableStatisticsResult 导出多个表的统计结果
func (a *App) ExportMultiTableStatisticsResult(tablesData map[string]common.FileData, outputPath string) error {
	// 转换map[string]common.FileData为map[string]*common.FileData
	tablesDataPtr := make(map[string]*common.FileData)
	for k, v := range tablesData {
		// 创建副本以避免引用问题
		headers := make([]string, len(v.Headers))
		copy(headers, v.Headers)
		rows := make([][]string, len(v.Rows))
		for i, row := range v.Rows {
			rows[i] = make([]string, len(row))
			copy(rows[i], row)
		}
		tablesDataPtr[k] = &common.FileData{
			Headers: headers,
			Rows:    rows,
		}
	}
	return file_converter.SaveMultiTableData(tablesDataPtr, outputPath)
}

// SaveBase64Image 保存base64编码的图片
func (a *App) SaveBase64Image(base64Data, filePath string) error {
	return common.SaveBase64Image(base64Data, filePath)
}
