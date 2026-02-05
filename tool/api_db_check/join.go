package api_db_check

import (
	"fmt"

	"interlace-webhook-check/tool/common"
)

// FullJoinFiles 全连接两个文件
// file1Path: 第一个文件路径
// file2Path: 第二个文件路径
// joinColumn1: 第一个文件的连接列名
// joinColumn2: 第二个文件的连接列名
func FullJoinFiles(file1Path, file2Path, joinColumn1, joinColumn2 string) (*common.JoinResult, error) {
	// 读取两个文件的数据
	data1, err := common.ReadFileData(file1Path)
	if err != nil {
		return nil, fmt.Errorf("读取第一个文件失败: %v", err)
	}

	data2, err := common.ReadFileData(file2Path)
	if err != nil {
		return nil, fmt.Errorf("读取第二个文件失败: %v", err)
	}

	// 使用内存数据进行连接
	return FullJoinData(data1, data2, joinColumn1, joinColumn2)
}

// FullJoinData 对内存中的数据进行全连接
func FullJoinData(data1, data2 *common.FileData, joinColumn1, joinColumn2 string) (*common.JoinResult, error) {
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

	// 处理列名冲突：如果连接列名相同，重命名第二个文件的列
	joinCol1Name := joinColumn1
	joinCol2Name := joinColumn2
	if joinColumn1 == joinColumn2 {
		joinCol2Name = joinColumn2 + "_2"
	}

	// 构建结果表头，处理列名冲突
	resultHeaders := make([]string, 0)
	headerSet := make(map[string]bool) // 用于跟踪已使用的列名

	// 添加第一个文件的所有列（除了连接列）
	for i, h := range data1.Headers {
		if i != col1Index {
			headerName := h
			// 如果列名已存在，添加后缀
			if headerSet[headerName] {
				headerName = h + "_1"
			}
			headerSet[headerName] = true
			resultHeaders = append(resultHeaders, headerName)
		}
	}
	// 添加两个连接列
	resultHeaders = append(resultHeaders, joinCol1Name, joinCol2Name)
	headerSet[joinCol1Name] = true
	headerSet[joinCol2Name] = true

	// 添加第二个文件的其他列，处理列名冲突
	for i, h := range data2.Headers {
		if i != col2Index {
			headerName := h
			// 如果列名已存在，添加后缀
			if headerSet[headerName] {
				headerName = h + "_2"
			}
			headerSet[headerName] = true
			resultHeaders = append(resultHeaders, headerName)
		}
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

		// 构建结果行：第一个文件的列（除了连接列）+ 连接列1 + 连接列2 + 第二个文件的列（除了连接列）
		resultRow := make([]string, 0)

		// 添加第一个文件的列（除了连接列）
		for i, val := range row1 {
			if i != col1Index {
				resultRow = append(resultRow, val)
			}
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
				// 添加两个连接列的值
				newRow = append(newRow, key1, row2[col2Index])
				// 添加第二个文件的其他列
				for i, val := range row2 {
					if i != col2Index {
						newRow = append(newRow, val)
					}
				}
				resultRows = append(resultRows, newRow)
			}
		} else {
			// 无匹配：只添加第一个文件的数据，第二个文件的列为空
			newRow := make([]string, len(resultRow))
			copy(newRow, resultRow)
			// 添加两个连接列的值（第二个为空）
			newRow = append(newRow, key1, "")
			// 添加第二个文件的其他列（都为空）
			for i := range data2.Headers {
				if i != col2Index {
					newRow = append(newRow, "")
				}
			}
			resultRows = append(resultRows, newRow)
		}
	}

	// 处理第二个文件中未匹配的行
	for i, row2 := range data2.Rows {
		if !usedRows2[i] && col2Index < len(row2) {
			// 构建结果行：第一个文件的列为空 + 连接列1（空）+ 连接列2 + 第二个文件的列（除了连接列）
			resultRow := make([]string, 0)

			// 第一个文件的列（除了连接列）都为空
			for j := range data1.Headers {
				if j != col1Index {
					resultRow = append(resultRow, "")
				}
			}
			// 添加两个连接列的值（第一个为空）
			resultRow = append(resultRow, "", row2[col2Index])
			// 添加第二个文件的其他列
			for j, val := range row2 {
				if j != col2Index {
					resultRow = append(resultRow, val)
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
