<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <div style="font-weight:600">{{ t('ab.title') }}</div>
        <div class="spacer"></div>
        <el-button type="primary" @click="newCol">{{ t('ab.newCol') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="cols" v-loading="loading" stripe @header-dragend="onHeaderDragend" @row-dblclick="openRules">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" :label="t('ab.name')" min-width="160" show-overflow-tooltip />
        <el-table-column :label="t('ab.owner')" min-width="140">
          <template #default="{ row }">{{ userName(row.user_id) }}</template>
        </el-table-column>
        <el-table-column :label="t('ab.devices')" width="110">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="showDevices(row)">{{ row.device_count || 0 }} {{ t('ab.devices') }}</el-button>
          </template>
        </el-table-column>
        <el-table-column :label="t('ab.rules')" width="100">
          <template #default="{ row }">{{ row.rule_count || 0 }}</template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="160">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="230" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openRules(row)">{{ t('ab.rules') }}</el-button>
            <el-button size="small" @click="copyShare(row)">{{ t('ab.copyLink') }}</el-button>
            <el-button size="small" type="danger" @click="delCol(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="colDialog" :title="t('ab.newCol')" width="440px">
      <el-form label-position="top">
        <el-form-item :label="t('ab.colName')"><el-input v-model="colForm.name" /></el-form-item>
        <el-form-item :label="t('ab.user')">
          <el-select v-model="colForm.user_id" filterable style="width:100%">
            <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="colDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveCol">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ruleDialog" :title="t('ab.rules') + ' · ' + (curCol?.name || '')" width="600px">
      <el-table :data="rules" size="small" stripe>
        <el-table-column :label="t('ab.user')" min-width="140">
          <template #default="{ row }">{{ userName(row.to_id) }}</template>
        </el-table-column>
        <el-table-column prop="username" :label="t('logs.user')" min-width="120" />
        <el-table-column :label="t('ab.ruleLevel')" width="110">
          <template #default="{ row }">{{ ruleName(row.rule) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="90">
          <template #default="{ row }"><el-button size="small" type="danger" @click="delRule(row)">{{ t('common.delete') }}</el-button></template>
        </el-table-column>
      </el-table>
      <div class="toolbar" style="margin-top:14px">
        <el-select v-model="ruleForm.user_id" filterable :placeholder="t('ab.targetUser')" style="width:200px">
          <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
        </el-select>
        <el-select v-model="ruleForm.rule" style="width:140px">
          <el-option :label="t('ab.rule1')" :value="1" /><el-option :label="t('ab.rule2')" :value="2" /><el-option :label="t('ab.rule3')" :value="3" />
        </el-select>
        <el-button type="primary" @click="addRule">{{ t('ab.newRule') }}</el-button>
      </div>
    </el-dialog>

    <el-dialog v-model="deviceDialog" :title="(curCol?.name || '') + ' · ' + t('ab.devices')" width="700px">
      <div class="ab-cards">
        <div v-for="p in colDevices" :key="p.row_id" class="ab-card">
          <div class="ab-icon">{{ platformIcon(p.platform) }}</div>
          <div class="ab-info">
            <div class="ab-name">{{ p.alias || p.hostname || p.id }}</div>
            <div class="ab-meta">{{ p.id }} · {{ p.platform || '-' }}</div>
          </div>
        </div>
        <el-empty v-if="!colDevices.length" :description="t('common.noData')" :image-size="50" />
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useColumnWidth } from '../composables/useColumnWidth'

const tableRef = ref()
const { onHeaderDragend } = useColumnWidth(tableRef, 'addressbooks')

const { t } = useI18n()
const cols = ref([]); const rules = ref([]); const users = ref([]); const loading = ref(false)
const colDialog = ref(false); const ruleDialog = ref(false); const deviceDialog = ref(false)
const curCol = ref(null); const colDevices = ref([])
const colForm = reactive({ name: '', user_id: 1 }); const ruleForm = reactive({ user_id: null, rule: 1 })

function fmt(ts) { return ts ? new Date(ts * 1000).toLocaleString() : '-' }
function ruleName(r) { return t('ab.rule' + r) || r }
function userName(id) { const u = users.value.find(x => x.id === id); return u ? u.username : (id || '-') }
function platformIcon(p) {
  const s = (p || '').toLowerCase()
  if (s.includes('win')) return 'W'
  if (s.includes('mac')) return 'M'
  if (s.includes('linux')) return 'L'
  if (s.includes('android')) return 'A'
  if (s.includes('ios') || s.includes('iphone')) return 'i'
  return '?'
}

async function load() {
  loading.value = true
  try {
    const [c, u] = await Promise.all([
      api.get('/admin/api/ab/collections'),
      api.get('/admin/api/users?page=1&page_size=100000')
    ])
    cols.value = c.list || []; users.value = u.list || []
  } finally { loading.value = false }
}
function newCol() { colForm.name = ''; colDialog.value = true }
async function saveCol() {
  try {
    await api.post('/admin/api/ab/collections', { name: colForm.name, user_id: colForm.user_id })
    colDialog.value = false; ElMessage.success(t('common.success')); load()
  } catch (e) { ElMessage.error(e.message) }
}
async function delCol(row) {
  try { await ElMessageBox.confirm(t('ab.delCol', { name: row.name }), { type: 'warning' }) } catch { return }
  await api.del(`/admin/api/ab/collections/${row.id}`); ElMessage.success(t('common.success')); load()
}
async function openRules(row) {
  curCol.value = row; ruleForm.user_id = null; ruleForm.rule = 1
  rules.value = (await api.get(`/admin/api/ab/collections/${row.id}/rules`)).list || []
  ruleDialog.value = true
}
async function addRule() {
  if (!ruleForm.user_id) return
  await api.post(`/admin/api/ab/collections/${curCol.value.id}/rules`, { user_id: ruleForm.user_id, rule: ruleForm.rule })
  ElMessage.success(t('common.success')); openRules(curCol.value)
}
async function delRule(row) {
  try { await ElMessageBox.confirm(t('ab.delRule'), { type: 'warning' }) } catch { return }
  await api.del(`/admin/api/ab/share-rules/${row.id}`); openRules(curCol.value)
}
async function showDevices(row) {
  curCol.value = row
  colDevices.value = (await api.get(`/admin/api/collections/${row.id}/devices`)).list || []
  deviceDialog.value = true
}
async function copyShare(row) {
  const origin = location.origin
  const link = `${origin}/login?collection=${row.id}`
  try { await navigator.clipboard.writeText(link); ElMessage.success(t('settings.copied')) }
  catch { ElMessage.error(t('settings.copyFail')) }
}
onMounted(load)
</script>

<style scoped>
.ab-cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }
.ab-card { display: flex; align-items: center; gap: 12px; padding: 14px; border-radius: 14px; background: rgba(255,255,255,.45); border: 1px solid var(--glass-border); }
.ab-icon { width: 40px; height: 40px; border-radius: 10px; background: var(--brand-grad); color: #fff; display: flex; align-items: center; justify-content: center; font-weight: 700; font-size: 18px; flex-shrink: 0; }
.ab-name { font-weight: 600; font-size: 14px; }
.ab-meta { color: var(--text-sub); font-size: 12px; margin-top: 4px; }
</style>
