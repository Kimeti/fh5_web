<template>
  <el-container style="height: 100vh; overflow: hidden">
    <el-aside width="220px" style="background: #f5f7fa">
      <div style="font-size: 18px; font-weight: bold; padding: 20px; text-align: center">
        FH5 管理后台
      </div>
      <el-menu :default-active="route.path" router>
        <el-menu-item index="/admin/cards">
          <el-icon>
            <Ticket />
          </el-icon>
          <span>卡密管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/card-types">
          <el-icon>
            <Collection />
          </el-icon>
          <span>卡密类型</span>
        </el-menu-item>
        <el-menu-item index="/admin/devices">
          <el-icon>
            <Monitor />
          </el-icon>
          <span>设备管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/tasks">
          <el-icon>
            <List />
          </el-icon>
          <span>任务管理</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header
        style="display: flex; align-items: center; justify-content: flex-end">
        <span style="margin-right: 16px">{{ auth.username }}</span>
        <el-button type="danger" text @click="handleLogout">退出登录</el-button>
      </el-header>
      <el-main style="overflow: hidden; display: flex; flex-direction: column">
        <router-view style="flex: 1; overflow: hidden; display: flex; flex-direction: column" />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

function handleLogout() {
  auth.logout()
  router.push({ name: 'AdminLogin' })
}
</script>

<style scoped>
:deep(.el-menu) {
  border-right: none;
  background: #f5f7fa;
}
</style>
