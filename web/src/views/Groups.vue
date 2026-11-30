<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <div style="font-weight:600">{{ t('groups.title') }}</div>
        <div class="spacer"></div>
        <el-button type="primary" @click="newGroup">{{ t('groups.newName') }}</el-button>
      </div>
      <el-table :data="groups" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" :label="t('groups.name')" min-width="180" />
        <el-table-column prop="count" :label="t('groups.count')" width="110" />
        <el-table-column :label="t('common.actions')" width="180">
          <template #default="{ row }">
            <el-button size="small" @click="rename(row)">{{ t('common.edit') }}</el-button>
            <el-button size="small" type="danger" @click="del(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const groups = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const data = await api.get('/admin/api/device-groups')
    groups.value = data.list || []
  } finally { loading.value = false }
}

function newGroup() {
  ElMessageBox.prompt(t('groups.groupName'), t('groups.newName'), {})
    .then(async ({ value }) => {
      await api.post('/admin/api/device-groups', { name: value })
      ElMessage.success(t('common.success'))
      load()
    }).catch(() => {})
}

async function rename(row) {
  try {
    const { value } = await ElMessageBox.prompt(t('groups.groupName'), t('common.edit'), { inputValue: row.name })
    await api.put(`/admin/api/device-groups/${row.id}`, { name: value })
    ElMessage.success(t('common.success'))
    load()
  } catch { /* canceled */ }
}

async function del(row) {
  try {
    await ElMessageBox.confirm(t('groups.delGroup', { name: row.name }), {
      type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel')
    })
  } catch { return }
  await api.del(`/admin/api/device-groups/${row.id}`)
  ElMessage.success(t('common.success'))
  load()
}

onMounted(load)
</script>
