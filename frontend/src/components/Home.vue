<template>
  <div class="home-container">
    <div class="home-header">
      <h1>数据核对工具</h1>
      <p class="subtitle">综合性数据处理脚本集合</p>
    </div>
    
    <div class="features-grid">
      <div class="feature-card" @click="navigateToApiDbCheck">
        <div class="feature-icon">📊</div>
        <h2>核对API-DB交易数据</h2>
        <p>对比API和数据库的交易数据，进行全连接并生成核对结果</p>
      </div>
      
      <div class="feature-card" @click="navigateToFileConverter">
        <div class="feature-icon">🔄</div>
        <h2>文件转换</h2>
        <p>支持CSV和XLSX格式之间的转换，以及批量转换和文件合并</p>
      </div>
      
      <div class="feature-card" @click="navigateToExchangeRateCalculator">
        <div class="feature-icon">💰</div>
        <h2>汇率计算</h2>
        <p>根据交易时间和货币，计算实汇金额和汇率差</p>
      </div>
      
      <div class="feature-card" @click="navigateToTransactionStatistics">
        <div class="feature-icon">📈</div>
        <h2>交易统计</h2>
        <p>按类型和金额范围统计交易记录，支持多维度分组分析</p>
      </div>
      
      <div class="feature-card" @click="navigateToDataAnalysis">
        <div class="feature-icon">📊</div>
        <h2>数据分析</h2>
        <p>统计退款率、失败率、异常交易率等指标的分布情况，使用饼图展示</p>
      </div>
      
      <div class="feature-card" @click="navigateToAnomalyDetection">
        <div class="feature-icon">⚠️</div>
        <h2>异常交易判断</h2>
        <p>根据时间间隔识别连续发生的异常交易，支持按卡号或类型分组</p>
      </div>

      <div class="feature-card" @click="navigateToFbConsumptionCalc">
        <div class="feature-icon">📉</div>
        <h2>FB消耗计算</h2>
        <p>账户中心：上传消耗表、原始表、账户状态表，选择子表并读取表头</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

function navigateToApiDbCheck() {
  router.push('/api-db-check')
}

function navigateToFileConverter() {
  router.push('/file-converter')
}

function navigateToExchangeRateCalculator() {
  router.push('/exchange-rate-calculator')
}

function navigateToTransactionStatistics() {
  router.push('/transaction-statistics')
}

function navigateToDataAnalysis() {
  router.push('/data-analysis')
}

function navigateToAnomalyDetection() {
  router.push('/anomaly-detection')
}

function navigateToFbConsumptionCalc() {
  router.push('/fb-consumption-calc')
}
</script>

<style scoped>
.home-container {
  min-height: 100vh;
  padding: 40px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
}

.home-header {
  text-align: center;
  margin-bottom: 60px;
}

.home-header h1 {
  font-size: 48px;
  font-weight: 700;
  margin-bottom: 10px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.subtitle {
  font-size: 18px;
  color: #a0aec0;
  font-weight: 300;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 30px;
  max-width: 1200px;
  width: 100%;
}

.feature-card {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px;
  padding: 40px 30px;
  cursor: pointer;
  transition: all 0.3s ease;
  backdrop-filter: blur(10px);
}

.feature-card:hover {
  transform: translateY(-5px);
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(102, 126, 234, 0.5);
  box-shadow: 0 10px 30px rgba(102, 126, 234, 0.2);
}

.feature-icon {
  font-size: 48px;
  margin-bottom: 20px;
  text-align: center;
}

.feature-card h2 {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #fff;
  text-align: center;
}

.feature-card p {
  font-size: 14px;
  color: #a0aec0;
  line-height: 1.6;
  text-align: center;
}
</style>
