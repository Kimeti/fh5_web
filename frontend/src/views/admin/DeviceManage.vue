<template>
  <div style="flex: 1; overflow: hidden; display: flex; flex-direction: column">
    <!-- Stats -->
    <el-row :gutter="16" style="margin-bottom: 16px; flex-shrink: 0">
      <el-col :span="6">
        <el-card shadow="hover">
          <el-statistic title="总设备数" :value="stats.total" />
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <el-statistic title="在线" :value="stats.online">
            <template #suffix><span style="color:#67c23a; font-size:14px"> 台</span></template>
          </el-statistic>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <el-statistic title="忙碌" :value="stats.busy">
            <template #suffix><span style="color:#e6a23c; font-size:14px"> 台</span></template>
          </el-statistic>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <el-statistic title="离线" :value="stats.offline">
            <template #suffix><span style="color:#909399; font-size:14px"> 台</span></template>
          </el-statistic>
        </el-card>
      </el-col>
    </el-row>

    <el-card style="flex: 1; overflow: hidden; display: flex; flex-direction: column" :body-style="{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column' }">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>设备列表</span>
          <el-button @click="fetchAll">刷新</el-button>
        </div>
      </template>

      <el-table :data="devices" stripe v-loading="loading" style="flex: 1" height="100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="device_code" label="设备码" min-width="200" />
        <el-table-column prop="name" label="设备名" width="150" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="当前任务" min-width="180">
          <template #default="{ row }">
            <template v-if="row.current_task">
              #{{ row.current_task.id }} {{ row.current_task.account }}
            </template>
            <span v-else style="color: #909399">-</span>
          </template>
        </el-table-column>
        <el-table-column label="最后心跳" width="180">
          <template #default="{ row }">
            {{ row.last_heartbeat ? formatTime(row.last_heartbeat) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 16px; display: flex; justify-content: flex-end">
        <el-pagination v-model:current-page="page" :page-size="20" :total="total"
          layout="total, prev, pager, next" @current-change="fetchDevices" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listDevices, getDeviceStats, deleteDevice } from '../../api/device'

const devices = ref<any[]>([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const stats = ref({ total: 0, online: 0, offline: 0, busy: 0 })
let timer: ReturnType<typeof setInterval>

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

function statusType(s: string) {
  return s === 'online' ? 'success' : s === 'busy' ? 'warning' : 'info'
}

function statusText(s: string) {
  return s === 'online' ? '在线' : s === 'busy' ? '忙碌' : '离线'
}

async function fetchDevices() {
  loading.value = true
  try {
    const { data } = await listDevices({ page: page.value, page_size: 20 })
    devices.value = data.data || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

async function fetchStats() {
  const { data } = await getDeviceStats()
  stats.value = data
}

function fetchAll() {
  fetchDevices()
  fetchStats()
}

async function handleDelete(row: any) {
  await ElMessageBox.confirm('确定删除该设备？', '提示', { type: 'warning' })
  try {
    await deleteDevice(row.id)
    ElMessage.success('删除成功')
    fetchAll()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '删除失败')
  }
}

onMounted(() => {
  fetchAll()
  timer = setInterval(fetchAll, 10000) // Auto-refresh every 10s
})

onUnmounted(() => {
  clearInterval(timer)
})
</script>
