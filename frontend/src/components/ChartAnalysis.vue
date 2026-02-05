<template>
  <main class="analysis-page">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>数据分析</h2>
    </div>
    <p class="description">统计退款率、失败率、异常交易率等指标的分布情况，使用饼图展示</p>

    <div class="error-message" v-if="data.error">{{ data.error }}</div>
    <div class="success-message" v-if="data.successMessage">{{ data.successMessage }}</div>

    <div class="form-section">
      <div class="form-group">
        <label>数据文件</label>
        <div class="file-input-group">
          <input 
            type="text" 
            v-model="data.dataFile" 
            placeholder="选择CSV或XLSX文件"
            class="file-input"
            :disabled="data.loading"
          />
          <button class="btn btn-primary" @click="selectDataFile" :disabled="data.loading">
            选择文件
          </button>
        </div>
        <button 
          class="btn btn-secondary btn-small" 
          @click="readHeaders" 
          :disabled="data.loading || !data.dataFile"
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

      <div class="form-group">
        <label>指标类型</label>
        <select v-model="data.metricType" class="select-input" :disabled="data.loading">
          <option value="percentage_distribution">百分比分布（自定义区间）</option>
          <option value="refund_rate">退款率</option>
          <option value="failure_rate">失败率</option>
          <option value="abnormal_rate">异常交易率</option>
          <option value="status_distribution">状态分布</option>
          <option value="type_distribution">类型分布</option>
        </select>
        <small class="hint">选择要分析的指标类型</small>
      </div>

      <!-- 百分比分布配置 -->
      <div v-if="data.metricType === 'percentage_distribution'" class="form-group">
        <label>百分比列</label>
        <select v-model="data.percentageColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
        
        <div style="margin-top: 1rem;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
            <label style="margin: 0;">区间配置</label>
            <button class="btn btn-secondary btn-small" @click="addRange" :disabled="data.loading">
              添加区间
            </button>
          </div>
          <div class="ranges-list">
            <div v-for="(range, index) in data.ranges" :key="index" class="range-item">
              <input 
                type="number" 
                v-model.number="range.min" 
                placeholder="最小值"
                class="range-input"
                step="0.01"
                :disabled="data.loading"
              />
              <span style="color: #fff; margin: 0 8px;">-</span>
              <input 
                type="number" 
                v-model.number="range.max" 
                placeholder="最大值"
                class="range-input"
                step="0.01"
                :disabled="data.loading"
              />
              <span style="color: #a0aec0; margin-left: 8px;">%</span>
              <button 
                class="btn btn-small" 
                @click="removeRange(index)" 
                :disabled="data.loading"
                style="margin-left: 8px; background: rgba(239, 83, 80, 0.3); color: #EF5350;"
              >
                删除
              </button>
            </div>
            <div v-if="data.ranges.length === 0" class="hint" style="padding: 10px; text-align: center;">
              暂无区间配置，请点击"添加区间"按钮添加
            </div>
          </div>
        </div>
      </div>

      <!-- 退款率配置 -->
      <div v-if="data.metricType === 'refund_rate'" class="form-group">
        <label>总交易数列</label>
        <select v-model="data.totalCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
        <label style="margin-top: 1rem;">退款数列</label>
        <select v-model="data.refundCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
      </div>

      <!-- 失败率配置 -->
      <div v-if="data.metricType === 'failure_rate'" class="form-group">
        <label>总交易数列</label>
        <select v-model="data.totalCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
        <label style="margin-top: 1rem;">失败数列</label>
        <select v-model="data.failureCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
      </div>

      <!-- 异常交易率配置 -->
      <div v-if="data.metricType === 'abnormal_rate'" class="form-group">
        <label>总交易数列</label>
        <select v-model="data.totalCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
        <label style="margin-top: 1rem;">异常交易数列</label>
        <select v-model="data.abnormalCountColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
      </div>

      <!-- 状态分布配置 -->
      <div v-if="data.metricType === 'status_distribution'" class="form-group">
        <label>状态列</label>
        <select v-model="data.statusColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
      </div>

      <!-- 类型分布配置 -->
      <div v-if="data.metricType === 'type_distribution'" class="form-group">
        <label>类型列</label>
        <select v-model="data.typeColumn" class="select-column" :disabled="data.loading">
          <option value="">请选择</option>
          <option v-for="(header, index) in data.headers" :key="index" :value="header">
            {{ header || '(空)' }} (索引{{ index }})
          </option>
        </select>
      </div>

      <div class="form-group">
        <button 
          class="btn btn-primary btn-large" 
          @click="analyzeData" 
          :disabled="data.loading || !canAnalyze"
        >
          {{ data.loading ? '分析中...' : '开始分析' }}
        </button>
      </div>
    </div>

    <!-- 饼图展示区域 -->
    <div v-if="data.chartData && data.chartData.length > 0" class="chart-section">
      <div class="chart-header">
        <h3>分析结果</h3>
        <button class="btn btn-primary" @click="downloadChart" :disabled="data.loading">
          下载图表
        </button>
      </div>
      <div ref="chartContainer" class="chart-container"></div>
    </div>
  </main>
</template>

<script setup>
import { reactive, ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import * as echarts from 'echarts'
import { OpenFileDialog, SaveFileDialog, ReadFileHeaders, ReadFileData, SaveBase64Image } from '../../wailsjs/go/main/App'

const router = useRouter()

const data = reactive({
  dataFile: '',
  headers: [],
  metricType: 'percentage_distribution',
  percentageColumn: '',
  ranges: [
    { min: 0, max: 10 },
    { min: 10, max: 30 },
    { min: 30, max: 50 },
    { min: 50, max: null }
  ],
  totalCountColumn: '',
  refundCountColumn: '',
  failureCountColumn: '',
  abnormalCountColumn: '',
  statusColumn: '',
  typeColumn: '',
  chartData: [],
  loading: false,
  error: '',
  successMessage: ''
})

const chartContainer = ref(null)
let chartInstance = null

function goHome() {
  router.push('/')
}

const canAnalyze = computed(() => {
  if (!data.dataFile || data.headers.length === 0) {
    return false
  }
  
  switch (data.metricType) {
    case 'percentage_distribution':
      return data.percentageColumn && data.ranges.length > 0 && 
             data.ranges.every(r => r.min !== null && r.min !== undefined)
    case 'refund_rate':
      return data.totalCountColumn && data.refundCountColumn
    case 'failure_rate':
      return data.totalCountColumn && data.failureCountColumn
    case 'abnormal_rate':
      return data.totalCountColumn && data.abnormalCountColumn
    case 'status_distribution':
      return data.statusColumn
    case 'type_distribution':
      return data.typeColumn
    default:
      return false
  }
})

async function selectDataFile() {
  try {
    const result = await OpenFileDialog()
    if (result) {
      data.dataFile = result
      data.error = ''
      data.headers = []
      data.chartData = []
      if (chartInstance) {
        chartInstance.dispose()
        chartInstance = null
      }
      await readHeaders()
    }
  } catch (err) {
    data.error = `选择文件失败: ${err.message}`
  }
}

async function readHeaders() {
  if (!data.dataFile) {
    data.error = '请先选择数据文件'
    return
  }

  data.loading = true
  data.error = ''

  try {
    const headers = await ReadFileHeaders(data.dataFile)
    data.headers = headers || []
  } catch (err) {
    data.error = `读取文件表头失败: ${err.message}`
    data.headers = []
  } finally {
    data.loading = false
  }
}

async function analyzeData() {
  if (!canAnalyze.value) {
    data.error = '请完成所有必需的配置'
    return
  }

  data.loading = true
  data.error = ''
  data.successMessage = ''
  data.chartData = []

  try {
    const fileData = await ReadFileData(data.dataFile)
    
    if (!fileData || !fileData.headers || !fileData.rows) {
      throw new Error('文件数据格式错误')
    }

    let chartData = []

    switch (data.metricType) {
      case 'percentage_distribution':
        chartData = calculatePercentageDistribution(fileData)
        break
      case 'refund_rate':
        chartData = calculateRefundRate(fileData)
        break
      case 'failure_rate':
        chartData = calculateFailureRate(fileData)
        break
      case 'abnormal_rate':
        chartData = calculateAbnormalRate(fileData)
        break
      case 'status_distribution':
        chartData = calculateStatusDistribution(fileData)
        break
      case 'type_distribution':
        chartData = calculateTypeDistribution(fileData)
        break
    }

    data.chartData = chartData
    await nextTick()
    renderChart()
    data.successMessage = '分析完成！'
  } catch (err) {
    data.error = `分析失败: ${err.message}`
    console.error('分析错误:', err)
  } finally {
    data.loading = false
  }
}

function addRange() {
  data.ranges.push({ min: null, max: null })
}

function removeRange(index) {
  data.ranges.splice(index, 1)
}

function calculatePercentageDistribution(fileData) {
  const percentageIndex = fileData.headers.indexOf(data.percentageColumn)
  
  if (percentageIndex === -1) {
    throw new Error('未找到指定的百分比列')
  }

  if (data.ranges.length === 0) {
    throw new Error('请至少配置一个区间')
  }

  // 初始化每个区间的计数
  const rangeCounts = data.ranges.map(range => ({
    name: formatRangeName(range),
    value: 0,
    range: range
  }))

  // 统计每个区间的记录数
  for (const row of fileData.rows) {
    if (!row || row.length <= percentageIndex) {
      continue
    }

    const percentage = parseFloat(row[percentageIndex])
    if (isNaN(percentage)) {
      continue
    }

    // 检查百分比落在哪个区间
    for (let i = 0; i < data.ranges.length; i++) {
      const range = data.ranges[i]
      const min = range.min !== null && range.min !== undefined ? range.min : -Infinity
      const hasMax = range.max !== null && range.max !== undefined
      const max = hasMax ? range.max : Infinity

      // 判断是否在区间内
      if (percentage >= min) {
        if (!hasMax) {
          // 无上限区间，只要 >= min 就匹配
          rangeCounts[i].value++
          break
        } else if (percentage < max) {
          // 有上限区间，需要 >= min 且 < max
          rangeCounts[i].value++
          break
        }
      }
    }
  }

  return rangeCounts.filter(item => item.value > 0)
}

function formatRangeName(range) {
  const min = range.min !== null && range.min !== undefined ? range.min.toFixed(2) : '0'
  const max = range.max !== null && range.max !== undefined ? range.max.toFixed(2) : '∞'
  return `${min}% - ${max}%`
}

function calculateRefundRate(fileData) {
  const totalIndex = fileData.headers.indexOf(data.totalCountColumn)
  const refundIndex = fileData.headers.indexOf(data.refundCountColumn)
  
  if (totalIndex === -1 || refundIndex === -1) {
    throw new Error('未找到指定的列')
  }

  let totalRefund = 0
  let totalTransactions = 0
  let zeroRefund = 0
  let lowRefund = 0  // 0-10%
  let mediumRefund = 0  // 10-30%
  let highRefund = 0  // 30-50%
  let veryHighRefund = 0  // >50%

  for (const row of fileData.rows) {
    if (!row || row.length <= Math.max(totalIndex, refundIndex)) {
      continue
    }

    const total = parseFloat(row[totalIndex]) || 0
    const refund = parseFloat(row[refundIndex]) || 0

    if (total <= 0) {
      continue
    }

    totalTransactions += total
    totalRefund += refund

    const rate = (refund / total) * 100

    if (rate === 0) {
      zeroRefund++
    } else if (rate <= 10) {
      lowRefund++
    } else if (rate <= 30) {
      mediumRefund++
    } else if (rate <= 50) {
      highRefund++
    } else {
      veryHighRefund++
    }
  }

  return [
    { name: '0%', value: zeroRefund },
    { name: '0-10%', value: lowRefund },
    { name: '10-30%', value: mediumRefund },
    { name: '30-50%', value: highRefund },
    { name: '>50%', value: veryHighRefund }
  ].filter(item => item.value > 0)
}

function calculateFailureRate(fileData) {
  const totalIndex = fileData.headers.indexOf(data.totalCountColumn)
  const failureIndex = fileData.headers.indexOf(data.failureCountColumn)
  
  if (totalIndex === -1 || failureIndex === -1) {
    throw new Error('未找到指定的列')
  }

  let zeroFailure = 0
  let lowFailure = 0  // 0-10%
  let mediumFailure = 0  // 10-30%
  let highFailure = 0  // 30-50%
  let veryHighFailure = 0  // >50%

  for (const row of fileData.rows) {
    if (!row || row.length <= Math.max(totalIndex, failureIndex)) {
      continue
    }

    const total = parseFloat(row[totalIndex]) || 0
    const failure = parseFloat(row[failureIndex]) || 0

    if (total <= 0) {
      continue
    }

    const rate = (failure / total) * 100

    if (rate === 0) {
      zeroFailure++
    } else if (rate <= 10) {
      lowFailure++
    } else if (rate <= 30) {
      mediumFailure++
    } else if (rate <= 50) {
      highFailure++
    } else {
      veryHighFailure++
    }
  }

  return [
    { name: '0%', value: zeroFailure },
    { name: '0-10%', value: lowFailure },
    { name: '10-30%', value: mediumFailure },
    { name: '30-50%', value: highFailure },
    { name: '>50%', value: veryHighFailure }
  ].filter(item => item.value > 0)
}

function calculateAbnormalRate(fileData) {
  const totalIndex = fileData.headers.indexOf(data.totalCountColumn)
  const abnormalIndex = fileData.headers.indexOf(data.abnormalCountColumn)
  
  if (totalIndex === -1 || abnormalIndex === -1) {
    throw new Error('未找到指定的列')
  }

  let zeroAbnormal = 0
  let lowAbnormal = 0  // 0-10%
  let mediumAbnormal = 0  // 10-30%
  let highAbnormal = 0  // 30-50%
  let veryHighAbnormal = 0  // >50%

  for (const row of fileData.rows) {
    if (!row || row.length <= Math.max(totalIndex, abnormalIndex)) {
      continue
    }

    const total = parseFloat(row[totalIndex]) || 0
    const abnormal = parseFloat(row[abnormalIndex]) || 0

    if (total <= 0) {
      continue
    }

    const rate = (abnormal / total) * 100

    if (rate === 0) {
      zeroAbnormal++
    } else if (rate <= 10) {
      lowAbnormal++
    } else if (rate <= 30) {
      mediumAbnormal++
    } else if (rate <= 50) {
      highAbnormal++
    } else {
      veryHighAbnormal++
    }
  }

  return [
    { name: '0%', value: zeroAbnormal },
    { name: '0-10%', value: lowAbnormal },
    { name: '10-30%', value: mediumAbnormal },
    { name: '30-50%', value: highAbnormal },
    { name: '>50%', value: veryHighAbnormal }
  ].filter(item => item.value > 0)
}

function calculateStatusDistribution(fileData) {
  const statusIndex = fileData.headers.indexOf(data.statusColumn)
  
  if (statusIndex === -1) {
    throw new Error('未找到指定的列')
  }

  const statusMap = new Map()

  for (const row of fileData.rows) {
    if (!row || row.length <= statusIndex) {
      continue
    }

    const status = String(row[statusIndex]).trim()
    if (status) {
      statusMap.set(status, (statusMap.get(status) || 0) + 1)
    }
  }

  return Array.from(statusMap.entries()).map(([name, value]) => ({ name, value }))
}

function calculateTypeDistribution(fileData) {
  const typeIndex = fileData.headers.indexOf(data.typeColumn)
  
  if (typeIndex === -1) {
    throw new Error('未找到指定的列')
  }

  const typeMap = new Map()

  for (const row of fileData.rows) {
    if (!row || row.length <= typeIndex) {
      continue
    }

    const type = String(row[typeIndex]).trim()
    if (type) {
      typeMap.set(type, (typeMap.get(type) || 0) + 1)
    }
  }

  return Array.from(typeMap.entries()).map(([name, value]) => ({ name, value }))
}

function renderChart() {
  if (!chartContainer.value || !data.chartData || data.chartData.length === 0) {
    return
  }

  if (chartInstance) {
    chartInstance.dispose()
  }

  chartInstance = echarts.init(chartContainer.value, null, {
    renderer: 'canvas'
  })

  // 计算总数用于显示百分比
  const total = data.chartData.reduce((sum, item) => sum + item.value, 0)

  const option = {
    title: {
      text: getMetricTitle(),
      left: 'center',
      textStyle: {
        color: '#fff',
        fontSize: 18,
        fontWeight: 'bold'
      }
    },
    tooltip: {
      trigger: 'item',
      formatter: (params) => {
        const percent = ((params.value / total) * 100).toFixed(2)
        return `${params.seriesName}<br/>${params.name}: ${params.value} (${percent}%)`
      }
    },
    legend: {
      orient: 'vertical',
      left: 'left',
      textStyle: {
        color: '#fff',
        fontSize: 12
      },
      itemGap: 10
    },
    series: [
      {
        name: getMetricTitle(),
        type: 'pie',
        radius: ['40%', '70%'], // 环形图
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#1b2636',
          borderWidth: 2
        },
        label: {
          show: true,
          formatter: '{b}\n{d}%',
          color: '#fff',
          fontSize: 12
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 14,
            fontWeight: 'bold'
          },
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        },
        labelLine: {
          show: true,
          lineStyle: {
            color: '#fff'
          }
        },
        data: data.chartData
      }
    ]
  }

  chartInstance.setOption(option)

  // 响应式调整
  window.addEventListener('resize', handleResize)
}

function getMetricTitle() {
  const titles = {
    percentage_distribution: '百分比分布',
    refund_rate: '退款率分布',
    failure_rate: '失败率分布',
    abnormal_rate: '异常交易率分布',
    status_distribution: '状态分布',
    type_distribution: '类型分布'
  }
  return titles[data.metricType] || '数据分析'
}

function handleResize() {
  if (chartInstance) {
    chartInstance.resize()
  }
}

async function downloadChart() {
  if (!chartInstance) {
    data.error = '没有可下载的图表'
    return
  }

  try {
    const defaultName = data.dataFile 
      ? data.dataFile.replace(/\.(csv|xlsx)$/i, '_' + data.metricType + '_chart.png')
      : 'data_analysis_chart.png'
    
    const outputPath = await SaveFileDialog(defaultName)
    if (!outputPath) {
      return // 用户取消了保存
    }

    data.loading = true
    data.error = ''
    
    // 获取图表的base64数据
    const base64Data = chartInstance.getDataURL({
      type: 'png',
      pixelRatio: 2,
      backgroundColor: '#1b2636'
    })
    
    if (!base64Data) {
      throw new Error('无法生成图表图片')
    }
    
    await SaveBase64Image(base64Data, outputPath)
    
    data.successMessage = `图表已保存到: ${outputPath}`
  } catch (err) {
    data.error = `下载失败: ${err.message}`
    console.error('下载图表错误:', err)
  } finally {
    data.loading = false
  }
}

onMounted(() => {
  // 组件挂载时的初始化
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.analysis-page {
  min-height: 100vh;
  padding: 20px;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
  color: #fff;
}

.header-bar {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 10px;
}

.header-bar h2 {
  margin: 0;
  font-size: 28px;
  font-weight: 600;
}

.description {
  color: #a0aec0;
  margin-bottom: 30px;
  font-size: 14px;
}

.form-section {
  background: rgba(255, 255, 255, 0.05);
  border-radius: 10px;
  padding: 30px;
  margin-bottom: 30px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: #fff;
  font-weight: 500;
}

.file-input-group {
  display: flex;
  gap: 10px;
}

.file-input {
  flex: 1;
  padding: 10px;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
}

.select-column,
.select-input {
  width: 100%;
  padding: 10px;
  border-radius: 5px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
}

.headers-display {
  margin-top: 10px;
}

.headers-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}

.header-tag {
  padding: 4px 8px;
  background: rgba(102, 126, 234, 0.3);
  border-radius: 4px;
  font-size: 12px;
}

.chart-section {
  background: rgba(255, 255, 255, 0.05);
  border-radius: 10px;
  padding: 30px;
  margin-top: 30px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.chart-header h3 {
  margin: 0;
  font-size: 20px;
}

.chart-container {
  width: 100%;
  height: 500px;
  min-height: 500px;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
}

.btn-back {
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  padding: 8px 16px;
}

.btn-large {
  padding: 12px 30px;
  font-size: 16px;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.error-message {
  background: rgba(239, 83, 80, 0.2);
  border: 1px solid #EF5350;
  color: #EF5350;
  padding: 12px;
  border-radius: 5px;
  margin-bottom: 20px;
}

.success-message {
  background: rgba(76, 175, 80, 0.2);
  border: 1px solid #4CAF50;
  color: #4CAF50;
  padding: 12px;
  border-radius: 5px;
  margin-bottom: 20px;
}

.hint {
  color: #a0aec0;
  font-size: 12px;
}

.ranges-list {
  background: rgba(255, 255, 255, 0.05);
  border-radius: 5px;
  padding: 10px;
  max-height: 300px;
  overflow-y: auto;
}

.range-item {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
  padding: 8px;
  background: rgba(255, 255, 255, 0.03);
  border-radius: 4px;
}

.range-item:last-child {
  margin-bottom: 0;
}

.range-input {
  flex: 1;
  padding: 6px 10px;
  border-radius: 4px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 14px;
}

.range-input::placeholder {
  color: rgba(255, 255, 255, 0.5);
}

.range-input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
