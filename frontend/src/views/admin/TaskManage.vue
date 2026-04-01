<template>
  <div style="flex: 1; overflow: hidden; display: flex; flex-direction: column">
    <el-card style="flex: 1; overflow: hidden; display: flex; flex-direction: column" :body-style="{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column' }">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>任务管理</span>
          <el-select v-model="filters.status" placeholder="状态筛选" clearable style="width: 140px" @change="fetchTasks">
            <el-option label="排队中" value="queued" />
            <el-option label="进行中" value="running" />
            <el-option label="已完成" value="completed" />
            <el-option label="已失败" value="failed" />
          </el-select>
        </div>
      </template>

      <el-table :data="tasks" stripe v-loading="loading" style="flex: 1" height="100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="卡密" width="200">
          <template #default="{ row }">
            <el-text truncated>{{ row.card?.code || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column label="设备" width="140">
          <template #default="{ row }">{{ row.device?.name || row.device?.device_code || '-' }}</template>
        </el-table-column>
        <el-table-column prop="account" label="账号" width="160" />
        <el-table-column prop="password" label="密码" width="140" />
        <el-table-column prop="purchase_quantity" label="购买数量" width="100" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="taskStatusType(row.status)">{{ taskStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="result_message" label="结果" min-width="200" show-overflow-tooltip />
        <el-table-column prop="ip_address" label="IP" width="140" />
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 16px; display: flex; justify-content: flex-end">
        <el-pagination v-model:current-page="filters.page" :page-size="20" :total="total"
          layout="total, prev, pager, next" @current-change="fetchTasks" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { listAllTasks } from '../../api/task'

const tasks = ref<any[]>([])
const loading = ref(false)
const total = ref(0)
const filters = reactive({ page: 1, status: '' })

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

function taskStatusType(s: string) {
  const map: Record<string, string> = { queued: 'info', running: 'warning', completed: 'success', failed: 'danger' }
  return map[s] || 'info'
}

function taskStatusText(s: string) {
  const map: Record<string, string> = { queued: '排队中', running: '进行中', completed: '已完成', failed: '已失败' }
  return map[s] || s
}

async function fetchTasks() {
  loading.value = true
  try {
    const { data } = await listAllTasks({ page: filters.page, page_size: 20, status: filters.status })
    tasks.value = data.data || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchTasks()
})
</script>
