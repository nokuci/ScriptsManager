package common

// FileData 文件数据结构
type FileData struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

// JoinResult 连接结果
type JoinResult struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}
