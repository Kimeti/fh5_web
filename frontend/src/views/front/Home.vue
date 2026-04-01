<template>
  <div class="home">
    <!-- Step 1: 输入卡密 -->
    <el-card v-if="step === 1" class="step-card">
      <h2 class="step-title">第一步：验证卡密</h2>
      <el-input v-model="cardCode" placeholder="请输入卡密" size="large" clearable @keyup.enter="handleVerify" />
      <el-button type="primary" size="large" style="width: 100%; margin-top: 16px" :loading="verifying"
        @click="handleVerify">
        验 证
      </el-button>

      <!-- 历史记录 -->
      <template v-if="historySearched">
        <el-divider />
        <h3 style="margin-bottom: 12px; color: #303133;">历史记录</h3>
        <el-table :data="historyTasks" stripe v-loading="historyLoading" empty-text="暂无记录" size="small">
          <el-table-column prop="id" label="任务ID" width="70" />
          <el-table-column prop="account" label="账号" min-width="120" />
          <el-table-column prop="purchase_quantity" label="数量" width="70" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="statusType(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="设备" width="120">
            <template #default="{ row }">{{ row.device?.name || '-' }}</template>
          </el-table-column>
          <el-table-column prop="result_message" label="结果" min-width="140" show-overflow-tooltip />
          <el-table-column label="时间" width="160">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="70">
            <template #default="{ row }">
              <el-button size="small" text type="primary" @click="$router.push(`/status/${row.id}`)">详情</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-card>

    <!-- Step 2: 输入账号信息 -->
    <el-card v-if="step === 2" class="step-card">
      <h2 class="step-title">第二步：填写任务信息</h2>
      <el-descriptions :column="2" border style="margin-bottom: 20px">
        <el-descriptions-item label="卡密类型">{{ cardInfo.card_type }}</el-descriptions-item>
        <el-descriptions-item label="剩余次数">{{ cardInfo.remaining }}</el-descriptions-item>
        <el-descriptions-item label="有效期">
          {{ cardInfo.expires_at ? formatTime(cardInfo.expires_at) : '永久' }}
        </el-descriptions-item>
      </el-descriptions>

      <el-form :model="taskForm" label-width="100px">
        <el-form-item label="游戏账号">
          <el-input v-model="taskForm.account" placeholder="请输入游戏账号" />
        </el-form-item>
        <el-form-item label="游戏密码">
          <el-input v-model="taskForm.password" placeholder="请输入游戏密码" />
        </el-form-item>
        <el-form-item label="购买数量">
          <el-input-number v-model="taskForm.purchase_quantity" :min="1" />
        </el-form-item>
      </el-form>

      <div style="display: flex; gap: 12px; margin-top: 8px">
        <el-button size="large" @click="step = 1">返回</el-button>
        <el-button type="primary" size="large" style="flex: 1" :loading="submitting" @click="handleSubmit">
          提交任务
        </el-button>
      </div>
    </el-card>

    <!-- Step 3: 任务已提交 -->
    <el-card v-if="step === 3" class="step-card">
      <el-result :icon="submitResult.status === 'queued' ? 'warning' : 'success'"
        :title="submitResult.status === 'queued' ? '任务排队中' : '任务已提交'" :sub-title="submitResult.message">
        <template #extra>
          <p style="color: #909399; margin-bottom: 16px">
            <template v-if="submitResult.device">分配设备：{{ submitResult.device }} | </template>
            任务ID：{{ submitResult.task_id }}
          </p>
          <el-button type="primary" @click="goToStatus">查看任务状态</el-button>
          <el-button @click="reset">继续上号</el-button>
        </template>
      </el-result>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { verifyCard, submitTask, getTasksByCard } from '../../api/task'

const router = useRouter()
const step = ref(1)
const cardCode = ref('')
const verifying = ref(false)
const submitting = ref(false)

const cardInfo = ref({ card_type: '', remaining: 0, expires_at: '' })
const taskForm = reactive({ account: '', password: '', purchase_quantity: 1 })
const submitResult = ref({ task_id: 0, device: '', message: '', status: '' })

const historyTasks = ref<any[]>([])
const historyLoading = ref(false)
const historySearched = ref(false)

function statusType(s: string) {
  const map: Record<string, string> = { queued: 'info', running: 'warning', completed: 'success', failed: 'danger' }
  return map[s] || 'info'
}

function statusText(s: string) {
  const map: Record<string, string> = { queued: '排队中', running: '进行中', completed: '已完成', failed: '已失败' }
  return map[s] || s
}

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

async function handleVerify() {
  if (!cardCode.value.trim()) {
    ElMessage.warning('请输入卡密')
    return
  }
  verifying.value = true
  try {
    const { data } = await verifyCard(cardCode.value.trim())
    cardInfo.value = data
    step.value = 2
    // 同时加载历史记录
    fetchHistory()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '验证失败')
  } finally {
    verifying.value = false
  }
}

async function handleSubmit() {
  if (!taskForm.account || !taskForm.password) {
    ElMessage.warning('请填写游戏账号和密码')
    return
  }
  submitting.value = true
  try {
    const { data } = await submitTask({
      code: cardCode.value.trim(),
      account: taskForm.account,
      password: taskForm.password,
      purchase_quantity: taskForm.purchase_quantity,
    })
    submitResult.value = data
    step.value = 3
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '提交失败')
  } finally {
    submitting.value = false
  }
}

function goToStatus() {
  router.push(`/status/${submitResult.value.task_id}`)
}

async function fetchHistory() {
  historyLoading.value = true
  historySearched.value = true
  try {
    const { data } = await getTasksByCard(cardCode.value.trim())
    historyTasks.value = data.data || []
  } catch {
    historyTasks.value = []
  } finally {
    historyLoading.value = false
  }
}

function reset() {
  step.value = 1
  cardCode.value = ''
  taskForm.account = ''
  taskForm.password = ''
  taskForm.purchase_quantity = 1
  historySearched.value = false
  historyTasks.value = []
}
</script>

<style scoped>
.home {
  display: flex;
  justify-content: center;
  padding-top: 40px;
}

.step-card {
  width: 100%;
  max-width: 900px;
}

.step-card :deep(.el-card__body) {
  padding: 32px;
}

.step-title {
  text-align: center;
  margin-bottom: 24px;
  font-size: 20px;
  color: #303133;
}
</style>
