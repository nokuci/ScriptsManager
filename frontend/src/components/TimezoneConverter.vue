<template>
  <main class="converter-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goBack">← 返回</button>
      <h2>时区转换</h2>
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

      <div class="form-group" v-if="data.inputFile">
        <label>选择时间列 <span class="required">*</span></label>
        <div v-if="data.headers.length === 0" class="read-headers-prompt">
          <button 
            class="btn btn-secondary" 
            @click="readHeaders" 
            :disabled="data.loading || !data.inputFile"
          >
            读取表头
          </button>
          <small class="hint">请先读取文件表头，然后选择需要转换的时间列</small>
        </div>
        <div v-else>
          <select 
            v-model="data.timeColumn" 
            class="select-column"
            :disabled="data.loading"
          >
            <option value="">-- 请选择时间列 --</option>
            <option v-for="(header, index) in data.headers" :key="index" :value="header">
              {{ header || '(空)' }}
            </option>
          </select>
          <div class="headers-display" v-if="data.headers.length > 0">
            <small class="hint">可用列 ({{ data.headers.length }} 列):</small>
            <div class="headers-list">
              <span class="header-tag" v-for="(header, index) in data.headers" :key="index">
                {{ header || '(空)' }}
              </span>
            </div>
          </div>
          <button 
            class="btn btn-secondary btn-small" 
            @click="readHeaders" 
            :disabled="data.loading || !data.inputFile"
            style="margin-top: 0.5rem;"
          >
            重新读取表头
          </button>
        </div>
      </div>

      <div class="form-group">
        <label>源时区</label>
        <select 
          v-model="data.sourceTimezone" 
          class="select-column"
          :disabled="data.loading"
        >
          <option value="UTC">UTC (UTC+0)</option>
          <option value="Asia/Shanghai">Asia/Shanghai (UTC+8)</option>
          <option value="Asia/Bangkok">Asia/Bangkok (UTC+7)</option>
          <option value="America/New_York">America/New_York (UTC-5)</option>
          <option value="America/Los_Angeles">America/Los_Angeles (UTC-8)</option>
          <option value="Europe/London">Europe/London (UTC+0)</option>
          <option value="Europe/Paris">Europe/Paris (UTC+1)</option>
          <option value="Asia/Tokyo">Asia/Tokyo (UTC+9)</option>
          <option value="Asia/Seoul">Asia/Seoul (UTC+9)</option>
          <option value="Australia/Sydney">Australia/Sydney (UTC+10)</option>
        </select>
        <small class="hint">默认: UTC (UTC+0)</small>
      </div>

      <div class="form-group">
        <label>目标时区</label>
        <select 
          v-model="data.targetTimezone" 
          class="select-column"
          :disabled="data.loading"
        >
          <option value="UTC">UTC (UTC+0)</option>
          <option value="Asia/Shanghai" selected>Asia/Shanghai (UTC+8)</option>
          <option value="Asia/Bangkok">Asia/Bangkok (UTC+7)</option>
          <option value="America/New_York">America/New_York (UTC-5)</option>
          <option value="America/Los_Angeles">America/Los_Angeles (UTC-8)</option>
          <option value="Europe/London">Europe/London (UTC+0)</option>
          <option value="Europe/Paris">Europe/Paris (UTC+1)</option>
          <option value="Asia/Tokyo">Asia/Tokyo (UTC+9)</option>
          <option value="Asia/Seoul">Asia/Seoul (UTC+9)</option>
          <option value="Australia/Sydney">Australia/Sydney (UTC+10)</option>
        </select>
        <small class="hint">默认: Asia/Shanghai (UTC+8)</small>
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
          @click="convertTimezone" 
          :disabled="data.loading || !data.inputFile || !data.timeColumn"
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
import { OpenFileDialog, SaveFileDialog, ReadFileHeaders, ConvertTimezone } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFile: '',
  timeColumn: '',
  sourceTimezone: 'UTC',
  targetTimezone: 'Asia/Shanghai',
  outputPath: '',
  headers: [],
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
        const baseName = fileName.replace(/\.(csv|xlsx)$/i, '')
        const dir = result.substring(0, result.lastIndexOf(pathParts[pathParts.length - 1]))
        const ext = fileName.match(/\.(csv|xlsx)$/i)?.[1] || 'csv'
        data.outputPath = dir + baseName + '_时区转换.' + ext
      }
      data.error = ''
      data.headers = []
      data.timeColumn = ''
      // 自动读取表头
      await readHeaders()
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function readHeaders() {
  if (!data.inputFile) {
    data.error = '请先选择输入文件'
    return
  }

  data.loading = true
  data.error = ''

  try {
    const headers = await ReadFileHeaders(data.inputFile)
    data.headers = headers
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
    data.headers = []
  } finally {
    data.loading = false
  }
}

async function selectOutputPath() {
  try {
    const defaultName = data.inputFile 
      ? data.inputFile.replace(/\.(csv|xlsx)$/i, '_时区转换.$1')
      : 'output_timezone_converted.csv'
    const result = await SaveFileDialog(defaultName)
    if (result) {
      data.outputPath = result
      data.error = ''
    }
  } catch (err) {
    data.error = `选择输出路径失败: ${err.message}`
  }
}

async function convertTimezone() {
  if (!data.inputFile) {
    data.error = '请先选择输入文件'
    return
  }

  if (!data.timeColumn) {
    data.error = '请选择时间列'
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
      const baseName = fileName.replace(/\.(csv|xlsx)$/i, '')
      const dir = data.inputFile.substring(0, data.inputFile.lastIndexOf(pathParts[pathParts.length - 1]))
      const ext = fileName.match(/\.(csv|xlsx)$/i)?.[1] || 'csv'
      outputPath = dir + baseName + '_时区转换.' + ext
    }

    const message = await ConvertTimezone(
      data.inputFile,
      data.timeColumn,
      data.sourceTimezone,
      data.targetTimezone,
      outputPath
    )
    data.successMessage = message
  } catch (err) {
    data.error = `时区转换失败: ${err.message}`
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

.read-headers-prompt {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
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
</style>
