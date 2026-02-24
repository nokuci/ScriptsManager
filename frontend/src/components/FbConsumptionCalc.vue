<template>
  <main class="page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goBack">← 返回</button>
      <h2>FB消耗计算</h2>
    </div>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <p class="section-desc">请依次上传：消耗表、原始表、账户状态表。若为 XLSX，请选择对应子表后会自动读取表头。</p>

      <!-- 消耗表 -->
      <div class="file-block">
        <h3 class="file-block-title">1. 消耗表</h3>
        <div class="form-group">
          <label>文件路径</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.files.consumption.path"
              placeholder="选择文件"
              class="file-input"
              readonly
            />
            <button class="btn btn-primary" @click="selectFile('consumption')">选择文件</button>
          </div>
        </div>
        <div class="form-group" v-if="data.files.consumption.sheetNames.length > 0">
          <label>选择工作表</label>
          <select
            v-model="data.files.consumption.selectedSheet"
            class="sheet-select"
            @change="loadHeaders('consumption')"
          >
            <option v-for="s in data.files.consumption.sheetNames" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
        <div class="form-group" v-if="data.files.consumption.headers.length > 0">
          <label>表头（共 {{ data.files.consumption.headers.length }} 列）</label>
          <div class="headers-display">{{ data.files.consumption.headers.join('、') }}</div>
        </div>
        <template v-if="data.files.consumption.headers.length > 0">
          <div class="form-group">
            <label>账户名称</label>
            <select v-model="data.consumptionCols.accountName" class="sheet-select">
              <option v-for="h in data.files.consumption.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>账户编号</label>
            <select v-model="data.consumptionCols.accountCode" class="sheet-select">
              <option v-for="h in data.files.consumption.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>单日</label>
            <select v-model="data.consumptionCols.date" class="sheet-select">
              <option v-for="h in data.files.consumption.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>已花费金额</label>
            <select v-model="data.consumptionCols.amount" class="sheet-select">
              <option v-for="h in data.files.consumption.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
        </template>
      </div>

      <!-- 消耗汇总输出 -->
      <div class="file-block" v-if="data.files.consumption.path">
        <h3 class="file-block-title">消耗汇总输出</h3>
        <div class="form-group">
          <label>输出路径</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.outputPath"
              placeholder="默认：输入文件同目录下的 消耗汇总.xlsx"
              class="file-input"
            />
            <button class="btn btn-secondary" @click="selectOutputPath">选择路径</button>
          </div>
        </div>
        <div class="action-buttons">
          <button
            class="btn btn-export"
            :disabled="data.loading || !canExport"
            @click="exportPivot"
          >
            {{ data.loading ? '导出中...' : '导出消耗汇总 XLSX' }}
          </button>
        </div>
      </div>

      <!-- 原始表 -->
      <div class="file-block">
        <h3 class="file-block-title">2. 原始表</h3>
        <div class="form-group">
          <label>文件路径</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.files.raw.path"
              placeholder="选择文件"
              class="file-input"
              readonly
            />
            <button class="btn btn-primary" @click="selectFile('raw')">选择文件</button>
          </div>
        </div>
        <div class="form-group" v-if="data.files.raw.path">
          <label>表头行号（1-based，默认第 2 行为表头）</label>
          <input
            type="number"
            v-model.number="data.rawHeaderRow"
            min="1"
            class="file-input num-input"
            @change="loadHeaders('raw')"
          />
        </div>
        <div class="form-group" v-if="data.files.raw.sheetNames.length > 0">
          <label>选择工作表</label>
          <select
            v-model="data.files.raw.selectedSheet"
            class="sheet-select"
            @change="loadHeaders('raw')"
          >
            <option v-for="s in data.files.raw.sheetNames" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
        <div class="form-group" v-if="data.files.raw.headers.length > 0">
          <label>表头（共 {{ data.files.raw.headers.length }} 列）</label>
          <div class="headers-display">{{ data.files.raw.headers.join('、') }}</div>
        </div>
        <template v-if="data.files.raw.headers.length > 0">
          <div class="form-group">
            <label>账户名称列</label>
            <select v-model="data.rawCols.accountName" class="sheet-select">
              <option v-for="h in data.files.raw.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>账户编号列</label>
            <select v-model="data.rawCols.accountCode" class="sheet-select">
              <option v-for="h in data.files.raw.headers" :key="h" :value="h">{{ h }}</option>
            </select>
          </div>
          <small class="hint">日期列（xx月xx日）将自动识别，用消耗汇总中的每日数据更新</small>
        </template>
      </div>

      <!-- 用消耗汇总更新原始表 -->
      <div class="file-block" v-if="data.files.raw.path && data.files.consumption.path">
        <h3 class="file-block-title">用消耗汇总更新原始表</h3>
        <div class="form-group">
          <label>消耗汇总表路径（用于更新）</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.rawUpdatePivotPath"
              placeholder="默认使用上方导出的消耗汇总.xlsx"
              class="file-input"
            />
            <button class="btn btn-secondary" @click="selectPivotForUpdate">选择文件</button>
          </div>
        </div>
        <div class="form-group">
          <label>更新后原始表输出路径</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.rawOutputPath"
              placeholder="默认：原始表同目录下的 原始表_已更新.xlsx"
              class="file-input"
            />
            <button class="btn btn-secondary" @click="selectRawOutputPath">选择路径</button>
          </div>
        </div>
        <div class="action-buttons">
          <button
            class="btn btn-export"
            :disabled="data.loading || !canUpdateRaw"
            @click="updateRawFromPivot"
          >
            {{ data.loading ? '更新中...' : '用消耗汇总更新原始表' }}
          </button>
        </div>
      </div>

      <!-- 账户状态表 -->
      <div class="file-block">
        <h3 class="file-block-title">3. 账户状态表</h3>
        <div class="form-group">
          <label>文件路径</label>
          <div class="file-input-group">
            <input
              type="text"
              v-model="data.files.accountStatus.path"
              placeholder="选择文件"
              class="file-input"
              readonly
            />
            <button class="btn btn-primary" @click="selectFile('accountStatus')">选择文件</button>
          </div>
        </div>
        <div class="form-group" v-if="data.files.accountStatus.sheetNames.length > 0">
          <label>选择工作表</label>
          <select
            v-model="data.files.accountStatus.selectedSheet"
            class="sheet-select"
            @change="loadHeaders('accountStatus')"
          >
            <option v-for="s in data.files.accountStatus.sheetNames" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
        <div class="form-group" v-if="data.files.accountStatus.headers.length > 0">
          <label>表头（共 {{ data.files.accountStatus.headers.length }} 列）</label>
          <div class="headers-display">{{ data.files.accountStatus.headers.join('、') }}</div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { computed } from 'vue'
import { OpenFileDialog, SaveFileDialog, GetXlsxSheetNames, GetFileHeaders, GetFileHeadersWithHeaderRow, CalcConsumptionPivot, UpdateRawFromPivot } from '../../wailsjs/go/main/App'

const router = useRouter()

const DEFAULT_ACCOUNT_NAME = '账户名称'
const DEFAULT_ACCOUNT_CODE = '账户编号'
const DEFAULT_DATE = '单日'
const DEFAULT_AMOUNT = '已花费金额'

const data = reactive({
  error: '',
  successMessage: '',
  loading: false,
  outputPath: '',
  files: {
    consumption: { path: '', sheetNames: [], selectedSheet: '', headers: [] },
    raw: { path: '', sheetNames: [], selectedSheet: '', headers: [] },
    accountStatus: { path: '', sheetNames: [], selectedSheet: '', headers: [] }
  },
  consumptionCols: {
    accountName: DEFAULT_ACCOUNT_NAME,
    accountCode: DEFAULT_ACCOUNT_CODE,
    date: DEFAULT_DATE,
    amount: DEFAULT_AMOUNT
  },
  rawHeaderRow: 2,
  rawCols: {
    accountName: DEFAULT_ACCOUNT_NAME,
    accountCode: DEFAULT_ACCOUNT_CODE
  },
  rawUpdatePivotPath: '',
  rawOutputPath: ''
})

const canExport = computed(() => {
  const c = data.files.consumption
  if (!c.path || !data.consumptionCols.accountName || !data.consumptionCols.accountCode || !data.consumptionCols.date || !data.consumptionCols.amount) return false
  return true
})

const canUpdateRaw = computed(() => {
  const r = data.files.raw
  const pivotPath = (data.rawUpdatePivotPath || data.outputPath || '').trim()
  return r.path && r.headers.length > 0 && pivotPath && data.rawCols.accountName && data.rawCols.accountCode
})

function goBack() {
  router.push('/')
}

async function selectFile(key) {
  data.error = ''
  try {
    const path = await OpenFileDialog()
    if (!path) return
    const f = data.files[key]
    f.path = path
    f.sheetNames = []
    f.selectedSheet = ''
    f.headers = []
    if (key === 'consumption') {
      data.outputPath = defaultOutputPath(path)
    }
    if (key === 'raw') {
      data.rawOutputPath = defaultRawOutputPath(path)
      if (data.outputPath) data.rawUpdatePivotPath = data.outputPath
    }
    const isXlsx = /\.xlsx?$/i.test(path)
    if (isXlsx) {
      try {
        const sheets = await GetXlsxSheetNames(path)
        f.sheetNames = sheets || []
        f.selectedSheet = f.sheetNames.length > 0 ? f.sheetNames[0] : ''
        await loadHeaders(key)
      } catch (e) {
        data.error = `获取工作表失败: ${e.message}`
      }
    } else {
      await loadHeaders(key)
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function loadHeaders(key) {
  const f = data.files[key]
  if (!f.path) return
  data.error = ''
  try {
    const sheetName = f.sheetNames.length > 0 ? f.selectedSheet : ''
    let headers
    if (key === 'raw' && data.rawHeaderRow >= 1) {
      headers = await GetFileHeadersWithHeaderRow(f.path, sheetName, data.rawHeaderRow)
    } else {
      headers = await GetFileHeaders(f.path, sheetName)
    }
    f.headers = headers || []
    if (key === 'consumption' && f.headers.length > 0) {
      const setDefault = (field, def) => {
        if (f.headers.includes(def)) data.consumptionCols[field] = def
      }
      setDefault('accountName', DEFAULT_ACCOUNT_NAME)
      setDefault('accountCode', DEFAULT_ACCOUNT_CODE)
      setDefault('date', DEFAULT_DATE)
      setDefault('amount', DEFAULT_AMOUNT)
    }
    if (key === 'raw' && f.headers.length > 0) {
      if (f.headers.includes(DEFAULT_ACCOUNT_NAME)) data.rawCols.accountName = DEFAULT_ACCOUNT_NAME
      if (f.headers.includes(DEFAULT_ACCOUNT_CODE)) data.rawCols.accountCode = DEFAULT_ACCOUNT_CODE
    }
  } catch (err) {
    data.error = `读取表头失败(${key}): ${err.message}`
    f.headers = []
  }
}

function defaultOutputPath(consumptionPath) {
  const lastSlash = Math.max(consumptionPath.lastIndexOf('/'), consumptionPath.lastIndexOf('\\'))
  const dir = lastSlash >= 0 ? consumptionPath.slice(0, lastSlash + 1) : ''
  return dir + '消耗汇总.xlsx'
}

function defaultRawOutputPath(rawPath) {
  const lastSlash = Math.max(rawPath.lastIndexOf('/'), rawPath.lastIndexOf('\\'))
  const dir = lastSlash >= 0 ? rawPath.slice(0, lastSlash + 1) : ''
  return dir + '原始表_已更新.xlsx'
}

async function selectOutputPath() {
  data.error = ''
  try {
    const path = await SaveFileDialog(data.outputPath || '消耗汇总.xlsx')
    if (path) data.outputPath = path
  } catch (err) {
    data.error = `选择输出路径失败: ${err.message}`
  }
}

async function exportPivot() {
  if (!canExport.value) return
  data.error = ''
  data.successMessage = ''
  data.loading = true
  try {
    const c = data.files.consumption
    const sheetName = c.sheetNames.length > 0 ? c.selectedSheet : ''
    const outPath = data.outputPath || defaultOutputPath(c.path)
    const msg = await CalcConsumptionPivot(
      c.path,
      sheetName,
      data.consumptionCols.accountName,
      data.consumptionCols.accountCode,
      data.consumptionCols.date,
      data.consumptionCols.amount,
      outPath
    )
    data.successMessage = msg
    data.rawUpdatePivotPath = outPath
  } catch (err) {
    data.error = `导出失败: ${err.message}`
  } finally {
    data.loading = false
  }
}

async function selectPivotForUpdate() {
  data.error = ''
  try {
    const path = await OpenFileDialog()
    if (path) data.rawUpdatePivotPath = path
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function selectRawOutputPath() {
  data.error = ''
  try {
    const path = await SaveFileDialog(data.rawOutputPath || '原始表_已更新.xlsx')
    if (path) data.rawOutputPath = path
  } catch (err) {
    data.error = `选择输出路径失败: ${err.message}`
  }
}

async function updateRawFromPivot() {
  if (!canUpdateRaw.value) return
  data.error = ''
  data.successMessage = ''
  data.loading = true
  try {
    const pivotPath = (data.rawUpdatePivotPath || data.outputPath || '').trim()
    const r = data.files.raw
    const sheetName = r.sheetNames.length > 0 ? r.selectedSheet : ''
    const outPath = data.rawOutputPath || defaultRawOutputPath(r.path)
    const headerRow = Math.max(1, parseInt(data.rawHeaderRow, 10) || 2)
    const msg = await UpdateRawFromPivot(
      pivotPath,
      r.path,
      sheetName,
      headerRow,
      data.rawCols.accountName,
      data.rawCols.accountCode,
      outPath
    )
    data.successMessage = msg
  } catch (err) {
    data.error = `更新失败: ${err.message}`
  } finally {
    data.loading = false
  }
}
</script>

<style scoped>
.page {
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
}

.btn-back:hover {
  background-color: rgba(255, 255, 255, 0.15);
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
}

.success-message {
  background-color: #4CAF50;
  color: #fff;
  padding: 1rem;
  border-radius: 5px;
  margin-bottom: 1.5rem;
}

.form-section {
  background-color: rgba(255, 255, 255, 0.05);
  padding: 2rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.section-desc {
  color: #aaa;
  font-size: 14px;
  margin-bottom: 1.5rem;
}

.file-block {
  margin-bottom: 2rem;
  padding-bottom: 2rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.file-block:last-child {
  margin-bottom: 0;
  padding-bottom: 0;
  border-bottom: none;
}

.file-block-title {
  color: #e0e0e0;
  font-size: 16px;
  margin: 0 0 1rem 0;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  color: #fff;
  margin-bottom: 0.5rem;
  font-weight: 500;
  font-size: 14px;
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

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  font-size: 14px;
}

.btn-primary {
  background-color: #4CAF50;
  color: white;
}

.btn-primary:hover {
  background-color: #45a049;
}

.btn-secondary {
  background-color: #2196F3;
  color: white;
}

.btn-secondary:hover {
  background-color: #0b7dda;
}

.btn-export {
  background-color: #9C27B0;
  color: white;
  padding: 0.75rem 2rem;
  font-size: 16px;
  width: 100%;
}

.btn-export:hover:not(:disabled) {
  background-color: #7B1FA2;
}

.btn-export:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.action-buttons {
  margin-top: 1rem;
}

.num-input {
  width: 6rem;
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

.headers-display {
  padding: 0.75rem;
  border-radius: 5px;
  background-color: rgba(0, 0, 0, 0.2);
  color: #b0b0b0;
  font-size: 13px;
  line-height: 1.5;
  word-break: break-all;
}
</style>
