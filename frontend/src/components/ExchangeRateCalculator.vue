<template>
  <main class="calculator-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>汇率计算</h2>
    </div>
    <p class="description">根据交易时间和货币，计算实汇金额和汇率差</p>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>交易文件</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.transactionFile" 
            placeholder="选择交易文件或输入文件路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectTransactionFile" :disabled="data.loading">
            选择文件
          </button>
        </div>
        <button 
          class="btn btn-secondary btn-small" 
          @click="readTransactionHeaders" 
          :disabled="data.loading || !data.transactionFile"
          style="margin-top: 0.5rem;"
        >
          读取表头
        </button>
        <div class="headers-display" v-if="data.transactionHeaders.length > 0">
          <small class="hint">可用列 ({{ data.transactionHeaders.length }} 列):</small>
          <div class="headers-list">
            <span class="header-tag" v-for="(header, index) in data.transactionHeaders" :key="index">
              {{ header || '(空)' }}
            </span>
          </div>
        </div>
      </div>

      <div class="form-group">
        <label>汇率文件</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.rateFile" 
            placeholder="选择汇率文件或输入文件路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectRateFile" :disabled="data.loading">
            选择文件
          </button>
        </div>
        <small class="hint">汇率文件应包含日期列和各币种汇率列</small>
      </div>

      <div class="form-group" v-if="data.transactionHeaders.length > 0">
        <label class="section-title">选择字段 <span class="required">*</span></label>
        <div class="field-selector-single">
          <div class="field-row">
            <div class="field-label-group">
              <label>交易货币列 <span class="required">*</span></label>
              <small class="field-hint">选择包含币种代码的列（如：USD, PHP, TWD等）</small>
            </div>
            <select 
              v-model="data.transactionCurrencyField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易货币列 --</option>
              <option v-for="(header, index) in data.transactionHeaders" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>交易金额列 <span class="required">*</span></label>
              <small class="field-hint">选择包含交易金额数字的列（如：100.50, 2000等）</small>
            </div>
            <select 
              v-model="data.transactionAmountField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易金额列 --</option>
              <option v-for="(header, index) in data.transactionHeaders" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>交易时间列 <span class="required">*</span></label>
              <small class="field-hint">选择包含交易时间的列（如：2025-12-01T11:31:41Z）</small>
            </div>
            <select 
              v-model="data.transactionTimeField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易时间列 --</option>
              <option v-for="(header, index) in data.transactionHeaders" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>账单金额列 <span class="required">*</span></label>
              <small class="field-hint">选择包含账单金额数字的列（如：100.50, 2000等）</small>
            </div>
            <select 
              v-model="data.billAmountField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择账单金额列 --</option>
              <option v-for="(header, index) in data.transactionHeaders" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>
        </div>
      </div>

      <div class="form-group">
        <label>汇率文件日期列</label>
        <input 
          type="text" 
          v-model="data.rateDateColumn" 
          placeholder="默认: 日期"
          class="file-input"
          :disabled="data.loading"
        />
        <small class="hint">汇率文件中的日期列名，默认: 日期</small>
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
        <small class="hint">如果不选择输出路径，将使用交易文件所在目录</small>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-calculate" 
          @click="calculateExchangeRate" 
          :disabled="data.loading || !data.transactionFile || !data.rateFile || !data.transactionAmountField || !data.transactionCurrencyField || !data.transactionTimeField || !data.billAmountField"
        >
          {{ data.loading ? '计算中...' : '开始计算' }}
        </button>
      </div>
    </div>

    <!-- 运行日志窗口 -->
    <div class="log-section" v-show="data.logs.length > 0 || data.loading">
      <div class="log-header">
        <h3>运行日志</h3>
        <button class="btn btn-small btn-clear" @click="clearLogs" :disabled="data.loading">
          清空日志
        </button>
      </div>
      <div class="log-content" ref="logContainer">
        <div v-if="data.logs.length === 0 && data.loading" class="log-info">
          [INFO] 正在初始化...
        </div>
        <div 
          v-for="(log, index) in data.logs" 
          :key="index" 
          :class="getLogClass(log)"
        >
          {{ log }}
        </div>
        <div v-if="data.loading && data.logs.length > 0" class="log-info">
          [INFO] 处理中...
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive, ref, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, SaveFileDialog, ReadFileHeaders, CalculateExchangeRate } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  transactionFile: '',
  rateFile: '',
  transactionAmountField: '',
  transactionCurrencyField: '',
  transactionTimeField: '',
  billAmountField: '',
  rateDateColumn: '日期',
  outputPath: '',
  transactionHeaders: [],
  loading: false,
  error: '',
  successMessage: '',
  logs: []
})

const logContainer = ref(null)

function clearLogs() {
  data.logs = []
}

function getLogClass(log) {
  if (log.includes('[ERROR]')) {
    return 'log-error'
  } else if (log.includes('[WARN]')) {
    return 'log-warn'
  } else {
    return 'log-info'
  }
}

function scrollToBottom() {
  nextTick(() => {
    if (logContainer.value) {
      logContainer.value.scrollTop = logContainer.value.scrollHeight
    }
  })
}

function goHome() {
  router.push('/')
}

async function selectTransactionFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.transactionFile = result
      // 如果输出路径为空，自动设置默认路径
      if (!data.outputPath) {
        const pathParts = result.split(/[/\\]/)
        const fileName = pathParts[pathParts.length - 1]
        const baseName = fileName.replace(/\.(csv|xlsx)$/i, '')
        const dir = result.substring(0, result.lastIndexOf(pathParts[pathParts.length - 1]))
        const ext = fileName.match(/\.(csv|xlsx)$/i)?.[1] || 'csv'
        data.outputPath = dir + baseName + '_汇率计算.' + ext
      }
      data.error = ''
      data.transactionHeaders = []
      // 自动读取表头
      await readTransactionHeaders()
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function selectRateFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.rateFile = result
      data.error = ''
    }
  } catch (err) {
    data.error = `选择汇率文件失败: ${err.message}`
  }
}

async function readTransactionHeaders() {
  if (!data.transactionFile) {
    data.error = '请先选择交易文件'
    return
  }

  data.loading = true
  data.error = ''

  try {
    const headers = await ReadFileHeaders(data.transactionFile)
    data.transactionHeaders = headers
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
    data.transactionHeaders = []
  } finally {
    data.loading = false
  }
}

async function selectOutputPath() {
  try {
    const defaultName = data.transactionFile 
      ? data.transactionFile.replace(/\.(csv|xlsx)$/i, '_汇率计算.$1')
      : 'exchange_rate_result.csv'
    const result = await SaveFileDialog(defaultName)
    if (result) {
      data.outputPath = result
      data.error = ''
    }
  } catch (err) {
    data.error = `选择输出路径失败: ${err.message}`
  }
}

async function calculateExchangeRate() {
  if (!data.transactionFile) {
    data.error = '请先选择交易文件'
    return
  }

  if (!data.rateFile) {
    data.error = '请先选择汇率文件'
    return
  }

  if (!data.transactionAmountField || !data.transactionCurrencyField || !data.transactionTimeField || !data.billAmountField) {
    data.error = '请选择所有必需的字段'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''
  data.logs = ['[INFO] 开始汇率计算...']
  scrollToBottom()

  try {
    // 如果没有指定输出路径，使用默认路径
    let outputPath = data.outputPath
    if (!outputPath) {
      const pathParts = data.transactionFile.split(/[/\\]/)
      const fileName = pathParts[pathParts.length - 1]
      const baseName = fileName.replace(/\.(csv|xlsx)$/i, '')
      const dir = data.transactionFile.substring(0, data.transactionFile.lastIndexOf(pathParts[pathParts.length - 1]))
      const ext = fileName.match(/\.(csv|xlsx)$/i)?.[1] || 'csv'
      outputPath = dir + baseName + '_汇率计算.' + ext
    }

    const result = await CalculateExchangeRate(
      data.transactionFile,
      data.rateFile,
      data.transactionAmountField,
      data.transactionCurrencyField,
      data.transactionTimeField,
      data.billAmountField,
      data.rateDateColumn || '日期',
      outputPath
    )
    
    // 显示日志
    if (result && result.Logs && result.Logs.length > 0) {
      data.logs = result.Logs
      scrollToBottom()
    } else if (result && result.Logs) {
      // 如果后端返回了日志数组但为空，至少保留初始日志
      if (data.logs.length === 1 && data.logs[0] === '[INFO] 开始汇率计算...') {
        data.logs.push('[WARN] 后端未返回日志信息')
      }
    }
    
    // 显示成功消息
    if (result && result.Message) {
      data.successMessage = result.Message
    }
  } catch (err) {
    data.error = `汇率计算失败: ${err.message}`
    data.logs.push(`[ERROR] ${err.message}`)
    scrollToBottom()
  } finally {
    data.loading = false
  }
}
</script>

<style scoped>
.calculator-page {
  padding: 2rem;
  max-width: 1000px;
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
  text-align: center;
}

.description {
  color: #aaa;
  text-align: center;
  margin-bottom: 2rem;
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
  white-space: pre-line;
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

.select-column {
  width: 100%;
  padding: 0.75rem;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}

.select-column:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.select-column option {
  background-color: #1b2636;
  color: #fff;
}

.field-selector-single {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.field-row {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.field-label-group {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.field-label-group label {
  font-size: 14px;
  font-weight: 500;
  color: #fff;
}

.field-hint {
  font-size: 12px;
  color: #aaa;
  font-style: italic;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 1rem;
  color: #fff;
}

.hint {
  display: block;
  color: #aaa;
  font-size: 12px;
  margin-top: 0.5rem;
}

.required {
  color: #ff4444;
  font-weight: bold;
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
  background-color: rgba(33, 150, 243, 0.3);
  color: #64B5F6;
  padding: 0.25rem 0.75rem;
  border-radius: 4px;
  font-size: 13px;
  border: 1px solid rgba(33, 150, 243, 0.5);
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

.btn-calculate {
  background-color: #FF9800;
  color: white;
  padding: 0.75rem 2rem;
  font-size: 16px;
  width: 100%;
}

.btn-calculate:hover:not(:disabled) {
  background-color: #F57C00;
}

.action-buttons {
  margin-top: 2rem;
}

.log-section {
  background-color: rgba(255, 255, 255, 0.05);
  padding: 1.5rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  margin-top: 2rem;
  display: block;
}

.log-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.log-header h3 {
  color: #fff;
  margin: 0;
  font-size: 18px;
}

.btn-clear {
  background-color: #f44336;
  color: white;
}

.btn-clear:hover:not(:disabled) {
  background-color: #da190b;
}

.log-content {
  background-color: rgba(0, 0, 0, 0.3);
  border-radius: 5px;
  padding: 1rem;
  max-height: 400px;
  overflow-y: auto;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-content::-webkit-scrollbar {
  width: 8px;
}

.log-content::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 4px;
}

.log-content::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.3);
  border-radius: 4px;
}

.log-content::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.5);
}

.log-info {
  color: #64B5F6;
  margin-bottom: 0.25rem;
}

.log-warn {
  color: #FFB74D;
  margin-bottom: 0.25rem;
}

.log-error {
  color: #EF5350;
  margin-bottom: 0.25rem;
  font-weight: 500;
}

@media (max-width: 768px) {
  .field-selector {
    grid-template-columns: 1fr;
  }
}
</style>
