<template>
  <div style="flex: 1; overflow: hidden; display: flex; flex-direction: column">
    <el-card style="flex: 1; overflow: hidden; display: flex; flex-direction: column"
      :body-style="{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column' }">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>卡密管理</span>
          <div style="display: flex; gap: 8px">
            <el-button type="primary" @click="showGenerateDialog">批量生成</el-button>
            <el-button type="danger" :disabled="!selectedIds.length" @click="handleBatchDelete">批量删除</el-button>
          </div>
        </div>
      </template>

      <!-- Filters -->
      <div style="margin-bottom: 16px; display: flex; gap: 12px">
        <el-input v-model="filters.search" placeholder="输入卡密前缀搜索" clearable style="width: 240px" @clear="fetchData"
          @keyup.enter="fetchData" />
        <el-select v-model="filters.status" placeholder="状态" clearable style="width: 120px" @change="fetchData">
          <el-option label="激活" value="active" />
          <el-option label="禁用" value="disabled" />
        </el-select>
        <el-select v-model="filters.card_type_id" placeholder="类型" clearable style="width: 150px" @change="fetchData">
          <el-option v-for="t in cardTypes" :key="t.id" :label="t.name" :value="t.id" />
        </el-select>
        <el-button @click="fetchData">搜索</el-button>
      </div>

      <el-table :data="cards" stripe v-loading="loading" style="flex: 1" height="100%" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="50" />
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="code" label="卡密" min-width="240">
          <template #default="{ row }">
            <el-text class="code-text" truncated>{{ row.code }}</el-text>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="120">
          <template #default="{ row }">{{ row.card_type?.name || '-' }}</template>
        </el-table-column>
        <el-table-column label="使用次数" width="110">
          <template #default="{ row }">{{ row.used_count }} / {{ row.max_uses }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'danger'">
              {{ row.status === 'active' ? '激活' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="有效期" width="170">
          <template #default="{ row }">
            {{ row.expires_at ? formatTime(row.expires_at) : '永久' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" @click="handleToggle(row)">
              {{ row.status === 'active' ? '禁用' : '激活' }}
            </el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 16px; display: flex; justify-content: flex-end">
        <el-pagination v-model:current-page="filters.page" :page-size="filters.page_size" :total="total"
          layout="total, prev, pager, next" @current-change="fetchData" />
      </div>
    </el-card>

    <!-- Batch Generate Dialog -->
    <el-dialog v-model="genDialogVisible" title="批量生成卡密" width="500px" align-center>
      <el-form :model="genForm" label-width="100px">
        <el-form-item label="卡密类型">
          <el-select v-model="genForm.card_type_id" placeholder="选择类型" style="width: 100%">
            <el-option v-for="t in cardTypes" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="生成数量">
          <el-input-number v-model="genForm.count" :min="1" :max="1000" />
        </el-form-item>
        <el-form-item label="有效期">
          <el-date-picker v-model="genForm.expires_at" type="datetimerange" range-separator="至"
            start-placeholder="开始时间" end-placeholder="结束时间" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="genDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="generating" @click="handleGenerate">生成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listCards, batchGenerateCards, toggleCardStatus, deleteCard, listCardTypes, batchDeleteCards } from '../../api/card'

const cards = ref<any[]>([])
const cardTypes = ref<any[]>([])
const loading = ref(false)
const total = ref(0)
const filters = reactive({ page: 1, page_size: 20, search: '', status: '', card_type_id: '' })
const selectedIds = ref<number[]>([])

function handleSelectionChange(rows: any[]) {
  selectedIds.value = rows.map((r: any) => r.id)
}

async function handleBatchDelete() {
  await ElMessageBox.confirm(`确定删除选中的 ${selectedIds.value.length} 张卡密？`, '提示', { type: 'warning' })
  try {
    const { data } = await batchDeleteCards(selectedIds.value)
    ElMessage.success(data.message)
    selectedIds.value = []
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '删除失败')
  }
}

const genDialogVisible = ref(false)
const generating = ref(false)
const defaultGenForm = () => ({
  card_type_id: null as number | null,
  count: 10,
  expires_at: null as [Date, Date] | null,
})
const genForm = reactive(defaultGenForm())

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

async function fetchData() {
  loading.value = true
  try {
    const { data } = await listCards(filters)
    cards.value = data.data || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

async function fetchCardTypes() {
  const { data } = await listCardTypes()
  cardTypes.value = data.data || []
}

function showGenerateDialog() {
  genDialogVisible.value = true
}

async function handleGenerate() {
  if (!genForm.card_type_id) {
    ElMessage.warning('请选择卡密类型')
    return
  }
  generating.value = true
  try {
    const payload: any = {
      card_type_id: genForm.card_type_id!,
      count: genForm.count,
    }
    if (genForm.expires_at) {
      payload.expires_at = genForm.expires_at[1].toISOString()
    }
    const { data } = await batchGenerateCards(payload)
    ElMessage.success(data.message)
    genDialogVisible.value = false
    Object.assign(genForm, defaultGenForm())
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '生成失败')
  } finally {
    generating.value = false
  }
}

async function handleToggle(row: any) {
  try {
    await toggleCardStatus(row.id)
    ElMessage.success('操作成功')
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '操作失败')
  }
}

async function handleDelete(row: any) {
  await ElMessageBox.confirm('确定删除该卡密？', '提示', { type: 'warning' })
  try {
    await deleteCard(row.id)
    ElMessage.success('删除成功')
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '删除失败')
  }
}

onMounted(() => {
  fetchCardTypes()
  fetchData()
})
</script>

<style scoped>
.code-text {
  font-family: monospace;
  font-size: 13px;
}
:deep(.el-overlay) {
  background-color: rgba(255, 255, 255, 0.3);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
}
</style>
