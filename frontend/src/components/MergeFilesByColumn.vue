<template>
  <main class="converter-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goBack">← 返回</button>
      <h2>按列合并文件</h2>
    </div>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>选择要合并的文件</label>
        <p class="mode-hint">选择多个文件，系统将根据指定列的值进行合并</p>
        <div class="file-list">
          <div v-for="(file, index) in data.inputFiles" :key="index" class="file-item">
            <input 
              type="text" 
              v-model="data.inputFiles[index]" 
              placeholder="选择文件或输入文件路径"
              class="file-input"
              :disabled="data.loading"
            />
            <button 
              class="btn btn-small btn-primary" 
              @click="selectFile(index)" 
              :disabled="data.loading"
            >
              选择
            </button>
            <button 
              class="btn btn-small btn-danger" 
              @click="removeFile(index)" 
              :disabled="data.loading || data.inputFiles.length <= 1"
            >
              删除
            </button>
          </div>
        </div>
        <button 
          class="btn btn-secondary btn-add" 
          @click="addFile" 
          :disabled="data.loading"
        >
          + 添加文件
        </button>
      </div>

      <div class="form-group">
        <label>关键列名</label>
        <input 
          type="text" 
          v-model="data.keyColumn" 
          placeholder="例如: useremail"
          class="file-input"
          :disabled="data.loading"
        />
        <small class="hint">用于合并的关键列名（如 useremail），所有文件必须包含此列</small>
      </div>

      <div class="form-group">
        <label>输出路径</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.outputPath" 
            placeholder="选择输出路径或输入路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-secondary" @click="selectOutputPath" :disabled="data.loading">
            选择路径
          </button>
        </div>
        <small class="hint">合并后的文件保存路径（支持 CSV 或 XLSX 格式）</small>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-convert" 
          @click="mergeFiles" 
          :disabled="data.loading || !canMerge()"
        >
          {{ data.loading ? '合并中...' : '开始合并' }}
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, SaveFileDialog, MergeFilesByColumn } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFiles: [''],
  keyColumn: '',
  outputPath: '',
  loading: false,
  error: '',
  successMessage: ''
})

function goBack() {
  router.push('/file-converter')
}

function addFile() {
  data.inputFiles.push('')
}

function removeFile(index) {
  if (data.inputFiles.length > 1) {
    data.inputFiles.splice(index, 1)
  }
}

// 从路径取所在目录（用于默认输出路径）
function getDir(pathStr) {
  const s = pathStr.replace(/[/\\]+$/, '')
  const sep = pathStr.includes('\\') ? '\\' : '/'
  const idx = Math.max(s.lastIndexOf('\\'), s.lastIndexOf('/'))
  if (idx <= 0) return s || pathStr
  return s.substring(0, idx)
}

// 默认输出路径：输入路径下的 merged_by_column.csv
function defaultOutputPath(dirPath) {
  const s = (dirPath || '').replace(/[/\\]+$/, '')
  const sep = (dirPath || '').includes('\\') ? '\\' : '/'
  return (s || dirPath) + sep + 'merged_by_column.csv'
}

async function selectFile(index) {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.inputFiles[index] = result
      if (!data.outputPath && index === 0) {
        data.outputPath = defaultOutputPath(getDir(result))
      }
      data.error = ''
    }
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `选择文件失败: ${errMsg}`
  }
}

async function selectOutputPath() {
  try {
    const result = await SaveFileDialog('merged_by_column.csv')
    if (result) {
      data.outputPath = result
      data.error = ''
    }
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `选择输出路径失败: ${errMsg}`
  }
}

function canMerge() {
  const validFiles = data.inputFiles.filter(f => f.trim() !== '')
  return validFiles.length >= 2 && data.keyColumn.trim() !== '' && data.outputPath.trim() !== ''
}

async function mergeFiles() {
  const validFiles = data.inputFiles.filter(f => f.trim() !== '')

  if (validFiles.length < 2) {
    data.error = '请至少选择两个文件进行合并'
    return
  }

  if (!data.keyColumn.trim()) {
    data.error = '请输入关键列名'
    return
  }

  // 输出路径为空时，默认使用第一个输入文件所在目录下的 merged_by_column.csv
  if (!data.outputPath.trim()) {
    data.outputPath = defaultOutputPath(getDir(validFiles[0]))
  }
  if (!data.outputPath.trim()) {
    data.error = '请选择输出路径'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    const message = await MergeFilesByColumn(validFiles, data.keyColumn.trim(), data.outputPath)
    data.successMessage = message
  } catch (err) {
    const errMsg = err?.message || err?.toString() || String(err)
    data.error = `合并失败: ${errMsg}`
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

.mode-hint {
  color: rgba(255, 255, 255, 0.6);
  font-size: 12px;
  margin: 0 0 0.5rem 0;
}

.file-list {
  margin-bottom: 1rem;
}

.file-item {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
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

.file-input-group {
  display: flex;
  gap: 0.5rem;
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

.btn-danger {
  background-color: #f44336;
  color: white;
}

.btn-danger:hover:not(:disabled) {
  background-color: #da190b;
}

.btn-add {
  width: 100%;
  margin-top: 0.5rem;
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
