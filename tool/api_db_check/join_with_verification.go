package api_db_check

import (
	"fmt"
	"strings"

	"interlace-webhook-check/tool/common"
)

// FullJoinDataWithVerification 对内存中的数据进行全连接（带核对列）
// 列顺序：A文件所有列 + 核对列（状态相等、类型相等）+ B文件所有列
// enableMapping1: 文件1是否启用转换（如果启用，比较转换后的值；否则比较原始值）
// enableMapping2: 文件2是否启用转换（如果启用，比较转换后的值；否则比较原始值）
func FullJoinDataWithVerification(data1, data2 *common.FileData, joinColumn1, joinColumn2, statusColumn1, statusColumn2, typeColumn1, typeColumn2 string, enableMapping1, enableMapping2 bool) (*common.JoinResult, error) {
	// 查找连接列的索引
	col1Index := -1
	for i, h := range data1.Headers {
		if h == joinColumn1 {
			col1Index = i
			break
		}
	}
	if col1Index == -1 {
		return nil, fmt.Errorf("第一个文件中未找到列: %s", joinColumn1)
	}

	col2Index := -1
	for i, h := range data2.Headers {
		if h == joinColumn2 {
			col2Index = i
			break
		}
	}
	if col2Index == -1 {
		return nil, fmt.Errorf("第二个文件中未找到列: %s", joinColumn2)
	}

	// 查找状态列和类型列的索引
	status1Index := -1
	for i, h := range data1.Headers {
		if h == statusColumn1 {
			status1Index = i
			break
		}
	}
	if status1Index == -1 {
		return nil, fmt.Errorf("第一个文件中未找到状态列: %s", statusColumn1)
	}

	status2Index := -1
	for i, h := range data2.Headers {
		if h == statusColumn2 {
			status2Index = i
			break
		}
	}
	if status2Index == -1 {
		return nil, fmt.Errorf("第二个文件中未找到状态列: %s", statusColumn2)
	}

	type1Index := -1
	for i, h := range data1.Headers {
		if h == typeColumn1 {
			type1Index = i
			break
		}
	}
	if type1Index == -1 {
		return nil, fmt.Errorf("第一个文件中未找到类型列: %s", typeColumn1)
	}

	type2Index := -1
	for i, h := range data2.Headers {
		if h == typeColumn2 {
			type2Index = i
			break
		}
	}
	if type2Index == -1 {
		return nil, fmt.Errorf("第二个文件中未找到类型列: %s", typeColumn2)
	}

	// 创建列映射器（用于获取转换后的值）
	mapper := NewColumnMapper()

	// 构建结果表头：A文件所有列 + 核对列 + B文件所有列
	resultHeaders := make([]string, 0)
	headerSet := make(map[string]bool) // 用于跟踪已使用的列名

	// 添加第一个文件的所有列（保留所有列，包括连接列、状态列、类型列）
	for _, h := range data1.Headers {
		headerName := h
		// 如果列名已存在，添加后缀
		if headerSet[headerName] {
			headerName = h + "_1"
		}
		headerSet[headerName] = true
		resultHeaders = append(resultHeaders, headerName)
	}

	// 添加核对列
	resultHeaders = append(resultHeaders, "状态相等", "类型相等")
	headerSet["状态相等"] = true
	headerSet["类型相等"] = true

	// 添加第二个文件的所有列（保留所有列，包括连接列、状态列、类型列）
	for _, h := range data2.Headers {
		headerName := h
		// 如果列名已存在，添加后缀
		if headerSet[headerName] {
			headerName = h + "_2"
		}
		headerSet[headerName] = true
		resultHeaders = append(resultHeaders, headerName)
	}

	// 创建索引映射：第二个文件的值 -> 行索引列表
	valueToRows2 := make(map[string][]int)
	for i, row := range data2.Rows {
		if col2Index < len(row) {
			key := row[col2Index]
			valueToRows2[key] = append(valueToRows2[key], i)
		}
	}

	// 创建第二个文件已使用的行标记
	usedRows2 := make(map[int]bool)

	// 执行全连接
	resultRows := make([][]string, 0)

	// 处理第一个文件的所有行
	for _, row1 := range data1.Rows {
		if col1Index >= len(row1) {
			continue
		}
		key1 := row1[col1Index]

		// 获取第一个文件的状态和类型值（转换后的或原始的）
		status1Value := ""
		if status1Index < len(row1) {
			status1Value = mapper.GetMappedStatusValue(row1[status1Index], enableMapping1)
		}
		type1Value := ""
		if type1Index < len(row1) {
			type1Value = mapper.GetMappedTypeValue(row1[type1Index], enableMapping1)
		}

		// 构建结果行：第一个文件的所有列
		resultRow := make([]string, 0)

		// 添加第一个文件的所有列（保留所有列，包括连接列、状态列、类型列）
		for _, val := range row1 {
			resultRow = append(resultRow, val)
		}

		// 确保行有足够的列（补齐缺失的列）
		for len(resultRow) < len(data1.Headers) {
			resultRow = append(resultRow, "")
		}

		// 查找匹配的行
		matchedRows2, exists := valueToRows2[key1]
		if exists && len(matchedRows2) > 0 {
			// 有匹配：为每个匹配行创建一行
			for _, row2Idx := range matchedRows2 {
				row2 := data2.Rows[row2Idx]
				usedRows2[row2Idx] = true

				newRow := make([]string, len(resultRow))
				copy(newRow, resultRow)

				// 获取第二个文件的状态和类型值（转换后的或原始的）
				status2Value := ""
				if status2Index < len(row2) {
					status2Value = mapper.GetMappedStatusValue(row2[status2Index], enableMapping2)
				}
				type2Value := ""
				if type2Index < len(row2) {
					type2Value = mapper.GetMappedTypeValue(row2[type2Index], enableMapping2)
				}

				// 添加核对列：状态相等和类型相等
				// 比较时去除前后空格，忽略大小写
				status1Trimmed := strings.TrimSpace(status1Value)
				status2Trimmed := strings.TrimSpace(status2Value)
				statusEqual := "False"
				if strings.EqualFold(status1Trimmed, status2Trimmed) {
					statusEqual = "True"
				}

				type1Trimmed := strings.TrimSpace(type1Value)
				type2Trimmed := strings.TrimSpace(type2Value)
				typeEqual := "False"
				if strings.EqualFold(type1Trimmed, type2Trimmed) {
					typeEqual = "True"
				}
				newRow = append(newRow, statusEqual, typeEqual)

				// 添加第二个文件的所有列（保留所有列，包括连接列、状态列、类型列）
				for i := 0; i < len(data2.Headers); i++ {
					if i < len(row2) {
						newRow = append(newRow, row2[i])
					} else {
						newRow = append(newRow, "")
					}
				}
				resultRows = append(resultRows, newRow)
			}
		} else {
			// 无匹配：只添加第一个文件的数据，第二个文件的列为空
			newRow := make([]string, len(resultRow))
			copy(newRow, resultRow)
			// 添加核对列（都为 False，因为没有匹配）
			newRow = append(newRow, "False", "False")
			// 添加第二个文件的所有列（都为空）
			for range data2.Headers {
				newRow = append(newRow, "")
			}
			resultRows = append(resultRows, newRow)
		}
	}

	// 处理第二个文件中未匹配的行
	for i, row2 := range data2.Rows {
		if !usedRows2[i] && col2Index < len(row2) {
			// 构建结果行：第一个文件的所有列都为空 + 核对列 + 第二个文件的所有列
			resultRow := make([]string, 0)

			// 第一个文件的所有列都为空
			for range data1.Headers {
				resultRow = append(resultRow, "")
			}

			// 添加核对列（都为 False，因为没有匹配）
			resultRow = append(resultRow, "False", "False")

			// 添加第二个文件的所有列（保留所有列，包括连接列、状态列、类型列）
			for i := 0; i < len(data2.Headers); i++ {
				if i < len(row2) {
					resultRow = append(resultRow, row2[i])
				} else {
					resultRow = append(resultRow, "")
				}
			}

			resultRows = append(resultRows, resultRow)
		}
	}

	return &common.JoinResult{
		Headers: resultHeaders,
		Rows:    resultRows,
	}, nil
}
