<template>
  <div class="front-layout">
    <el-header class="front-header">
      <div class="header-content">
        <span class="logo">FH5 上号器</span>
      </div>
    </el-header>
    <el-main class="front-main">
      <router-view />
    </el-main>
  </div>
</template>

<script setup lang="ts">
</script>

<style scoped>
.front-layout {
  min-height: 100vh;
  background: #f5f7fa;
}

.front-header {
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
  padding: 0 20px;
}

.logo {
  color: #303133;
  font-size: 20px;
  font-weight: bold;
  letter-spacing: 2px;
}

.nav-link {
  color: #606266;
  text-decoration: none;
  margin-left: 24px;
  font-size: 15px;
  transition: color 0.2s;
}

.nav-link:hover,
.nav-link.router-link-active {
  color: #409eff;
}

.front-main {
  padding: 32px 20px;
}
</style>
