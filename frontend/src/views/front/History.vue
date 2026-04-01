<template>
  <div class="history-page">
    <el-card class="history-card">
      <h2 class="title">历史记录</h2>
      <el-input v-model="code" placeholder="输入卡密查询历史记录" size="large" @keyup.enter="fetchHistory" clearable>
        <template #append>
          <el-button :loading="loading" @click="fetchHistory">查询</el-button>
        </template>
      </el-input>

      <template v-if="searched">
        <div v-if="cardInfo" style="margin-top: 16px">
          <el-tag type="info" size="large">剩余次数：{{ cardInfo.remaining }}</el-tag>
        </div>

        <el-table :data="tasks" stripe style="margin-top: 16px" v-loading="loading" empty-text="暂无记录">
          <el-table-column prop="id" label="任务ID" width="80" />
          <el-table-column prop="account" label="账号" width="160" />
          <el-table-column prop="purchase_quantity" label="购买数量" width="100" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="设备" width="140">
            <template #default="{ row }">{{ row.device?.name || '-' }}</template>
          </el-table-column>
          <el-table-column prop="result_message" label="结果" min-width="160" show-overflow-tooltip />
          <el-table-column label="时间" width="170">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="80">
            <template #default="{ row }">
              <el-button size="small" text type="primary" @click="$router.push(`/status/${row.id}`)">详情</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getTasksByCard } from '../../api/task'

const code = ref('')
const tasks = ref<any[]>([])
const cardInfo = ref<any>(null)
const loading = ref(false)
const searched = ref(false)

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

function statusType(s: string) {
  const map: Record<string, string> = { queued: 'info', running: 'warning', completed: 'success', failed: 'danger' }
  return map[s] || 'info'
}

function statusText(s: string) {
  const map: Record<string, string> = { queued: '排队中', running: '进行中', completed: '已完成', failed: '已失败' }
  return map[s] || s
}

async function fetchHistory() {
  if (!code.value.trim()) {
    ElMessage.warning('请输入卡密')
    return
  }
  loading.value = true
  searched.value = true
  try {
    const { data } = await getTasksByCard(code.value.trim())
    tasks.value = data.data || []
    cardInfo.value = { remaining: data.remaining }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '查询失败')
    tasks.value = []
    cardInfo.value = null
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.history-page {
  display: flex;
  justify-content: center;
  padding-top: 40px;
}

.history-card {
  width: 100%;
}

.title {
  text-align: center;
  margin-bottom: 20px;
  color: #303133;
}
</style>
