<template>
  <main class="statistics-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>交易统计</h2>
    </div>
    <p class="description">按类型和金额范围统计交易记录，支持多维度分组分析</p>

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
          @click="readHeaders" 
          :disabled="data.loading || !data.transactionFile"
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
        <label class="section-title">字段映射 <span class="required">*</span></label>
        <div class="field-selector-single">
          <div class="field-row">
            <div class="field-label-group">
              <label>交易金额列 <span class="required">*</span></label>
              <small class="field-hint">选择包含交易金额数字的列</small>
            </div>
            <select 
              v-model="data.amountField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易金额列 --</option>
              <option v-for="(header, index) in data.headers" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>交易类型列 <span class="required">*</span></label>
              <small class="field-hint">选择包含交易类型的列（如：Consumption, Refund等）</small>
            </div>
            <select 
              v-model="data.typeField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易类型列 --</option>
              <option v-for="(header, index) in data.headers" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>交易状态列 <span class="required">*</span></label>
              <small class="field-hint">选择包含交易状态的列（如：Completed, Failed等）</small>
            </div>
            <select 
              v-model="data.statusField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 请选择交易状态列 --</option>
              <option v-for="(header, index) in data.headers" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>邮箱列（可选）</label>
              <small class="field-hint">选择包含邮箱的列，用于按邮箱分组统计</small>
            </div>
            <select 
              v-model="data.emailField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 不选择（不使用邮箱分组） --</option>
              <option v-for="(header, index) in data.headers" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>

          <div class="field-row">
            <div class="field-label-group">
              <label>交易时间列（可选）</label>
              <small class="field-hint">选择包含交易时间的列，用于按年-月分组统计</small>
            </div>
            <select 
              v-model="data.timeField" 
              class="select-column"
              :disabled="data.loading"
            >
              <option value="">-- 不选择（不按时间分组） --</option>
              <option v-for="(header, index) in data.headers" :key="index" :value="header">
                {{ header || '(空)' }} (索引: {{ index }})
              </option>
            </select>
          </div>
        </div>
      </div>

      <div class="form-group" v-if="data.headers.length > 0 && data.typeField && data.statusField">
        <label class="section-title">过滤条件</label>
        <div class="filter-section">
          <div class="filter-item">
            <div class="filter-header">
              <label>排除的交易状态</label>
              <button 
                class="btn btn-small btn-secondary" 
                @click="loadAvailableValues"
                :disabled="data.loading || !data.transactionFile || !data.typeField || !data.statusField"
              >
                读取可用值
              </button>
            </div>
            <div class="checkbox-group" v-if="data.availableStatuses.length > 0">
              <label 
                v-for="status in data.availableStatuses" 
                :key="status"
                class="checkbox-label"
              >
                <input 
                  type="checkbox" 
                  :value="status"
                  v-model="data.excludeStatuses"
                  :disabled="data.loading"
                />
                <span>{{ status }}</span>
              </label>
            </div>
            <div v-else class="hint">请点击"读取可用值"按钮来加载交易状态列表</div>
            <small class="hint">勾选要排除的交易状态（如：Failed）</small>
          </div>

          <div class="filter-item">
            <div class="filter-header">
              <label>要统计的交易类型 <span class="required">*</span></label>
            </div>
            <div class="checkbox-group" v-if="data.availableTypes.length > 0">
              <label 
                v-for="type in data.availableTypes" 
                :key="type"
                class="checkbox-label"
              >
                <input 
                  type="checkbox" 
                  :value="type"
                  v-model="data.includeTypes"
                  :disabled="data.loading"
                />
                <span>{{ type }}</span>
              </label>
            </div>
            <div v-else class="hint">请点击"读取可用值"按钮来加载交易类型列表</div>
            <small class="hint">勾选要统计的交易类型（如：Consumption, Refund）</small>
          </div>
        </div>
      </div>

      <div class="form-group" v-if="data.includeTypes.length > 0">
        <label class="section-title">金额范围配置</label>
        <div class="amount-range-config">
          <div 
            v-for="type in data.includeTypes" 
            :key="type"
            class="type-range-item"
          >
            <div class="type-header">
              <label><strong>{{ type }}</strong> 类型的金额范围</label>
              <button 
                class="btn btn-small btn-secondary" 
                @click="addAmountRange(type)"
                :disabled="data.loading"
              >
                + 添加范围
              </button>
            </div>
            <div class="ranges-list">
              <div 
                v-for="(range, index) in getRangesForType(type)" 
                :key="index"
                class="range-item"
              >
                <input 
                  type="number" 
                  v-model.number="range.min" 
                  placeholder="最小值"
                  class="range-input"
                  :disabled="data.loading"
                  step="0.01"
                />
                <span>至</span>
                <input 
                  type="number" 
                  v-model.number="range.max" 
                  placeholder="最大值（留空表示无上限）"
                  class="range-input"
                  :disabled="data.loading"
                  step="0.01"
                />
                <button 
                  class="btn btn-small btn-danger" 
                  @click="removeAmountRange(type, index)"
                  :disabled="data.loading || getRangesForType(type).length <= 1"
                >
                  删除
                </button>
              </div>
            </div>
            <small class="hint">配置该类型要统计的金额范围，留空最大值表示无上限（全部）</small>
          </div>
        </div>
      </div>

      <div class="action-buttons">
        <button 
          class="btn btn-calculate" 
          @click="calculateStatistics" 
          :disabled="data.loading || !data.transactionFile || !data.amountField || !data.typeField || !data.statusField || data.includeTypes.length === 0"
        >
          {{ data.loading ? '统计中...' : '开始统计' }}
        </button>
      </div>
    </div>

    <!-- 统计结果 -->
    <div class="result-section" v-show="(data.statisticsResult && data.statisticsResult.length > 0) || Object.keys(data.statisticsResultByMonth).length > 0">
      <div class="result-header">
        <h3>统计结果</h3>
        <button class="btn btn-primary" @click="exportResults" :disabled="data.loading">
          导出结果
        </button>
      </div>
      
      <!-- 如果按年-月分组，显示多个子表 -->
      <div v-if="data.timeField && Object.keys(data.statisticsResultByMonth).length > 0">
        <div 
          v-for="(monthResults, monthKey) in data.statisticsResultByMonth" 
          :key="monthKey"
          class="month-table-section"
        >
          <h4 class="month-title">{{ monthKey }}</h4>
          <div class="result-table-container">
            <table class="result-table pivot-table">
              <thead>
                <tr>
                  <th v-if="data.emailField" class="row-header">邮箱</th>
                  <th 
                    v-for="(col, index) in getPivotedColumns(monthResults)" 
                    :key="index"
                    class="pivot-column"
                  >
                    {{ col }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, rowIndex) in getPivotedRows(monthResults)" :key="rowIndex">
                  <td v-if="data.emailField" class="row-header">
                    {{ row.email || '(空)' }}
                  </td>
                  <td 
                    v-for="(col, colIndex) in getPivotedColumns(monthResults)" 
                    :key="colIndex"
                    class="pivot-cell"
                  >
                    {{ getCellValue(row, col) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      
      <!-- 如果不按年-月分组，显示单个表 -->
      <div v-else-if="data.statisticsResult && data.statisticsResult.length > 0">
        <div class="result-table-container">
          <table class="result-table pivot-table">
            <thead>
              <tr>
                <th v-if="data.emailField" class="row-header">邮箱</th>
                <th 
                  v-for="(col, index) in pivotedColumns" 
                  :key="index"
                  class="pivot-column"
                >
                  {{ col }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, rowIndex) in pivotedRows" :key="rowIndex">
                <td v-if="data.emailField" class="row-header">
                  {{ row.email || '(空)' }}
                </td>
                <td 
                  v-for="(col, colIndex) in pivotedColumns" 
                  :key="colIndex"
                  class="pivot-cell"
                >
                  {{ getCellValue(row, col) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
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
import { reactive, ref, nextTick, computed } from 'vue'
import { useRouter } from 'vue-router'
import { OpenFileDialog, SaveFileDialog, ReadFileHeaders, ReadFileData, CalculateTransactionStatistics, ExportStatisticsResult, ExportPivotedStatisticsResult, ExportMultiTableStatisticsResult } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  transactionFile: '',
  amountField: '',
  typeField: '',
  statusField: '',
  emailField: '',
  timeField: '',
  headers: [],
  excludeStatuses: ['Failed'],
  includeTypes: [],
  availableStatuses: [],
  availableTypes: [],
  amountRanges: {}, // { type: [{min: 0, max: 10}, {min: 0, max: 30}, {min: null, max: null}] }
  statisticsResult: [],
  statisticsResultByMonth: {}, // { "2025-12": [...], "2026-01": [...] }
  outputPath: '',
  loading: false,
  error: '',
  successMessage: '',
  logs: []
})

const logContainer = ref(null)

function goHome() {
  router.push('/')
}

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

async function selectTransactionFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.transactionFile = result
      data.error = ''
      data.headers = []
      data.availableStatuses = []
      data.availableTypes = []
      data.amountRanges = {}
      data.includeTypes = []
      data.statisticsResult = []
      // 自动读取表头
      await readHeaders()
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function readHeaders() {
  if (!data.transactionFile) {
    data.error = '请先选择交易文件'
    return
  }

  data.loading = true
  data.error = ''

  try {
    const headers = await ReadFileHeaders(data.transactionFile)
    data.headers = headers
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
    data.headers = []
  } finally {
    data.loading = false
  }
}

// 读取可用状态和类型
async function loadAvailableValues() {
  if (!data.transactionFile || !data.typeField || !data.statusField) {
    data.error = '请先选择交易文件和字段映射'
    return
  }

  data.loading = true
  data.error = ''
  data.logs.push('[INFO] 开始读取可用值...')
  scrollToBottom()

  try {
    const fileData = await ReadFileData(data.transactionFile)
    
    if (!fileData || !fileData.headers || !fileData.rows) {
      throw new Error('文件数据格式错误')
    }
    
    // 查找字段索引
    let typeIndex = -1
    let statusIndex = -1
    
    for (let i = 0; i < fileData.headers.length; i++) {
      if (fileData.headers[i] === data.typeField) {
        typeIndex = i
      }
      if (fileData.headers[i] === data.statusField) {
        statusIndex = i
      }
    }

    if (typeIndex === -1) {
      throw new Error(`未找到交易类型字段: ${data.typeField}`)
    }
    if (statusIndex === -1) {
      throw new Error(`未找到交易状态字段: ${data.statusField}`)
    }

    // 提取唯一值
    const typeSet = new Set()
    const statusSet = new Set()

    for (const row of fileData.rows) {
      if (row && row.length > typeIndex && row[typeIndex]) {
        const typeValue = String(row[typeIndex]).trim()
        if (typeValue) {
          typeSet.add(typeValue)
        }
      }
      if (row && row.length > statusIndex && row[statusIndex]) {
        const statusValue = String(row[statusIndex]).trim()
        if (statusValue) {
          statusSet.add(statusValue)
        }
      }
    }

    data.availableTypes = Array.from(typeSet).sort()
    data.availableStatuses = Array.from(statusSet).sort()

    data.logs.push(`[INFO] 读取到 ${data.availableTypes.length} 种交易类型: ${data.availableTypes.join(', ')}`)
    data.logs.push(`[INFO] 读取到 ${data.availableStatuses.length} 种交易状态: ${data.availableStatuses.join(', ')}`)
    scrollToBottom()
  } catch (err) {
    const errorMsg = err?.message || String(err) || '未知错误'
    console.error('读取可用值错误:', err)
    data.error = `读取可用值失败: ${errorMsg}`
    data.logs.push(`[ERROR] 读取可用值失败: ${errorMsg}`)
    if (err?.stack) {
      console.error('错误堆栈:', err.stack)
    }
    scrollToBottom()
  } finally {
    data.loading = false
  }
}

function getRangesForType(type) {
  if (!data.amountRanges[type]) {
    data.amountRanges[type] = [{ min: null, max: null }] // 默认全部范围
  }
  return data.amountRanges[type]
}

function addAmountRange(type) {
  if (!data.amountRanges[type]) {
    data.amountRanges[type] = []
  }
  data.amountRanges[type].push({ min: null, max: null })
}

function removeAmountRange(type, index) {
  if (data.amountRanges[type] && data.amountRanges[type].length > 1) {
    data.amountRanges[type].splice(index, 1)
  }
}

function formatAmount(amount) {
  if (amount === null || amount === undefined) return '0.00'
  return amount.toFixed(2)
}

// 透视数据：将纵向数据转换为横向表格
function pivotData() {
  if (!data.statisticsResult || data.statisticsResult.length === 0) {
    return { columns: [], rows: [] }
  }

  // 收集所有列（交易类型-金额范围的组合）
  const columnSet = new Set()
  const emailSet = new Set()
  
  for (const item of data.statisticsResult) {
    const type = item.Type || item.type
    const range = item.AmountRange || item.amountRange
    columnSet.add(`${type}-${range}`)
    
    if (data.emailField) {
      const email = item.Email || item.email || ''
      emailSet.add(email)
    }
  }

  // 排序列：按类型和范围排序
  const baseColumns = Array.from(columnSet).sort((a, b) => {
    // 使用最后一个"-"分割，因为范围可能包含"-"
    const lastDashA = a.lastIndexOf('-')
    const lastDashB = b.lastIndexOf('-')
    if (lastDashA === -1 || lastDashB === -1) {
      return a.localeCompare(b)
    }
    const typeA = a.substring(0, lastDashA)
    const rangeA = a.substring(lastDashA + 1)
    const typeB = b.substring(0, lastDashB)
    const rangeB = b.substring(lastDashB + 1)
    if (typeA !== typeB) {
      return typeA.localeCompare(typeB)
    }
    return rangeA.localeCompare(rangeB)
  })

  // 为每个基础列创建两列：记录数和总金额
  const columns = []
  for (const baseCol of baseColumns) {
    columns.push(`${baseCol}-记录数`)
    columns.push(`${baseCol}-总金额`)
  }

  // 构建行数据
  const rows = []
  
  if (data.emailField) {
    // 按邮箱分组
    const emails = Array.from(emailSet).sort()
    for (const email of emails) {
      const row = { email }
      // 初始化所有列
      for (const baseCol of baseColumns) {
        row[`${baseCol}-记录数`] = 0
        row[`${baseCol}-总金额`] = 0
      }
      
      // 填充数据
      for (const item of data.statisticsResult) {
        const itemEmail = item.Email || item.email || ''
        if (itemEmail === email) {
          const type = item.Type || item.type
          const range = item.AmountRange || item.amountRange
          const baseCol = `${type}-${range}`
          if (row.hasOwnProperty(`${baseCol}-记录数`)) {
            row[`${baseCol}-记录数`] = (item.Count !== undefined ? item.Count : item.count) || 0
            row[`${baseCol}-总金额`] = (item.TotalAmount !== undefined ? item.TotalAmount : item.totalAmount) || 0
          }
        }
      }
      rows.push(row)
    }
  } else {
    // 不按邮箱分组，只有一行总计
    const row = {}
    // 初始化所有列
    for (const baseCol of baseColumns) {
      row[`${baseCol}-记录数`] = 0
      row[`${baseCol}-总金额`] = 0
    }
    
    // 填充数据
    for (const item of data.statisticsResult) {
      const type = item.Type || item.type
      const range = item.AmountRange || item.amountRange
      const baseCol = `${type}-${range}`
      if (row.hasOwnProperty(`${baseCol}-记录数`)) {
        row[`${baseCol}-记录数`] += (item.Count !== undefined ? item.Count : item.count) || 0
        row[`${baseCol}-总金额`] += (item.TotalAmount !== undefined ? item.TotalAmount : item.totalAmount) || 0
      }
    }
    rows.push(row)
  }

  return { columns, rows }
}

// 获取单元格值
function getCellValue(row, col) {
  if (col.endsWith('-记录数')) {
    return row[col] || 0
  } else if (col.endsWith('-总金额')) {
    return formatAmount(row[col] || 0)
  }
  return ''
}

// 获取指定月份数据的透视列
function getPivotedColumns(monthResults) {
  if (!monthResults || monthResults.length === 0) {
    return []
  }
  const { columns } = pivotDataForResults(monthResults)
  return columns
}

// 获取指定月份数据的透视行
function getPivotedRows(monthResults) {
  if (!monthResults || monthResults.length === 0) {
    return []
  }
  const { rows } = pivotDataForResults(monthResults)
  return rows
}

// 为指定结果数据执行透视
function pivotDataForResults(results) {
  if (!results || results.length === 0) {
    return { columns: [], rows: [] }
  }

  // 收集所有列（交易类型-金额范围的组合）
  const columnSet = new Set()
  const emailSet = new Set()
  
  for (const item of results) {
    const type = item.Type || item.type
    const range = item.AmountRange || item.amountRange
    columnSet.add(`${type}-${range}`)
    
    if (data.emailField) {
      const email = item.Email || item.email || ''
      emailSet.add(email)
    }
  }

  // 排序列：按类型和范围排序
  const baseColumns = Array.from(columnSet).sort((a, b) => {
    const lastDashA = a.lastIndexOf('-')
    const lastDashB = b.lastIndexOf('-')
    if (lastDashA === -1 || lastDashB === -1) {
      return a.localeCompare(b)
    }
    const typeA = a.substring(0, lastDashA)
    const rangeA = a.substring(lastDashA + 1)
    const typeB = b.substring(0, lastDashB)
    const rangeB = b.substring(lastDashB + 1)
    if (typeA !== typeB) {
      return typeA.localeCompare(typeB)
    }
    return rangeA.localeCompare(rangeB)
  })

  // 为每个基础列创建两列：记录数和总金额
  const columns = []
  for (const baseCol of baseColumns) {
    columns.push(`${baseCol}-记录数`)
    columns.push(`${baseCol}-总金额`)
  }

  // 构建行数据
  const rows = []
  
  if (data.emailField) {
    // 按邮箱分组
    const emails = Array.from(emailSet).sort()
    for (const email of emails) {
      const row = { email }
      for (const baseCol of baseColumns) {
        row[`${baseCol}-记录数`] = 0
        row[`${baseCol}-总金额`] = 0
      }
      
      // 填充数据
      for (const item of results) {
        const itemEmail = item.Email || item.email || ''
        if (itemEmail === email) {
          const type = item.Type || item.type
          const range = item.AmountRange || item.amountRange
          const baseCol = `${type}-${range}`
          if (row.hasOwnProperty(`${baseCol}-记录数`)) {
            row[`${baseCol}-记录数`] = (item.Count !== undefined ? item.Count : item.count) || 0
            row[`${baseCol}-总金额`] = (item.TotalAmount !== undefined ? item.TotalAmount : item.totalAmount) || 0
          }
        }
      }
      rows.push(row)
    }
  } else {
    // 不按邮箱分组，只有一行总计
    const row = {}
    for (const baseCol of baseColumns) {
      row[`${baseCol}-记录数`] = 0
      row[`${baseCol}-总金额`] = 0
    }
    
    // 填充数据
    for (const item of results) {
      const type = item.Type || item.type
      const range = item.AmountRange || item.amountRange
      const baseCol = `${type}-${range}`
      if (row.hasOwnProperty(`${baseCol}-记录数`)) {
        row[`${baseCol}-记录数`] += (item.Count !== undefined ? item.Count : item.count) || 0
        row[`${baseCol}-总金额`] += (item.TotalAmount !== undefined ? item.TotalAmount : item.totalAmount) || 0
      }
    }
    rows.push(row)
  }

  return { columns, rows }
}

// 计算属性：透视后的列
const pivotedColumns = computed(() => {
  const { columns } = pivotData()
  return columns
})

// 计算属性：透视后的行
const pivotedRows = computed(() => {
  const { rows } = pivotData()
  return rows
})

async function calculateStatistics() {
  if (!data.transactionFile) {
    data.error = '请先选择交易文件'
    return
  }

  if (!data.amountField || !data.typeField || !data.statusField) {
    data.error = '请选择所有必需的字段'
    return
  }

  if (data.includeTypes.length === 0) {
    data.error = '请至少选择一个要统计的交易类型'
    return
  }

  // 验证金额范围配置
  for (const type of data.includeTypes) {
    const ranges = getRangesForType(type)
    if (ranges.length === 0) {
      data.error = `请为 ${type} 类型配置至少一个金额范围`
      return
    }
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''
  data.logs = ['[INFO] 开始交易统计...']
  data.statisticsResult = []
  data.statisticsResultByMonth = {}
  scrollToBottom()

  try {
    // 构建金额范围配置
    const amountRangesConfig = {}
    for (const type of data.includeTypes) {
      const ranges = getRangesForType(type)
      amountRangesConfig[type] = ranges.map(range => ({
        min: range.min === null ? null : (range.min || 0),
        max: range.max === null ? null : range.max
      }))
    }

    const result = await CalculateTransactionStatistics(
      data.transactionFile,
      data.amountField,
      data.typeField,
      data.statusField,
      data.emailField || '',
      data.timeField || '',
      data.excludeStatuses,
      data.includeTypes,
      JSON.stringify(amountRangesConfig),
      data.emailField ? 'email_type' : 'type' // 如果选择了邮箱，按邮箱+类型分组，否则只按类型分组
    )

    // 显示日志 - 兼容大小写
    if (result) {
      if (result.Logs || result.logs) {
        data.logs = result.Logs || result.logs || []
        scrollToBottom()
      }

      // 显示统计结果 - 兼容大小写
      const resultsByMonth = result.ResultsByMonth || result.resultsByMonth
      if (resultsByMonth && Object.keys(resultsByMonth).length > 0) {
        // 按年-月分组的结果
        data.statisticsResultByMonth = resultsByMonth
        data.statisticsResult = []
        const monthCount = Object.keys(resultsByMonth).length
        data.logs.push(`[INFO] 成功加载 ${monthCount} 个月份的统计结果`)
        scrollToBottom()
      } else {
        // 不按年-月分组的结果
        const results = result.Results || result.results
        if (results && results.length > 0) {
          data.statisticsResult = results
          data.statisticsResultByMonth = {}
          data.logs.push(`[INFO] 成功加载 ${results.length} 条统计结果`)
          scrollToBottom()
        } else if (results && results.length === 0) {
          data.logs.push('[WARN] 统计结果为空')
          scrollToBottom()
        } else {
          data.logs.push('[WARN] 未收到统计结果数据')
          scrollToBottom()
        }
      }

      // 显示成功消息 - 兼容大小写
      if (result.Message || result.message) {
        data.successMessage = result.Message || result.message
      }
    }
  } catch (err) {
    data.error = `统计失败: ${err.message}`
    data.logs.push(`[ERROR] ${err.message}`)
    scrollToBottom()
  } finally {
    data.loading = false
  }
}

async function exportResults() {
  const hasMonthData = data.timeField && Object.keys(data.statisticsResultByMonth).length > 0
  const hasNormalData = data.statisticsResult && data.statisticsResult.length > 0
  
  if (!hasMonthData && !hasNormalData) {
    data.error = '没有可导出的统计结果'
    return
  }

  try {
    const baseName = data.transactionFile 
      ? data.transactionFile.replace(/\.(csv|xlsx)$/i, '')
      : 'transaction_statistics'
    
    if (hasMonthData) {
      // 按年-月分组导出
      const defaultName = `${baseName}_统计结果.xlsx`
      const outputPath = await SaveFileDialog(defaultName)
      if (!outputPath) {
        // 用户取消了保存对话框
        data.logs.push('[INFO] 用户取消了文件保存')
        return
      }
      
      if (outputPath) {
        data.loading = true
        data.error = ''
        
        // 构建多表数据
        const tablesData = {}
        for (const [monthKey, monthResults] of Object.entries(data.statisticsResultByMonth)) {
          const { columns, rows } = pivotDataForResults(monthResults)
          
          const headers = []
          if (data.emailField) {
            headers.push('邮箱')
          }
          headers.push(...columns)
          
          const exportRows = rows.map(row => {
            const exportRow = []
            if (data.emailField) {
              exportRow.push(row.email || '(空)')
            }
            for (const col of columns) {
              if (col.endsWith('-记录数')) {
                exportRow.push(String(row[col] || 0))
              } else if (col.endsWith('-总金额')) {
                exportRow.push(formatAmount(row[col] || 0))
              } else {
                exportRow.push('')
              }
            }
            return exportRow
          })
          
          tablesData[monthKey] = {
            headers: headers,
            rows: exportRows
          }
        }
        
        // 调用后端导出多表函数
        console.log('准备导出多表数据:', tablesData)
        console.log('输出路径:', outputPath)
        data.logs.push(`[INFO] 准备导出 ${Object.keys(tablesData).length} 个月份的数据到: ${outputPath}`)
        scrollToBottom()
        
        try {
          await ExportMultiTableStatisticsResult(tablesData, outputPath)
          
          const monthCount = Object.keys(tablesData).length
          data.successMessage = `结果已导出到: ${outputPath}，共 ${monthCount} 个月份的数据`
          data.logs.push(`[INFO] 统计结果已导出到: ${outputPath}，共 ${monthCount} 个月份的数据`)
          scrollToBottom()
        } catch (exportErr) {
          console.error('导出多表错误:', exportErr)
          throw exportErr // 重新抛出，让外层catch处理
        }
      }
    } else {
      // 单个表导出
      const defaultName = `${baseName}_统计结果.csv`
      const outputPath = await SaveFileDialog(defaultName)
      if (!outputPath) {
        // 用户取消了保存对话框
        data.logs.push('[INFO] 用户取消了文件保存')
        return
      }
      
      if (outputPath) {
        data.loading = true
        data.error = ''
        
        // 使用透视后的数据格式导出
        const { columns, rows } = pivotData()
        
        // 构建表头
        const headers = []
        if (data.emailField) {
          headers.push('邮箱')
        }
        headers.push(...columns)
        
        // 构建数据行
        const exportRows = rows.map(row => {
          const exportRow = []
          if (data.emailField) {
            exportRow.push(row.email || '(空)')
          }
          for (const col of columns) {
            if (col.endsWith('-记录数')) {
              exportRow.push(String(row[col] || 0))
            } else if (col.endsWith('-总金额')) {
              exportRow.push(formatAmount(row[col] || 0))
            } else {
              exportRow.push('')
            }
          }
          return exportRow
        })
        
        // 构建FileData格式
        const fileData = {
          headers: headers,
          rows: exportRows
        }
        
        // 调用后端导出函数
        console.log('准备导出单表数据:', fileData)
        console.log('输出路径:', outputPath)
        data.logs.push(`[INFO] 准备导出数据到: ${outputPath}`)
        scrollToBottom()
        
        try {
          await ExportPivotedStatisticsResult(fileData, outputPath)
          
          data.successMessage = `结果已导出到: ${outputPath}`
          data.logs.push(`[INFO] 统计结果已导出到: ${outputPath}`)
          scrollToBottom()
        } catch (exportErr) {
          console.error('导出单表错误:', exportErr)
          throw exportErr // 重新抛出，让外层catch处理
        }
      }
    }
  } catch (err) {
    console.error('导出错误:', err)
    const errorMsg = err.message || String(err)
    data.error = `导出失败: ${errorMsg}`
    data.logs.push(`[ERROR] 导出失败: ${errorMsg}`)
    if (err.stack) {
      console.error('错误堆栈:', err.stack)
      data.logs.push(`[ERROR] 错误详情: ${err.stack}`)
    }
    scrollToBottom()
  } finally {
    data.loading = false
  }
}
</script>

<style scoped>
.statistics-page {
  padding: 2rem;
  max-width: 1200px;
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
  margin-bottom: 2rem;
}

.form-group {
  margin-bottom: 2rem;
}

.form-group label {
  display: block;
  color: #fff;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 1rem;
  color: #fff;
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

.filter-section {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.filter-item {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.filter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  padding: 1rem;
  background-color: rgba(0, 0, 0, 0.2);
  border-radius: 5px;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #fff;
  cursor: pointer;
  font-size: 14px;
}

.checkbox-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.amount-range-config {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.type-range-item {
  padding: 1rem;
  background-color: rgba(0, 0, 0, 0.2);
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.type-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.type-header label {
  color: #fff;
  font-size: 14px;
}

.ranges-list {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.range-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.range-input {
  flex: 1;
  padding: 0.5rem;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
}

.range-input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.range-input::placeholder {
  color: rgba(255, 255, 255, 0.5);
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

.btn-danger {
  background-color: #f44336;
  color: white;
}

.btn-danger:hover:not(:disabled) {
  background-color: #da190b;
}

.btn-clear {
  background-color: #f44336;
  color: white;
}

.btn-clear:hover:not(:disabled) {
  background-color: #da190b;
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

.result-section {
  background-color: rgba(255, 255, 255, 0.05);
  padding: 2rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  margin-bottom: 2rem;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.result-header h3 {
  color: #fff;
  margin: 0;
}

.result-table-container {
  overflow-x: auto;
}

.result-table {
  width: 100%;
  border-collapse: collapse;
  background-color: rgba(0, 0, 0, 0.2);
}

.result-table th,
.result-table td {
  padding: 0.75rem;
  text-align: left;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  color: #fff;
}

.result-table th {
  background-color: rgba(255, 255, 255, 0.1);
  font-weight: 600;
  position: sticky;
  top: 0;
}

.result-table tbody tr:hover {
  background-color: rgba(255, 255, 255, 0.05);
}

.pivot-table {
  font-size: 13px;
}

.pivot-table .row-header {
  background-color: rgba(33, 150, 243, 0.2);
  font-weight: 600;
  position: sticky;
  left: 0;
  z-index: 10;
}

.pivot-table .pivot-column {
  min-width: 100px;
  text-align: center;
  white-space: nowrap;
  background-color: rgba(255, 255, 255, 0.1);
  font-size: 12px;
}

.pivot-table .pivot-cell {
  text-align: center;
  vertical-align: middle;
  font-weight: 600;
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

.month-table-section {
  margin-bottom: 2rem;
}

.month-title {
  color: #fff;
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 1rem;
  padding: 0.75rem 1rem;
  background-color: rgba(33, 150, 243, 0.3);
  border-radius: 5px;
  border-left: 4px solid #2196F3;
}
</style>
