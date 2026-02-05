package common

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// SaveBase64Image 将base64编码的图片保存为文件
func SaveBase64Image(base64Data, filePath string) error {
	// 移除data:image/png;base64,前缀（如果存在）
	data := base64Data
	if idx := strings.Index(base64Data, ","); idx != -1 {
		data = base64Data[idx+1:]
	}

	// 解码base64数据
	imageData, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Errorf("解码base64数据失败: %v", err)
	}

	// 创建文件
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	// 写入文件
	_, err = file.Write(imageData)
	if err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	return nil
}
