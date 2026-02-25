<template>
  <div class="home-container">
    <div class="home-header">
      <h1>数据核对工具</h1>
      <p class="subtitle">综合性数据处理脚本集合</p>
    </div>

    <div class="features-grid">
      <div
        v-for="key in enabledFeatures"
        :key="key"
        class="feature-card"
        @click="navigateTo(featureMeta[key].path)"
      >
        <div class="feature-icon">{{ featureMeta[key].icon }}</div>
        <h2>{{ featureMeta[key].name }}</h2>
        <p>{{ featureMeta[key].desc }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { getEnabledFeatures, FEATURE_META } from '../featureProfiles.js'

const router = useRouter()
const enabledFeatures = getEnabledFeatures()
const featureMeta = FEATURE_META

function navigateTo(path) {
  router.push(path)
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
