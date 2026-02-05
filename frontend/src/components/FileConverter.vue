<template>
  <main class="file-converter">
    <div class="header-bar">
      <button class="btn btn-back" @click="goHome">← 返回首页</button>
      <h2>文件转换</h2>
    </div>
    <p class="description">支持CSV和XLSX格式之间的转换，以及批量转换和文件合并</p>

    <div class="converter-grid">
      <div class="converter-card" @click="navigateToCsvToXlsx">
        <div class="converter-icon">📄→📊</div>
        <h3>CSV转XLSX</h3>
        <p>将CSV文件转换为Excel格式</p>
      </div>

      <div class="converter-card" @click="navigateToXlsxToCsv">
        <div class="converter-icon">📊→📄</div>
        <h3>XLSX转CSV</h3>
        <p>将Excel文件转换为CSV格式</p>
      </div>

      <div class="converter-card" @click="navigateToBatchCsvToXlsx">
        <div class="converter-icon">📚→📊</div>
        <h3>批量CSV转XLSX</h3>
        <p>批量将多个CSV文件转换为Excel格式</p>
      </div>

      <div class="converter-card" @click="navigateToMergeCsv">
        <div class="converter-icon">🔗</div>
        <h3>简单合并CSV文件</h3>
        <p>将多个CSV文件合并为一个文件</p>
      </div>

      <div class="converter-card" @click="navigateToMergeFilesByColumn">
        <div class="converter-icon">🔀</div>
        <h3>按列合并文件</h3>
        <p>根据指定列（如useremail）合并多个文件的指标</p>
      </div>

      <div class="converter-card" @click="navigateToTimezoneConverter">
        <div class="converter-icon">🌍</div>
        <h3>时区转换</h3>
        <p>将文件中的时间列从源时区转换为目标时区</p>
      </div>
    </div>
  </main>
</template>

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

function goHome() {
  router.push('/')
}

function navigateToCsvToXlsx() {
  router.push('/file-converter/csv-to-xlsx')
}

function navigateToXlsxToCsv() {
  router.push('/file-converter/xlsx-to-csv')
}

function navigateToBatchCsvToXlsx() {
  router.push('/file-converter/batch-csv-to-xlsx')
}

function navigateToMergeCsv() {
  router.push('/file-converter/merge-csv')
}

function navigateToMergeFilesByColumn() {
  router.push('/file-converter/merge-files-by-column')
}

function navigateToTimezoneConverter() {
  router.push('/file-converter/timezone-converter')
}
</script>

<style scoped>
.file-converter {
  min-height: 100vh;
  padding: 40px 20px;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
}

.header-bar {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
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
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
}

.converter-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 30px;
  max-width: 1200px;
  margin: 0 auto;
}

.converter-card {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px;
  padding: 40px 30px;
  cursor: pointer;
  transition: all 0.3s ease;
  backdrop-filter: blur(10px);
  text-align: center;
}

.converter-card:hover {
  transform: translateY(-5px);
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(102, 126, 234, 0.5);
  box-shadow: 0 10px 30px rgba(102, 126, 234, 0.2);
}

.converter-icon {
  font-size: 48px;
  margin-bottom: 20px;
}

.converter-card h3 {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #fff;
}

.converter-card p {
  font-size: 14px;
  color: #a0aec0;
  line-height: 1.6;
}
</style>
