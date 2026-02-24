<template>
  <main class="detection-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>异常交易判断</h2>
    </div>
    <p class="description">根据时间间隔识别连续发生的异常交易，支持按卡号或类型分组</p>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>交易文件</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.inputFile" 
            placeholder="选择交易文件或输入文件路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectInputFile" :disabled="data.loading">
            选择文件
          </button>
        </div>
        <button 
          class="btn btn-secondary btn-small" 
          @click="readHeaders" 
          :disabled="data.loading || !data.inputFile"
          style="margin-top: 0.5rem;"
        >
          读取表头
        </button>
        <div class="headers-display" v-if="data.headers.length > 0">
          <small class="hint">可用列 ({{ data.headers.length }} 列):</small>
          <div class="headers-list">
            <span class="header-tag" v-for="(header, index) in data.headers" :key="index">
              {{ header || '(空)' }}
            </span>
          </div>
        </div>
      </div>

      <div class="form-group" v-if="data.headers.length > 0">
        <label class="section-title">分组方式</label>
        <div class="radio-group">
          <label class="radio-label">
            <input 
              type="radio" 
              v-model="data.groupByType" 
              :value="false"
              :disabled="data.loading"
            />
            <span>按卡号分组</span>
          </label>
          <label class="radio-label">
            <input 
              type="radio" 
              v-model="data.groupByType" 
              :value="true"
              :disabled="data.loading"
            />
            <span>按类型分组</span>
          </label>
        </div>
      </div>

      <div class="form-group" v-if="data.headers.length > 0">
        <label>{{ data.groupByType ? '类型列' : '卡号列' }} <span class="required">*</span></label>
        <select 
          v-model="data.groupColumn" 
          class="select-column"
          :disabled="data.loading"
        >
          <option value="">-- 请选择{{ data.groupByType ? '类型' : '卡号' }}列 --</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引: {{ index }})
          </option>
        </select>
        <small class="hint">{{ data.groupByType ? '选择包含交易类型的列' : '选择包含卡号的列' }}</small>
      </div>

      <div class="form-group" v-if="data.headers.length > 0">
        <label>交易时间列 <span class="required">*</span></label>
        <select 
          v-model="data.timeColumn" 
          class="select-column"
          :disabled="data.loading"
        >
          <option value="">-- 请选择交易时间列 --</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引: {{ index }})
          </option>
        </select>
        <small class="hint">选择包含交易时间的列</small>
      </div>

      <div class="form-group">
        <label>时间间隔（秒） <span class="required">*</span></label>
        <input 
          type="number" 
          v-model.number="data.intervalSeconds" 
          placeholder="例如: 60"
          class="file-input"
          :disabled="data.loading"
          min="1"
        />
        <small class="hint">检查每笔订单前后是否有其他订单在此间隔内（默认: 60秒）</small>
      </div>

      <div class="form-group">
        <label>输出路径</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.outputFile" 
            placeholder="选择输出路径或输入路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-secondary" @click="selectOutputFile" :disabled="data.loading">
            选择路径
          </button>
        </div>
        <small class="hint">输出文件路径（支持 CSV 或 XLSX 格式）</small>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-convert" 
          @click="detectAnomalies" 
          :disabled="data.loading || !canDetect()"
        >
          {{ data.loading ? '检测中...' : '开始检测' }}
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, SaveFileDialog, ReadFileHeaders, DetectAnomalousTransactions } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFile: '',
  headers: [],
  groupByType: false,
  groupColumn: '',
  timeColumn: '',
  intervalSeconds: 60,
  outputFile: '',
  loading: false,
  error: '',
  successMessage: ''
})

function goHome() {
  router.push('/')
}

// 从路径取所在目录（用于默认输出路径）
function getDir(pathStr) {
  const s = pathStr.replace(/[/\\]+$/, '')
  const sep = pathStr.includes('\\') ? '\\' : '/'
  const idx = Math.max(s.lastIndexOf('\\'), s.lastIndexOf('/'))
  if (idx <= 0) return s || pathStr
  return s.substring(0, idx)
}

// 默认输出路径：输入路径下的 anomaly_detection_result.csv
function defaultOutputPath(inputPath) {
  const s = (inputPath || '').replace(/[/\\]+$/, '')
  const sep = (inputPath || '').includes('\\') ? '\\' : '/'
  const ext = inputPath.match(/\.[^.]+$/) ? inputPath.match(/\.[^.]+$/)[0] : '.csv'
  const baseName = inputPath.replace(/\.[^.]+$/, '')
  return baseName + '_anomaly_detection' + ext
}

async function selectInputFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.inputFile = result
      if (!data.outputFile) {
        data.outputFile = defaultOutputPath(result)
      }
      data.error = ''
      data.successMessage = ''
      // 自动读取表头
      await readHeaders()
    }
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `选择文件失败: ${errMsg}`
  }
}

async function readHeaders() {
  if (!data.inputFile) {
    data.error = '请先选择文件'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    const headers = await ReadFileHeaders(data.inputFile)
    data.headers = headers || []
    if (data.headers.length === 0) {
      data.error = '文件没有表头或文件为空'
    }
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `读取表头失败: ${errMsg}`
  } finally {
    data.loading = false
  }
}

async function selectOutputFile() {
  try {
    const defaultName = data.inputFile ? defaultOutputPath(data.inputFile).split(/[/\\]/).pop() : 'anomaly_detection_result.csv'
    const result = await SaveFileDialog(defaultName)
    if (result) {
      data.outputFile = result
      data.error = ''
    }
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `选择输出路径失败: ${errMsg}`
  }
}

function canDetect() {
  return data.inputFile && 
         data.groupColumn && 
         data.timeColumn && 
         data.intervalSeconds > 0 && 
         data.outputFile
}

async function detectAnomalies() {
  if (!data.inputFile) {
    data.error = '请选择输入文件'
    return
  }

  if (!data.groupColumn) {
    data.error = `请选择${data.groupByType ? '类型' : '卡号'}列`
    return
  }

  if (!data.timeColumn) {
    data.error = '请选择交易时间列'
    return
  }

  if (!data.intervalSeconds || data.intervalSeconds <= 0) {
    data.error = '请输入有效的时间间隔（大于0的整数）'
    return
  }

  // 输出路径为空时，默认使用输入文件所在目录下的结果文件
  if (!data.outputFile.trim()) {
    data.outputFile = defaultOutputPath(data.inputFile)
  }
  if (!data.outputFile.trim()) {
    data.error = '请选择输出路径'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    const message = await DetectAnomalousTransactions(
      data.inputFile,
      data.groupColumn,
      data.timeColumn,
      data.groupByType,
      data.intervalSeconds,
      data.outputFile
    )
    data.successMessage = message
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `检测失败: ${errMsg}`
  } finally {
    data.loading = false
  }
}
</script>

<style scoped>
.detection-page {
  padding: 2rem;
  max-width: 900px;
  margin: 0 auto;
  min-height: 100vh;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
}

.header-bar {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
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

.description {
  color: #aaa;
  margin-bottom: 2rem;
  text-align: center;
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

.section-title {
  font-size: 16px;
  margin-bottom: 1rem;
}

.required {
  color: #ff4444;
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

.select-column {
  width: 100%;
  padding: 0.75rem;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
}

.select-column:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.select-column option {
  background-color: #2a3a4f;
  color: #fff;
}

.hint {
  display: block;
  color: #aaa;
  font-size: 12px;
  margin-top: 0.5rem;
}

.headers-display {
  margin-top: 1rem;
}

.headers-list {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}

.header-tag {
  background-color: rgba(102, 126, 234, 0.3);
  color: #fff;
  padding: 0.25rem 0.75rem;
  border-radius: 4px;
  font-size: 12px;
}

.radio-group {
  display: flex;
  gap: 2rem;
  margin-top: 0.5rem;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #fff;
  cursor: pointer;
}

.radio-label input[type="radio"] {
  cursor: pointer;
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

.btn-small {
  padding: 0.5rem 1rem;
  font-size: 12px;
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
