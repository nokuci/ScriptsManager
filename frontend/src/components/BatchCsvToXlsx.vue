<template>
  <main class="converter-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goBack">← 返回</button>
      <h2>批量CSV转XLSX</h2>
    </div>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>输入文件夹路径</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.inputFolder" 
            placeholder="选择文件夹或输入文件夹路径"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectInputFolder" :disabled="data.loading">
            选择文件夹
          </button>
        </div>
        <small class="hint">将转换该文件夹下所有CSV文件。提示：请选择文件夹中的任意CSV文件来确定文件夹路径</small>
      </div>

      <div class="form-group">
        <label>输出文件夹路径</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.outputFolder" 
            placeholder="选择输出文件夹或输入路径（默认使用输入文件夹）"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-secondary" @click="selectOutputFolder" :disabled="data.loading">
            选择文件夹
          </button>
        </div>
        <small class="hint">如果不选择输出文件夹，将使用输入文件夹。提示：请选择文件夹中的任意文件来确定文件夹路径</small>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-convert" 
          @click="convertFiles" 
          :disabled="data.loading || !data.inputFolder"
        >
          {{ data.loading ? '转换中...' : '开始批量转换' }}
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, BatchConvertCsvToXlsx } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  inputFolder: '',
  outputFolder: '',
  loading: false,
  error: '',
  successMessage: ''
})

function goBack() {
  router.push('/file-converter')
}

async function selectInputFolder() {
  try {
    // 使用文件选择对话框，用户可以选择文件夹中的任意CSV文件
    // 然后我们提取文件夹路径
    const result = await OpenFileDialog()
    if (result) {
      // 处理 Windows 和 Unix 路径分隔符
      const pathParts = result.replace(/\\/g, '/').split('/')
      pathParts.pop() // 移除文件名
      data.inputFolder = pathParts.join('/')
      // 如果输出文件夹为空，自动设置默认路径
      if (!data.outputFolder) {
        data.outputFolder = data.inputFolder
      }
      data.error = ''
    }
  } catch (err) {
    data.error = `选择文件夹失败: ${err.message}`
  }
}

async function selectOutputFolder() {
  try {
    // 使用文件选择对话框，用户可以选择文件夹中的任意文件
    // 然后我们提取文件夹路径
    const result = await OpenFileDialog()
    if (result) {
      // 处理 Windows 和 Unix 路径分隔符
      const pathParts = result.replace(/\\/g, '/').split('/')
      pathParts.pop() // 移除文件名
      data.outputFolder = pathParts.join('/')
      data.error = ''
    }
  } catch (err) {
    data.error = `选择输出文件夹失败: ${err.message}`
  }
}

async function convertFiles() {
  if (!data.inputFolder) {
    data.error = '请先选择输入文件夹'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''

  try {
    // 如果没有指定输出文件夹，使用输入文件夹
    const outputFolder = data.outputFolder || data.inputFolder
    const message = await BatchConvertCsvToXlsx(data.inputFolder, outputFolder)
    data.successMessage = message
  } catch (err) {
    data.error = `批量转换失败: ${err.message}`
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
