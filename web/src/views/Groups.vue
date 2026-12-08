<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <div style="font-weight:600">{{ t('groups.title') }}</div>
        <div class="spacer"></div>
        <el-select v-model="sortBy" size="small" style="width:150px" @change="sortGroups">
          <el-option :label="t('groups.sortCount')" value="count" />
          <el-option :label="t('groups.sortOnline')" value="online" />
          <el-option :label="t('groups.sortName')" value="name" />
        </el-select>
        <el-button type="primary" @click="newGroup">{{ t('groups.newName') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="sorted" v-loading="loading" stripe @header-dragend="onHeaderDragend">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="t('groups.name')" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="color-dot" :style="{ background: groupColor(row.id) }"></span>{{ row.name }}
          </template>
        </el-table-column>
        <el-table-column prop="count" :label="t('groups.count')" width="110" />
        <el-table-column :label="t('dash.online')" width="110">
          <template #default="{ row }"><span style="color:#16a34a">{{ row.online || 0 }}</span></template>
        </el-table-column>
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
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useColumnWidth } from '../composables/useColumnWidth'

const tableRef = ref()
const { onHeaderDragend } = useColumnWidth(tableRef, 'groups')

const { t } = useI18n()
const groups = ref([])
const loading = ref(false)
const sortBy = ref('name')

const palette = ['#ec4899', '#8b5cf6', '#06b6d4', '#10b981', '#f59e0b', '#ef4444', '#6366f1', '#84cc16']
function groupColor(id) { return palette[(Number(id) - 1) % palette.length] || palette[0] }
const sorted = computed(() => [...groups.value].sort((a, b) => {
  if (sortBy.value === 'count') return (b.count || 0) - (a.count || 0)
  if (sortBy.value === 'online') return (b.online || 0) - (a.online || 0)
  return String(a.name).localeCompare(String(b.name))
}))
function sortGroups() { /* computed 自动响应 */ }

async function load() {
  loading.value = true
  try { groups.value = (await api.get('/admin/api/device-groups')).list || [] }
  finally { loading.value = false }
}
function newGroup() {
  ElMessageBox.prompt(t('groups.groupName'), t('groups.newName'), {}).then(async ({ value }) => {
    await api.post('/admin/api/device-groups', { name: value })
    ElMessage.success(t('common.success')); load()
  }).catch(() => {})
}
async function rename(row) {
  try {
    const { value } = await ElMessageBox.prompt(t('groups.groupName'), t('common.edit'), { inputValue: row.name })
    await api.put(`/admin/api/device-groups/${row.id}`, { name: value })
    ElMessage.success(t('common.success')); load()
  } catch { /* canceled */ }
}
async function del(row) {
  try { await ElMessageBox.confirm(t('groups.delGroup', { name: row.name }), { type: 'warning' }) } catch { return }
  await api.del(`/admin/api/device-groups/${row.id}`)
  ElMessage.success(t('common.success')); load()
}
onMounted(load)
</script>

<style scoped>
.color-dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; margin-right: 8px; }
</style>
