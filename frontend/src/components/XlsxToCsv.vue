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

      <div class="form-group" v-if="data.sheetNames.length > 0">
        <label>选择工作表</label>
        <select 
          v-model="data.selectedSheet" 
          class="sheet-select"
          :disabled="data.loading"
        >
          <option v-for="sheet in data.sheetNames" :key="sheet" :value="sheet">
            {{ sheet }}
          </option>
        </select>
        <small class="hint">检测到 {{ data.sheetNames.length }} 个工作表，请选择要转换的工作表</small>
      </div>

      <div class="form-group" v-if="data.sheetNames.length > 0">
        <label class="checkbox-label">
          <input type="checkbox" v-model="data.isRefundData" :disabled="data.loading" />
          是否为退款数据转换
        </label>
        <small class="hint">勾选后会将交易时间转为 yyyy-mm-dd，交易状态统一为 Completed，再导出 CSV</small>
      </div>
      <template v-if="data.isRefundData">
        <div class="form-group">
          <label>交易时间列名</label>
          <input 
            type="text" 
            v-model="data.timeColumn" 
            placeholder="transactionTime"
            class="file-input"
            :disabled="data.loading"
          />
          <small class="hint">默认：transactionTime</small>
        </div>
        <div class="form-group">
          <label>交易状态列名</label>
          <input 
            type="text" 
            v-model="data.statusColumn" 
            placeholder="status"
            class="file-input"
            :disabled="data.loading"
          />
          <small class="hint">默认：status（转换后该列将全部设为 Completed）</small>
        </div>
      </template>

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
import { OpenFileDialog, SaveFileDialog, ConvertXlsxToCsv, GetXlsxSheetNames } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFile: '',
  outputPath: '',
  loading: false,
  error: '',
  successMessage: '',
  sheetNames: [],
  selectedSheet: '',
  detectingSheets: false,
  isRefundData: false,
  timeColumn: 'transactionTime',
  statusColumn: 'status'
})

function goBack() {
  router.push('/file-converter')
}

async function selectInputFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.inputFile = result
      data.sheetNames = []
      data.selectedSheet = ''
      data.error = ''
      
      // 如果输出路径为空，自动设置默认路径
      if (!data.outputPath) {
        const pathParts = result.split(/[/\\]/)
        const fileName = pathParts[pathParts.length - 1]
        const baseName = fileName.replace(/\.xlsx?$/i, '')
        const dir = result.substring(0, result.lastIndexOf(pathParts[pathParts.length - 1]))
        data.outputPath = dir + baseName + '.csv'
      }
      
      // 检测是否是 XLSX 文件，如果是则获取工作表列表
      if (/\.xlsx?$/i.test(result)) {
        await detectSheetNames(result)
      }
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function detectSheetNames(filePath) {
  data.detectingSheets = true
  try {
    const sheets = await GetXlsxSheetNames(filePath)
    data.sheetNames = sheets
    if (sheets.length > 0) {
      data.selectedSheet = sheets[0] // 默认选择第一个工作表
    }
  } catch (err) {
    // 如果获取工作表列表失败，不影响转换（将使用第一个工作表）
    console.warn('获取工作表列表失败:', err)
    data.sheetNames = []
    data.selectedSheet = ''
  } finally {
    data.detectingSheets = false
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

  // 如果是 XLSX 文件且有多个工作表，但没有选择工作表
  if (/\.xlsx?$/i.test(data.inputFile) && data.sheetNames.length > 0 && !data.selectedSheet) {
    data.error = '请先选择要转换的工作表'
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

    // 传递选中的工作表名称（如果是 XLSX 文件）及退款数据选项
    const sheetName = /\.xlsx?$/i.test(data.inputFile) ? data.selectedSheet : ''
    const timeCol = (data.timeColumn || '').trim() || 'transactionTime'
    const statusCol = (data.statusColumn || '').trim() || 'status'
    const message = await ConvertXlsxToCsv(data.inputFile, outputPath, sheetName, data.isRefundData, timeCol, statusCol)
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

.sheet-select {
  width: 100%;
  padding: 0.75rem;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}

.sheet-select:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.sheet-select option {
  background-color: #2a3a4f;
  color: #fff;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.checkbox-label input[type="checkbox"] {
  width: auto;
  cursor: pointer;
}

.action-buttons {
  margin-top: 2rem;
}
</style>
