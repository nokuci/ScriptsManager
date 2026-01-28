<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ReadFileHeaders, OpenFileDialog, FullJoinAndSave, FullJoinAndSaveWithTimeConversion, FullJoinAndSaveWithPreprocessing, SaveFileDialog } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  file1: null,
  file1Path: '',
  file1Headers: [],
  file1JoinColumn: '',
  file1TimeColumn: '',
  file1StatusColumn: '',
  file1TypeColumn: '',
  file2: null,
  file2Path: '',
  file2Headers: [],
  file2JoinColumn: '',
  file2TimeColumn: '',
  file2StatusColumn: '',
  file2TypeColumn: '',
  enableMapping1: true, // 文件1是否启用转换
  enableMapping2: true, // 文件2是否启用转换
  loading: false,
  error: '',
  successMessage: ''
})

// 返回首页
function goHome() {
  router.push('/')
}

// 打开文件选择对话框
async function selectFile(fileNumber) {
  try {
    const result = await OpenFileDialog()
    if (result) {
      if (fileNumber === 1) {
        data.file1Path = result
        data.file1 = result
      } else {
        data.file2Path = result
        data.file2 = result
      }
      data.error = ''
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

// 读取文件表头
async function readHeaders(fileNumber) {
  const filePath = fileNumber === 1 ? data.file1Path : data.file2Path
  if (!filePath) {
    data.error = `请先选择文件 ${fileNumber}`
    return
  }

  data.loading = true
  data.error = ''

  try {
    const headers = await ReadFileHeaders(filePath)
    if (fileNumber === 1) {
      data.file1Headers = headers
    } else {
      data.file2Headers = headers
    }
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
    if (fileNumber === 1) {
      data.file1Headers = []
    } else {
      data.file2Headers = []
    }
  } finally {
    data.loading = false
  }
}

// 读取所有文件表头
async function readAllHeaders() {
  if (!data.file1Path && !data.file2Path) {
    data.error = '请至少选择一个文件'
    return
  }

  data.loading = true
  data.error = ''

  try {
    if (data.file1Path) {
      const headers1 = await ReadFileHeaders(data.file1Path)
      data.file1Headers = headers1
    }
    if (data.file2Path) {
      const headers2 = await ReadFileHeaders(data.file2Path)
      data.file2Headers = headers2
    }
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
  } finally {
    data.loading = false
  }
}

// 清除文件
function clearFile(fileNumber) {
  if (fileNumber === 1) {
    data.file1 = null
    data.file1Path = ''
    data.file1Headers = []
    data.file1JoinColumn = ''
    data.file1TimeColumn = ''
    data.file1StatusColumn = ''
    data.file1TypeColumn = ''
    data.enableMapping1 = true
  } else {
    data.file2 = null
    data.file2Path = ''
    data.file2Headers = []
    data.file2JoinColumn = ''
    data.file2TimeColumn = ''
    data.file2StatusColumn = ''
    data.file2TypeColumn = ''
    data.enableMapping2 = true
  }
}

// 执行全连接
async function performJoin() {
  if (!data.file1Path || !data.file2Path) {
    data.error = '请先选择两个文件'
    return
  }

  if (!data.file1JoinColumn) {
    data.error = '请选择文件1的连接列'
    return
  }

  if (!data.file2JoinColumn) {
    data.error = '请选择文件2的连接列'
    return
  }

  if (!data.file1StatusColumn) {
    data.error = '请选择文件1的状态列'
    return
  }

  if (!data.file2StatusColumn) {
    data.error = '请选择文件2的状态列'
    return
  }

  if (!data.file1TypeColumn) {
    data.error = '请选择文件1的类型列'
    return
  }

  if (!data.file2TypeColumn) {
    data.error = '请选择文件2的类型列'
    return
  }

  if (data.file1Headers.length === 0 || data.file2Headers.length === 0) {
    data.error = '请先读取两个文件的表头'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    // 打开保存对话框
    const savePath = await SaveFileDialog('joined_result.csv')
    if (!savePath) {
      data.loading = false
      return
    }

    // 使用带预处理的方法（状态列和类型列是必选的）
    const message = await FullJoinAndSaveWithPreprocessing(
      data.file1Path,
      data.file2Path,
      data.file1JoinColumn,
      data.file2JoinColumn,
      data.file1TimeColumn || '',
      data.file2TimeColumn || '',
      data.file1StatusColumn,
      data.file2StatusColumn,
      data.file1TypeColumn,
      data.file2TypeColumn,
      savePath,
      data.enableMapping1,
      data.enableMapping2
    )
    data.successMessage = message
    
  } catch (err) {
    data.error = `连接失败: ${err.message}`
  } finally {
    data.loading = false
  }
}
</script>

<template>
  <main class="file-uploader">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>核对API-DB交易数据</h2>
    </div>
    <p class="description">支持上传 CSV 和 XLSX 文件，读取表头并进行全连接操作</p>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="file-section">
      <div class="file-item">
        <h3>文件 1</h3>
        <div class="file-controls">
          <button class="btn btn-primary" @click="selectFile(1)" :disabled="data.loading">
            选择文件 1
          </button>
          <button class="btn btn-secondary" @click="readHeaders(1)" :disabled="!data.file1Path || data.loading">
            读取表头
          </button>
          <button class="btn btn-clear" @click="clearFile(1)" :disabled="data.loading">清除</button>
        </div>
        <div class="file-path" v-if="data.file1Path">
          <strong>已选择:</strong> {{ data.file1Path }}
        </div>
        <div class="headers-display" v-if="data.file1Headers.length > 0">
          <strong>表头 ({{ data.file1Headers.length }} 列):</strong>
          <div class="headers-list">
            <span class="header-tag" v-for="(header, index) in data.file1Headers" :key="index">
              {{ header || '(空)' }}
            </span>
          </div>
          <div class="join-column-selector">
            <label><strong>选择连接列:</strong></label>
            <select v-model="data.file1JoinColumn" class="select-column" :disabled="data.loading">
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file1Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
          </div>
          <div class="time-column-selector">
            <label><strong>选择交易时间列 (可选):</strong></label>
            <select v-model="data.file1TimeColumn" class="select-column" :disabled="data.loading">
              <option value="">-- 不转换时间 --</option>
              <option v-for="(header, index) in data.file1Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
          </div>
          <div class="status-column-selector">
            <label><strong>选择状态列 <span class="required">*</span>:</strong></label>
            <select v-model="data.file1StatusColumn" class="select-column" :disabled="data.loading" required>
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file1Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
            <small class="mapping-hint">映射规则: Closed→Completed, Fail→Failed</small>
          </div>
          <div class="type-column-selector">
            <label><strong>选择类型列 <span class="required">*</span>:</strong></label>
            <select v-model="data.file1TypeColumn" class="select-column" :disabled="data.loading" required>
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file1Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
            <small class="mapping-hint">映射规则: Credit→Refund</small>
          </div>
          <div class="mapping-config-item">
            <label class="mapping-switch-label">
              <input type="checkbox" v-model="data.enableMapping1" :disabled="data.loading" />
              <span>启用转换（勾选后，核对列会比较转换后的值；否则比较原始值）</span>
            </label>
          </div>
        </div>
      </div>

      <div class="file-item">
        <h3>文件 2</h3>
        <div class="file-controls">
          <button class="btn btn-primary" @click="selectFile(2)" :disabled="data.loading">
            选择文件 2
          </button>
          <button class="btn btn-secondary" @click="readHeaders(2)" :disabled="!data.file2Path || data.loading">
            读取表头
          </button>
          <button class="btn btn-clear" @click="clearFile(2)" :disabled="data.loading">清除</button>
        </div>
        <div class="file-path" v-if="data.file2Path">
          <strong>已选择:</strong> {{ data.file2Path }}
        </div>
        <div class="headers-display" v-if="data.file2Headers.length > 0">
          <strong>表头 ({{ data.file2Headers.length }} 列):</strong>
          <div class="headers-list">
            <span class="header-tag" v-for="(header, index) in data.file2Headers" :key="index">
              {{ header || '(空)' }}
            </span>
          </div>
          <div class="join-column-selector">
            <label><strong>选择连接列:</strong></label>
            <select v-model="data.file2JoinColumn" class="select-column" :disabled="data.loading">
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file2Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
          </div>
          <div class="time-column-selector">
            <label><strong>选择交易时间列 (可选):</strong></label>
            <select v-model="data.file2TimeColumn" class="select-column" :disabled="data.loading">
              <option value="">-- 不转换时间 --</option>
              <option v-for="(header, index) in data.file2Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
          </div>
          <div class="status-column-selector">
            <label><strong>选择状态列 <span class="required">*</span>:</strong></label>
            <select v-model="data.file2StatusColumn" class="select-column" :disabled="data.loading" required>
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file2Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
            <small class="mapping-hint">映射规则: Closed→Completed, Fail→Failed</small>
          </div>
          <div class="type-column-selector">
            <label><strong>选择类型列 <span class="required">*</span>:</strong></label>
            <select v-model="data.file2TypeColumn" class="select-column" :disabled="data.loading" required>
              <option value="">-- 请选择 --</option>
              <option v-for="(header, index) in data.file2Headers" :key="index" :value="header">
                {{ header || '(空)' }}
              </option>
            </select>
            <small class="mapping-hint">映射规则: Credit→Refund</small>
          </div>
          <div class="mapping-config-item">
            <label class="mapping-switch-label">
              <input type="checkbox" v-model="data.enableMapping2" :disabled="data.loading" />
              <span>启用转换（勾选后，核对列会比较转换后的值；否则比较原始值）</span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <div class="action-buttons">
      <button class="btn btn-success" @click="readAllHeaders" :disabled="data.loading || (!data.file1Path && !data.file2Path)">
        {{ data.loading ? '读取中...' : '读取所有文件表头' }}
      </button>
      <button 
        class="btn btn-join" 
        @click="performJoin" 
        :disabled="data.loading || !data.file1Path || !data.file2Path || !data.file1JoinColumn || !data.file2JoinColumn || !data.file1StatusColumn || !data.file2StatusColumn || !data.file1TypeColumn || !data.file2TypeColumn || data.file1Headers.length === 0 || data.file2Headers.length === 0">
        {{ data.loading ? '处理中...' : '执行全连接' }}
      </button>
    </div>
  </main>
</template>

<style scoped>
.file-uploader {
  padding: 2rem;
  max-width: 1200px;
  margin: 0 auto;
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
}

.file-section {
  display: flex;
  gap: 2rem;
  margin-bottom: 2rem;
}

.file-item {
  flex: 1;
  background-color: rgba(255, 255, 255, 0.05);
  padding: 1.5rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.file-item h3 {
  color: #fff;
  margin-top: 0;
  margin-bottom: 1rem;
}

.file-controls {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
  flex-wrap: wrap;
}

.btn {
  padding: 0.5rem 1rem;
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

.btn-clear {
  background-color: #f44336;
  color: white;
}

.btn-clear:hover:not(:disabled) {
  background-color: #da190b;
}

.btn-success {
  background-color: #FF9800;
  color: white;
  padding: 0.75rem 2rem;
  font-size: 16px;
}

.btn-success:hover:not(:disabled) {
  background-color: #F57C00;
}

.btn-join {
  background-color: #9C27B0;
  color: white;
  padding: 0.75rem 2rem;
  font-size: 16px;
  margin-left: 1rem;
}

.btn-join:hover:not(:disabled) {
  background-color: #7B1FA2;
}

.file-path {
  color: #aaa;
  margin-bottom: 1rem;
  font-size: 14px;
  word-break: break-all;
}

.file-path strong {
  color: #fff;
}

.headers-display {
  margin-top: 1rem;
}

.headers-display strong {
  color: #fff;
  display: block;
  margin-bottom: 0.5rem;
}

.join-column-selector {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.join-column-selector label {
  color: #fff;
  display: block;
  margin-bottom: 0.5rem;
}

.time-column-selector {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.time-column-selector label {
  color: #fff;
  display: block;
  margin-bottom: 0.5rem;
  font-size: 13px;
}

.status-column-selector {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.status-column-selector label {
  color: #fff;
  display: block;
  margin-bottom: 0.5rem;
  font-size: 13px;
}

.type-column-selector {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.type-column-selector label {
  color: #fff;
  display: block;
  margin-bottom: 0.5rem;
  font-size: 13px;
}

.mapping-hint {
  display: block;
  color: #aaa;
  font-size: 11px;
  margin-top: 0.25rem;
  font-style: italic;
}

.required {
  color: #ff4444;
  font-weight: bold;
}

.mapping-config-item {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.mapping-switch-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #fff;
  cursor: pointer;
  font-size: 13px;
}

.mapping-switch-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.mapping-switch-label:has(input:disabled) {
  opacity: 0.5;
  cursor: not-allowed;
}

.select-column {
  width: 100%;
  padding: 0.5rem;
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

.headers-list {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.header-tag {
  background-color: rgba(33, 150, 243, 0.3);
  color: #64B5F6;
  padding: 0.25rem 0.75rem;
  border-radius: 4px;
  font-size: 13px;
  border: 1px solid rgba(33, 150, 243, 0.5);
}

.action-buttons {
  text-align: center;
}

@media (max-width: 768px) {
  .file-section {
    flex-direction: column;
  }
  
  .header-bar {
    flex-direction: column;
    align-items: flex-start;
  }
  
  h2 {
    text-align: left;
  }
}
</style>
