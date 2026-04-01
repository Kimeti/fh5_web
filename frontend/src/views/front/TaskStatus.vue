<template>
  <div class="task-status">
    <el-card class="status-card">
      <h2 class="title">任务状态</h2>

      <div v-if="loading" style="text-align: center; padding: 40px">
        <el-icon class="is-loading" :size="32">
          <Loading />
        </el-icon>
        <p style="color: #909399; margin-top: 12px">加载中...</p>
      </div>

      <template v-else-if="task">
        <div class="status-icon-wrapper">
          <el-icon v-if="task.status === 'queued'" :size="64" color="#909399">
            <Clock />
          </el-icon>
          <el-icon v-else-if="task.status === 'running'" :size="64" color="#e6a23c" class="is-loading">
            <Loading />
          </el-icon>
          <el-icon v-else-if="task.status === 'completed'" :size="64" color="#67c23a">
            <CircleCheck />
          </el-icon>
          <el-icon v-else :size="64" color="#f56c6c">
            <CircleClose />
          </el-icon>
        </div>

        <el-descriptions :column="1" border style="margin-top: 24px">
          <el-descriptions-item label="任务ID">{{ task.id }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="statusType(task.status)">{{ statusText(task.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="账号">{{ task.account }}</el-descriptions-item>
          <el-descriptions-item label="购买数量">{{ task.purchase_quantity }}</el-descriptions-item>
          <el-descriptions-item label="设备">{{ task.device?.name || task.device?.device_code || '-'
            }}</el-descriptions-item>
          <el-descriptions-item label="结果" v-if="task.result_message">{{ task.result_message }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatTime(task.created_at) }}</el-descriptions-item>
        </el-descriptions>

        <div style="text-align: center; margin-top: 20px">
          <el-button @click="$router.push('/')">返回首页</el-button>
          <el-button v-if="task.status === 'queued' || task.status === 'running'" type="primary" :loading="refreshing"
            @click="fetchTask">刷新状态</el-button>
        </div>
      </template>

      <el-empty v-else description="任务不存在" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getTaskStatus } from '../../api/task'

const route = useRoute()
const task = ref<any>(null)
const loading = ref(true)
const refreshing = ref(false)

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

async function fetchTask() {
  refreshing.value = true
  try {
    const id = Number(route.params.id)
    const { data } = await getTaskStatus(id)
    task.value = data.data
  } catch {
    task.value = null
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

onMounted(() => {
  fetchTask()
})
</script>

<style scoped>
.task-status {
  display: flex;
  justify-content: center;
  padding-top: 40px;
}

.status-card {
  width: 100%;
  max-width: 520px;
}

.title {
  text-align: center;
  margin-bottom: 16px;
  color: #303133;
}

.status-icon-wrapper {
  text-align: center;
  padding: 16px 0;
}
</style>
