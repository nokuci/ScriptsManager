<template>
  <div class="not-found">
    <h1>404</h1>
    <p>页面不存在或当前版本未开放该功能</p>
    <router-link to="/" class="link">返回首页</router-link>
  </div>
</template>

<script setup>
</script>

<style scoped>
.not-found {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1b2636 0%, #2a3a4f 100%);
  color: #fff;
}
.not-found h1 {
  font-size: 4rem;
  margin-bottom: 1rem;
}
.not-found p {
  color: #a0aec0;
  margin-bottom: 2rem;
}
.link {
  color: #667eea;
  text-decoration: none;
}
.link:hover {
  text-decoration: underline;
}
</style>
