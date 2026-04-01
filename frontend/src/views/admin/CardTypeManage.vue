<template>
  <div style="flex: 1; overflow: hidden; display: flex; flex-direction: column">
    <el-card style="flex: 1; overflow: hidden; display: flex; flex-direction: column" :body-style="{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column' }">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>卡密类型管理</span>
          <el-button type="primary" @click="showDialog()">新增类型</el-button>
        </div>
      </template>
      <el-table :data="types" stripe v-loading="loading" style="flex: 1" height="100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="card_count" label="卡密数量" width="100" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button size="small" @click="showDialog(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editItem ? '编辑类型' : '新增类型'" width="450px">
      <el-form :model="form" label-width="60px">
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="请输入类型名称" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" placeholder="可选描述" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listCardTypes, createCardType, updateCardType, deleteCardType } from '../../api/card'

const types = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const saving = ref(false)
const editItem = ref<any>(null)
const form = reactive({ name: '', description: '' })

function formatTime(t: string) {
  return t ? new Date(t).toLocaleString('zh-CN') : ''
}

async function fetchData() {
  loading.value = true
  try {
    const { data } = await listCardTypes()
    types.value = data.data || []
  } finally {
    loading.value = false
  }
}

function showDialog(item?: any) {
  editItem.value = item || null
  form.name = item?.name || ''
  form.description = item?.description || ''
  dialogVisible.value = true
}

async function handleSave() {
  if (!form.name) {
    ElMessage.warning('请输入名称')
    return
  }
  saving.value = true
  try {
    if (editItem.value) {
      await updateCardType(editItem.value.id, { name: form.name, description: form.description })
    } else {
      await createCardType({ name: form.name, description: form.description })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

async function handleDelete(row: any) {
  await ElMessageBox.confirm('确定删除该类型？', '提示', { type: 'warning' })
  try {
    await deleteCardType(row.id)
    ElMessage.success('删除成功')
    fetchData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '删除失败')
  }
}

onMounted(fetchData)
</script>
