<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:200px" @keyup.enter="load" />
        <el-select v-model="filterUser" clearable :placeholder="t('peers.owner')" style="width:150px" @change="load">
          <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
        </el-select>
        <el-select v-model="filterGroup" clearable :placeholder="t('groups.title')" style="width:150px" @change="load">
          <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.id" />
        </el-select>
        <el-select v-model="filterOnline" clearable :placeholder="t('common.status')" style="width:130px" @change="load">
          <el-option :label="t('status.online')" :value="1" />
          <el-option :label="t('status.offline')" :value="0" />
        </el-select>
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <template v-if="selected.length">
          <el-button size="small" @click="batchGroup">{{ t('groups.assign') }}</el-button>
          <el-button size="small" @click="batchOwner">{{ t('peers.owner') }}</el-button>
          <el-button size="small" type="danger" @click="batchDelete">{{ t('common.delete') }}</el-button>
        </template>
        <el-button @click="doExport">{{ t('common.export') }}</el-button>
        <el-switch v-model="autoRefresh" :active-text="t('auto.refresh')" @change="toggleAuto" />
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="rows" v-loading="loading" stripe @header-dragend="onHeaderDragend" @selection-change="v => selected = v" @row-dblclick="openDetail">
        <el-table-column type="selection" width="44" />
        <el-table-column prop="id" :label="t('peers.peerId')" min-width="120">
          <template #default="{ row }">
            <span v-if="row.color" class="color-dot" :style="{ background: colors[row.color - 1] }"></span>
            <el-button link type="primary" @click="openDetail(row)">{{ row.id }}</el-button>
          </template>
        </el-table-column>
        <el-table-column prop="hostname" :label="t('peers.hostname')" min-width="120" show-overflow-tooltip />
        <el-table-column prop="os" :label="t('peers.os')" width="110" show-overflow-tooltip />
        <el-table-column prop="username" :label="t('peers.username')" min-width="90" show-overflow-tooltip />
        <el-table-column prop="version" :label="t('peers.version')" width="80" />
        <el-table-column :label="t('peers.owner')" width="120">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="openOwner(row)">{{ ownerName(row.user_id) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="85">
          <template #default="{ row }">
            <el-tag :type="online(row) ? 'success' : 'info'" size="small">{{ online(row) ? t('status.online') : t('status.offline') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_online_ip" :label="t('peers.ip')" width="125" show-overflow-tooltip />
        <el-table-column :label="t('peers.lastOnline')" width="160">
          <template #default="{ row }">{{ fmt(row.last_online_time) }}</template>
        </el-table-column>
        <el-table-column :label="t('groups.title')" width="110">
          <template #default="{ row }">{{ groupName(row.group_id) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="200" fixed="right">
          <template #default="{ row }">
            <div class="fixed-right-cell">
              <el-button link type="primary" size="small" @click="editNote(row)">{{ t('common.note') }}</el-button>
              <el-dropdown trigger="click">
                <el-button link type="primary" size="small">{{ t('peers.tag') }}<el-icon style="margin-left:2px"><ArrowDown /></el-icon></el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-for="(c, i) in colors" :key="c" @click="setColor(row, i + 1)">
                      <span class="color-dot" :style="{ background: c }"></span>{{ t('peers.color') + ' ' + (i + 1) }}
                    </el-dropdown-item>
                    <el-dropdown-item divided @click="setColor(row, 0)">{{ t('peers.noColor') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <el-button link type="primary" size="small" @click="assign(row)">{{ t('groups.assign') }}</el-button>
              <el-button link type="danger" size="small" @click="del(row)">{{ t('common.delete') }}</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page" :page-size="pageSize" @current-change="load" />
      </div>
    </div>

    <el-dialog v-model="assignVisible" :title="t('groups.assign')" width="360px">
      <el-select v-model="assignGroup" style="width:100%">
        <el-option :label="t('groups.noGroup')" :value="0" />
        <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.id" />
      </el-select>
      <template #footer>
        <el-button @click="assignVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="confirmAssign">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ownerVisible" :title="t('peers.owner')" width="400px">
      <el-select v-model="ownerUserID" style="width:100%" filterable>
        <el-option :label="t('peers.unassigned')" :value="0" />
        <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
      </el-select>
      <template #footer>
        <el-button @click="ownerVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="confirmOwner">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="detailVisible" :title="detail.id" size="460px">
      <el-descriptions :column="1" border v-if="detail.id">
        <el-descriptions-item :label="t('peers.hostname')">{{ detail.hostname || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('peers.os')">{{ detail.os || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('peers.username')">{{ detail.username || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('peers.version')">{{ detail.version || '-' }}</el-descriptions-item>
        <el-descriptions-item label="CPU">{{ detail.cpu || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('peers.ip')">{{ detail.last_online_ip || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('peers.lastOnline')">{{ fmt(detail.last_online_time) }}</el-descriptions-item>
        <el-descriptions-item :label="t('common.note')">{{ detail.note || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-drawer>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowDown } from '@element-plus/icons-vue'
import { api } from '../api'
import { exportCSV } from '../export'
import { useColumnWidth } from '../composables/useColumnWidth'

const tableRef = ref()
const { onHeaderDragend } = useColumnWidth(tableRef, 'peers')

const { t } = useI18n()
const colors = ['#ef4444', '#f59e0b', '#10b981', '#06b6d4', '#8b5cf6', '#ec4899', '#64748b']
const rows = ref([]); const total = ref(0); const page = ref(1); const pageSize = 20
const keyword = ref(''); const loading = ref(false); const selected = ref([])
const groups = ref([]); const users = ref([])
const filterUser = ref(null); const filterGroup = ref(null); const filterOnline = ref(null)
const autoRefresh = ref(false); let timer = null

const assignVisible = ref(false); const assignGroup = ref(0); const assignPeerId = ref('')
const ownerVisible = ref(false); const ownerUserID = ref(0); const ownerPeerId = ref('')
const detailVisible = ref(false); const detail = ref({})

function groupName(id) { if (!id) return t('groups.noGroup'); const g = groups.value.find(x => x.id === id); return g ? g.name : id }
function ownerName(id) { if (!id) return t('peers.unassigned'); const u = users.value.find(x => x.id === id); return u ? u.username : id }
function online(row) { return row.last_online_time > 0 && Date.now() / 1000 - row.last_online_time < 180 }
function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }
// 自动刷新走静默模式：不显示 loading 遮罩，否则每 30 秒整张表会闪一下
function toggleAuto(on) { if (timer) clearInterval(timer); timer = on ? setInterval(loadSilent, 30000) : null }

async function loadData(silent) {
  if (!silent) loading.value = true
  try {
    const p = new URLSearchParams({ page: page.value, page_size: pageSize, keyword: keyword.value })
    if (filterUser.value) p.set('user_id', filterUser.value)
    if (filterGroup.value) p.set('group_id', filterGroup.value)
    if (filterOnline.value !== null && filterOnline.value !== '') p.set('online', filterOnline.value)
    const data = await api.get(`/admin/api/peers?${p}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { if (!silent) loading.value = false }
}
function load() { return loadData(false) }
function loadSilent() { return loadData(true) }
function openDetail(row) { detail.value = { ...row }; detailVisible.value = true }
function editNote(row) {
  ElMessageBox.prompt(t('common.note'), row.id, { inputValue: row.note || '' }).then(async ({ value }) => {
    await api.put(`/admin/api/peers/${row.id}/note`, { note: value }); ElMessage.success(t('common.success')); load()
  }).catch(() => {})
}
async function setColor(row, c) { await api.put(`/admin/api/peers/${row.id}/color`, { color: c }); ElMessage.success(t('common.success')); load() }
function assign(row) { assignPeerId.value = row.id; assignGroup.value = row.group_id || 0; assignVisible.value = true }
async function confirmAssign() {
  await api.put(`/admin/api/peers/${assignPeerId.value}/group`, { group_id: assignGroup.value })
  assignVisible.value = false; ElMessage.success(t('common.success')); load()
}
function openOwner(row) { ownerPeerId.value = row.id; ownerUserID.value = row.user_id || 0; ownerVisible.value = true }
async function confirmOwner() {
  await api.put(`/admin/api/peers/${ownerPeerId.value}/owner`, { user_id: ownerUserID.value })
  ownerVisible.value = false; ElMessage.success(t('common.success')); load()
}
async function del(row) {
  try { await ElMessageBox.confirm(t('peers.delConfirm', { id: row.id }), { type: 'warning' }) } catch { return }
  await api.del(`/admin/api/peers/${row.id}`); ElMessage.success(t('common.success')); load()
}
async function batchDelete() {
  try { await ElMessageBox.confirm(t('peers.batchDelete', { n: selected.value.length }), { type: 'warning' }) } catch { return }
  await api.post('/admin/api/peers/batch', { ids: selected.value.map(x => x.id), action: 'delete' })
  ElMessage.success(t('common.success')); selected.value = []; load()
}
async function batchGroup() {
  const { value } = await ElMessageBox.prompt(t('peers.batchGroupTip'), t('groups.assign'), { inputValue: '0' })
  await api.post('/admin/api/peers/batch', { ids: selected.value.map(x => x.id), action: 'group', group_id: Number(value) || 0 })
  ElMessage.success(t('common.success')); selected.value = []; load()
}
async function batchOwner() {
  const { value } = await ElMessageBox.prompt(t('peers.batchOwnerTip'), t('peers.owner'), { inputValue: '0' })
  await api.post('/admin/api/peers/batch', { ids: selected.value.map(x => x.id), action: 'owner', user_id: Number(value) || 0 })
  ElMessage.success(t('common.success')); selected.value = []; load()
}
async function doExport() {
  const data = await api.get('/admin/api/peers?page=1&page_size=100000&keyword=' + encodeURIComponent(keyword.value))
  exportCSV('peers.csv', [
    { label: t('peers.peerId'), key: 'id' }, { label: t('peers.hostname'), key: 'hostname' },
    { label: t('peers.os'), key: 'os' }, { label: t('peers.username'), key: 'username' },
    { label: t('peers.version'), key: 'version' }, { label: t('peers.owner'), value: r => ownerName(r.user_id) },
    { label: t('groups.title'), value: r => groupName(r.group_id) },
    { label: t('peers.ip'), key: 'last_online_ip' },
    { label: t('peers.lastOnline'), value: r => fmt(r.last_online_time) }, { label: t('common.note'), key: 'note' }
  ], data.list || [])
}
onMounted(() => {
  load()
  api.get('/admin/api/device-groups').then(d => { groups.value = d.list || [] }).catch(() => {})
  api.get('/admin/api/users?page=1&page_size=100000').then(d => { users.value = d.list || [] }).catch(() => {})
})
onBeforeUnmount(() => { if (timer) clearInterval(timer); timer = null })
</script>

<style scoped>
.color-dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; margin-right: 6px; }
</style>
