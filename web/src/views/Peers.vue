<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:220px"
          @keyup.enter="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <el-switch v-model="autoRefresh" :active-text="t('auto.refresh')" @change="toggleAuto" />
      </div>
      <el-table :data="rows" v-loading="loading" stripe>
        <el-table-column prop="id" :label="t('peers.peerId')" min-width="120" />
        <el-table-column prop="hostname" :label="t('peers.hostname')" min-width="140" />
        <el-table-column prop="os" :label="t('peers.os')" width="110" />
        <el-table-column prop="username" :label="t('peers.username')" min-width="110" />
        <el-table-column prop="version" :label="t('peers.version')" width="100" />
        <el-table-column :label="t('peers.owner')" width="130">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="openOwner(row)">
              {{ ownerName(row.user_id) }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="90">
          <template #default="{ row }">
            <el-tag :type="online(row) ? 'success' : 'info'" size="small">
              {{ online(row) ? t('status.online') : t('status.offline') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_online_ip" :label="t('peers.ip')" width="130" />
        <el-table-column :label="t('peers.lastOnline')" width="170">
          <template #default="{ row }">{{ fmt(row.last_online_time) }}</template>
        </el-table-column>
        <el-table-column prop="group_id" :label="t('groups.title')" width="120">
          <template #default="{ row }">{{ groupName(row.group_id) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="220" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="editNote(row)">{{ t('common.note') }}</el-button>
            <el-button size="small" @click="assign(row)">{{ t('groups.assign') }}</el-button>
            <el-button size="small" type="danger" @click="del(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page"
          :page-size="pageSize" @current-change="load" />
      </div>
    </div>

    <el-dialog v-model="assignVisible" :title="t('groups.assign') + ' · ' + assignPeerId" width="360px">
      <el-select v-model="assignGroup" style="width:100%" :placeholder="t('groups.noGroup')">
        <el-option :label="t('groups.noGroup')" :value="0" />
        <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.id" />
      </el-select>
      <template #footer>
        <el-button @click="assignVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="confirmAssign">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ownerVisible" :title="t('peers.owner') + ' · ' + ownerPeerId" width="400px">
      <el-select v-model="ownerUserID" style="width:100%" filterable :placeholder="t('peers.unassigned')">
        <el-option :label="t('peers.unassigned')" :value="0" />
        <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
      </el-select>
      <template #footer>
        <el-button @click="ownerVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="confirmOwner">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const rows = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const keyword = ref('')
const loading = ref(false)
const autoRefresh = ref(false)
let timer = null
const groups = ref([])
const users = ref([])
const ownerVisible = ref(false)
const ownerPeerId = ref('')
const ownerUserID = ref(0)

function ownerName(id) {
  if (!id) return t('peers.unassigned')
  const u = users.value.find(x => x.id === id)
  return u ? u.username : String(id)
}
function openOwner(row) {
  ownerPeerId.value = row.id
  ownerUserID.value = row.user_id || 0
  ownerVisible.value = true
}
async function confirmOwner() {
  await api.put(`/admin/api/peers/${ownerPeerId.value}/owner`, { user_id: ownerUserID.value })
  ownerVisible.value = false
  ElMessage.success(t('common.success'))
  load()
}

function groupName(id) {
  if (!id) return t('groups.noGroup')
  const g = groups.value.find(x => x.id === id)
  return g ? g.name : id
}

function toggleAuto(on) {
  if (timer) { clearInterval(timer); timer = null }
  if (on) timer = setInterval(load, 30000)
}

const assignVisible = ref(false)
const assignPeerId = ref('')
const assignGroup = ref(0)

function assign(row) {
  assignPeerId.value = row.id
  assignGroup.value = row.group_id || 0
  assignVisible.value = true
}

async function confirmAssign() {
  await api.put(`/admin/api/peers/${assignPeerId.value}/group`, { group_id: assignGroup.value })
  assignVisible.value = false
  ElMessage.success(t('common.success'))
  load()
}

function online(row) {
  return row.last_online_time > 0 && Date.now() / 1000 - row.last_online_time < 180
}

function fmt(ts) {
  return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-'
}

async function load() {
  loading.value = true
  try {
    const data = await api.get(`/admin/api/peers?page=${page.value}&page_size=${pageSize}&keyword=${encodeURIComponent(keyword.value)}`)
    rows.value = data.list || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

async function editNote(row) {
  const { value } = await ElMessageBox.prompt(t('common.note'), row.id, {
    inputValue: row.note || ''
  })
  await api.put(`/admin/api/peers/${row.id}/note`, { note: value })
  ElMessage.success(t('common.success'))
  load()
}

async function del(row) {
  try {
    await ElMessageBox.confirm(t('peers.delConfirm', { id: row.id }), {
      type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel')
    })
  } catch { return }
  await api.del(`/admin/api/peers/${row.id}`)
  ElMessage.success(t('common.success'))
  load()
}

api.get('/admin/api/device-groups').then(d => { groups.value = d.list || [] }).catch(() => {})
api.get('/admin/api/users?page=1&page_size=1000').then(d => { users.value = d.list || [] }).catch(() => {})
onMounted(load)
</script>
