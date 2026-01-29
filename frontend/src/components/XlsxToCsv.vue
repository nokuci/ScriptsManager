<template>
  <main class="converter-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goBack">← 返回</button>
      <h2>XLSX转CSV</h2>
    </div>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>输入文件</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.inputFile" 
            placeholder="选择文件或输入文件路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectInputFile" :disabled="data.loading">
            选择文件
          </button>
        </div>
      </div>

      <div class="form-group">
        <label>输出路径</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.outputPath" 
            placeholder="选择输出路径或输入路径（默认使用输入路径）"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-secondary" @click="selectOutputPath" :disabled="data.loading">
            选择路径
          </button>
        </div>
        <small class="hint">如果不选择输出路径，将使用输入文件所在目录</small>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-convert" 
          @click="convertFile" 
          :disabled="data.loading || !data.inputFile"
        >
          {{ data.loading ? '转换中...' : '开始转换' }}
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, SaveFileDialog, ConvertXlsxToCsv } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFile: '',
  outputPath: '',
  loading: false,
  error: '',
  successMessage: ''
})

function goBack() {
  router.push('/file-converter')
}

async function selectInputFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.inputFile = result
      // 如果输出路径为空，自动设置默认路径
      if (!data.outputPath) {
        const pathParts = result.split(/[/\\]/)
        const fileName = pathParts[pathParts.length - 1]
        const baseName = fileName.replace(/\.xlsx?$/i, '')
        const dir = result.substring(0, result.lastIndexOf(pathParts[pathParts.length - 1]))
        data.outputPath = dir + baseName + '.csv'
      }
      data.error = ''
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function selectOutputPath() {
  try {
    const defaultName = data.inputFile 
      ? data.inputFile.replace(/\.xlsx?$/i, '.csv')
      : 'output.csv'
    const result = await SaveFileDialog(defaultName)
    if (result) {
      data.outputPath = result
      data.error = ''
    }
  } catch (err) {
    data.error = `选择输出路径失败: ${err.message}`
  }
}

async function convertFile() {
  if (!data.inputFile) {
    data.error = '请先选择输入文件'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    // 如果没有指定输出路径，使用默认路径
    let outputPath = data.outputPath
    if (!outputPath) {
      const pathParts = data.inputFile.split(/[/\\]/)
      const fileName = pathParts[pathParts.length - 1]
      const baseName = fileName.replace(/\.xlsx?$/i, '')
      const dir = data.inputFile.substring(0, data.inputFile.lastIndexOf(pathParts[pathParts.length - 1]))
      outputPath = dir + baseName + '.csv'
    }

    const message = await ConvertXlsxToCsv(data.inputFile, outputPath)
    data.successMessage = message
  } catch (err) {
    data.error = `转换失败: ${err.message}`
  } finally {
    data.loading = false
  }
}
</script>

<style scoped>
.converter-page {
  padding: 2rem;
  max-width: 800px;
  margin: 0 auto;
  min-height: 100vh;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
}

.header-bar {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 2rem;
}

.btn-back {
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.2);
  padding: 0.5rem 1rem;
  border-radius: 5px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-back:hover {
  background-color: rgba(255, 255, 255, 0.15);
  border-color: rgba(255, 255, 255, 0.3);
}

h2 {
  color: #fff;
  margin: 0;
  flex: 1;
}

.error-message {
  background-color: #ff4444;
  color: #fff;
  padding: 1rem;
  border-radius: 5px;
  margin-bottom: 1.5rem;
  text-align: center;
}

.success-message {
  background-color: #4CAF50;
  color: #fff;
  padding: 1rem;
  border-radius: 5px;
  margin-bottom: 1.5rem;
  text-align: center;
}

.form-section {
  background-color: rgba(255, 255, 255, 0.05);
  padding: 2rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  color: #fff;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.file-input-group {
  display: flex;
  gap: 0.5rem;
}

.file-input {
  flex: 1;
  padding: 0.75rem;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
}

.file-input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.file-input::placeholder {
  color: rgba(255, 255, 255, 0.5);
}

.hint {
  display: block;
  color: #aaa;
  font-size: 12px;
  margin-top: 0.5rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background-color: #4CAF50;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #45a049;
}

.btn-secondary {
  background-color: #2196F3;
  color: white;
}

.btn-secondary:hover:not(:disabled) {
  background-color: #0b7dda;
}

.btn-convert {
  background-color: #9C27B0;
  color: white;
  padding: 0.75rem 2rem;
  font-size: 16px;
  width: 100%;
}

.btn-convert:hover:not(:disabled) {
  background-color: #7B1FA2;
}

.action-buttons {
  margin-top: 2rem;
}
</style>
