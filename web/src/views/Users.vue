<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:220px" @keyup.enter="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <template v-if="selected.length">
          <el-button size="small" @click="batch('enable')">{{ t('users.batchEnable') }}</el-button>
          <el-button size="small" @click="batch('disable')">{{ t('users.batchDisable') }}</el-button>
          <el-button size="small" type="danger" @click="batch('delete')">{{ t('users.batchDelete') }}</el-button>
        </template>
        <el-button @click="doExport">{{ t('common.export') }}</el-button>
        <el-button type="primary" @click="openNew">{{ t('common.create') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="rows" v-loading="loading" stripe @header-dragend="onHeaderDragend" @selection-change="v => selected = v">
        <el-table-column type="selection" width="44" />
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="username" :label="t('users.username')" min-width="110" show-overflow-tooltip />
        <el-table-column prop="email" :label="t('users.email')" min-width="130" show-overflow-tooltip />
        <el-table-column prop="note" :label="t('common.note')" min-width="90" show-overflow-tooltip />
        <el-table-column :label="t('users.isAdmin')" width="90">
          <template #default="{ row }">
            <el-tag v-if="row.is_admin" type="danger" size="small">{{ t('users.isAdmin') }}</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('users.devices')" width="100">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="showDevices(row)">{{ row.peer_count || 0 }} {{ t('users.devices') }}</el-button>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? t('status.enabled') : t('status.disabled') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="160">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="200" fixed="right">
          <template #default="{ row }">
            <div class="fixed-right-cell">
              <el-button link type="primary" size="small" @click="openEdit(row)">{{ t('common.edit') }}</el-button>
              <el-button link type="warning" size="small" @click="resetPwd(row)">{{ t('common.resetPwd') }}</el-button>
              <el-button link type="danger" size="small" @click="del(row)">{{ t('common.delete') }}</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page" :page-size="pageSize" @current-change="load" />
      </div>
    </div>

    <el-dialog v-model="dialog" :title="editId ? t('common.edit') : t('users.newTitle')" width="460px">
      <el-form label-position="top">
        <el-form-item :label="t('users.username')">
          <el-input v-model="form.username" :disabled="!!editId" />
        </el-form-item>
        <el-form-item :label="t('users.email')"><el-input v-model="form.email" /></el-form-item>
        <el-form-item :label="t('common.note')"><el-input v-model="form.note" /></el-form-item>
        <el-form-item :label="t('login.password')">
          <el-input v-model="form.password" type="password" show-password :placeholder="t('users.pwdTip')" />
        </el-form-item>
        <el-form-item v-if="!editId" :label="t('users.bindDevices')">
          <el-select v-model="form.devices" multiple filterable style="width:100%" :placeholder="t('users.bindDevicesTip')">
            <el-option v-for="p in availDevices" :key="p.id" :label="(p.hostname || p.id) + ' · ' + p.id" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('common.status')">
          <el-switch v-model="form.statusBool" :active-text="t('status.enabled')" :inactive-text="t('status.disabled')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="save">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="deviceDialog" :title="deviceOwner + ' · ' + t('users.devices')" width="640px">
      <el-table :data="deviceRows" v-loading="deviceLoading" stripe size="small" max-height="420">
        <el-table-column prop="id" :label="t('peers.peerId')" min-width="130" />
        <el-table-column prop="hostname" :label="t('peers.hostname')" min-width="140" />
        <el-table-column prop="os" :label="t('peers.os')" width="110" />
        <el-table-column :label="t('common.status')" width="90">
          <template #default="{ row }">
            <el-tag :type="row.last_online_time && Date.now()/1000 - row.last_online_time < 180 ? 'success' : 'info'" size="small">
              {{ row.last_online_time && Date.now()/1000 - row.last_online_time < 180 ? t('status.online') : t('status.offline') }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
      <template #footer><el-button @click="deviceDialog = false">{{ t('common.close') }}</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { exportCSV } from '../export'
import { useColumnWidth } from '../composables/useColumnWidth'

const tableRef = ref()
const { onHeaderDragend } = useColumnWidth(tableRef, 'users')

const { t } = useI18n()
const rows = ref([]); const total = ref(0); const page = ref(1); const pageSize = 20
const keyword = ref(''); const loading = ref(false); const selected = ref([])
const dialog = ref(false); const editId = ref(0)
const form = reactive({ username: '', email: '', note: '', password: '', statusBool: true, devices: [] })
const availDevices = ref([])

const deviceDialog = ref(false); const deviceRows = ref([]); const deviceLoading = ref(false); const deviceOwner = ref('')
async function showDevices(row) {
  deviceOwner.value = row.username; deviceDialog.value = true; deviceLoading.value = true
  try { deviceRows.value = (await api.get(`/admin/api/users/${row.id}/peers`)).list || [] }
  finally { deviceLoading.value = false }
}
function fmt(ts) { return ts ? new Date(ts * 1000).toLocaleString() : '-' }

async function load() {
  loading.value = true
  try {
    const data = await api.get(`/admin/api/users?page=${page.value}&page_size=${pageSize}&keyword=${encodeURIComponent(keyword.value)}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
function openNew() {
  editId.value = 0
  Object.assign(form, { username: '', email: '', note: '', password: '', statusBool: true, devices: [] })
  dialog.value = true
}
function openEdit(row) {
  editId.value = row.id
  Object.assign(form, { username: row.username, email: row.email, note: row.note || '', password: '', statusBool: row.status === 1 })
  dialog.value = true
}
async function save() {
  try {
    let uid = editId.value
    if (editId.value) {
      await api.put(`/admin/api/users/${editId.value}`, {
        email: form.email, note: form.note, status: form.statusBool ? 1 : 0,
        ...(form.password ? { password: form.password } : {})
      })
    } else {
      const r = await api.post('/admin/api/users', {
        username: form.username, email: form.email, note: form.note,
        password: form.password, is_admin: false
      })
      uid = r.id
      if (form.devices.length) {
        await api.post('/admin/api/peers/batch', { ids: form.devices, action: 'owner', user_id: uid })
      }
    }
    dialog.value = false
    ElMessage.success(t('common.success'))
    load()
  } catch (e) { ElMessage.error(e.message) }
}
async function resetPwd(row) {
  const { value } = await ElMessageBox.prompt(t('common.resetPwd') + ' · ' + row.username, '', {
    inputType: 'password', inputPattern: /.{6,}/, inputErrorMessage: t('users.pwdTip')
  })
  await api.put(`/admin/api/users/${row.id}`, { password: value })
  ElMessage.success(t('common.success'))
}
async function del(row) {
  try { await ElMessageBox.confirm(t('users.delConfirm', { name: row.username }), { type: 'warning' }) } catch { return }
  try { await api.del(`/admin/api/users/${row.id}`); ElMessage.success(t('common.success')); load() } catch (e) { ElMessage.error(e.message) }
}
async function batch(action) {
  const ids = selected.value.map(x => x.id)
  if (!ids.length) return
  const labels = { enable: t('users.batchEnable'), disable: t('users.batchDisable'), delete: t('users.batchDelete') }
  try { await ElMessageBox.confirm(`${labels[action]} · ${ids.length} ${t('users.title')}`, { type: 'warning' }) } catch { return }
  await api.post('/admin/api/users/batch', { ids, action })
  ElMessage.success(t('common.success')); selected.value = []; load()
}
async function doExport() {
  const data = await api.get('/admin/api/users?page=1&page_size=100000&keyword=' + encodeURIComponent(keyword.value))
  exportCSV('users.csv', [
    { label: 'ID', key: 'id' }, { label: t('users.username'), key: 'username' },
    { label: t('users.email'), key: 'email' }, { label: t('common.note'), key: 'note' },
    { label: t('users.devices'), key: 'peer_count' },
    { label: t('common.status'), value: r => r.status === 1 ? t('status.enabled') : t('status.disabled') },
    { label: t('common.createdAt'), value: r => fmt(r.created_at) }
  ], data.list || [])
}
onMounted(() => {
  load()
  api.get('/admin/api/peers?page=1&page_size=100000').then(d => {
    availDevices.value = (d.list || []).filter(p => !p.user_id)
  }).catch(() => {})
})
</script>
