package api_db_check

import (
	"fmt"

	"interlace-webhook-check/tool/common"
)

// ColumnMapper 列值映射器
type ColumnMapper struct {
	// 状态映射规则
	StatusMapping map[string]string
	// 类型映射规则
	TypeMapping map[string]string
}

// NewColumnMapper 创建列值映射器
func NewColumnMapper() *ColumnMapper {
	return &ColumnMapper{
		StatusMapping: map[string]string{
			"Closed": "Completed",
			"Fail":   "Failed",
		},
		TypeMapping: map[string]string{
			"Credit": "Refund",
		},
	}
}

// GetMappedStatusValue 获取映射后的状态值（如果启用转换）
func (cm *ColumnMapper) GetMappedStatusValue(value string, enableMapping bool) string {
	if !enableMapping {
		return value
	}
	if mappedValue, exists := cm.StatusMapping[value]; exists {
		return mappedValue
	}
	return value
}

// GetMappedTypeValue 获取映射后的类型值（如果启用转换）
func (cm *ColumnMapper) GetMappedTypeValue(value string, enableMapping bool) string {
	if !enableMapping {
		return value
	}
	if mappedValue, exists := cm.TypeMapping[value]; exists {
		return mappedValue
	}
	return value
}

// MapStatusColumn 映射状态列的值
func (cm *ColumnMapper) MapStatusColumn(data *common.FileData, columnName string) error {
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

	// 映射每一行的状态值
	for i, row := range data.Rows {
		if colIndex < len(row) {
			originalValue := row[colIndex]
			// 如果存在映射规则，则替换
			if mappedValue, exists := cm.StatusMapping[originalValue]; exists {
				// 确保行有足够的列
				for len(row) <= colIndex {
					row = append(row, "")
				}
				row[colIndex] = mappedValue
				data.Rows[i] = row
			}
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

// MapTypeColumn 映射类型列的值
func (cm *ColumnMapper) MapTypeColumn(data *common.FileData, columnName string) error {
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

	// 映射每一行的类型值
	for i, row := range data.Rows {
		if colIndex < len(row) {
			originalValue := row[colIndex]
			// 如果存在映射规则，则替换
			if mappedValue, exists := cm.TypeMapping[originalValue]; exists {
				// 确保行有足够的列
				for len(row) <= colIndex {
					row = append(row, "")
				}
				row[colIndex] = mappedValue
				data.Rows[i] = row
			}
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
