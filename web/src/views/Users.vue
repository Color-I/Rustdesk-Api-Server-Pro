<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:220px"
          @keyup.enter="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <el-button type="primary" @click="dialog = true">{{ t('common.create') }}</el-button>
      </div>
      <el-table :data="rows" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="username" :label="t('users.username')" min-width="140" />
        <el-table-column prop="email" :label="t('users.email')" min-width="160" />
        <el-table-column :label="t('users.isAdmin')" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.is_admin" type="danger" size="small">{{ t('users.isAdmin') }}</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('users.devices')" width="110">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="showDevices(row)">
              {{ row.peer_count || 0 }} {{ t('users.devices') }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? t('status.enabled') : t('status.disabled') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="170">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="230" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openEdit(row)">{{ t('common.edit') }}</el-button>
            <el-button size="small" type="warning" @click="resetPwd(row)">{{ t('common.resetPwd') }}</el-button>
            <el-button size="small" type="danger" @click="del(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page"
          :page-size="pageSize" @current-change="load" />
      </div>
    </div>

    <el-dialog v-model="dialog" :title="editId ? t('common.edit') : t('users.newTitle')" width="440px">
      <el-form label-position="top">
        <el-form-item :label="t('users.username')">
          <el-input v-model="form.username" :disabled="!!editId" />
        </el-form-item>
        <el-form-item :label="t('users.email')">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item v-if="!editId" :label="t('login.password')">
          <el-input v-model="form.password" type="password" show-password :placeholder="t('users.pwdTip')" />
        </el-form-item>
        <el-form-item v-else :label="t('common.resetPwd')">
          <el-input v-model="form.password" type="password" show-password :placeholder="t('users.pwdTip')" />
        </el-form-item>
        <el-form-item :label="t('common.status')">
          <el-switch v-model="form.statusBool" :active-text="t('status.enabled')"
            :inactive-text="t('status.disabled')" />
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
      <template #footer>
        <el-button @click="deviceDialog = false">{{ t('common.close') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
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
const dialog = ref(false)
const editId = ref(0)
const form = reactive({ username: '', email: '', password: '', statusBool: true })

const deviceDialog = ref(false)
const deviceRows = ref([])
const deviceLoading = ref(false)
const deviceOwner = ref('')
async function showDevices(row) {
  deviceOwner.value = row.username
  deviceDialog.value = true
  deviceLoading.value = true
  try {
    const data = await api.get(`/admin/api/users/${row.id}/peers`)
    deviceRows.value = data.list || []
  } finally {
    deviceLoading.value = false
  }
}

function fmt(ts) {
  return ts ? new Date(ts * 1000).toLocaleString() : '-'
}

async function load() {
  loading.value = true
  try {
    const data = await api.get(`/admin/api/users?page=${page.value}&page_size=${pageSize}&keyword=${encodeURIComponent(keyword.value)}`)
    rows.value = data.list || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

function openEdit(row) {
  editId.value = row.id
  form.username = row.username
  form.email = row.email
  form.password = ''
  form.statusBool = row.status === 1
  dialog.value = true
}

async function save() {
  try {
    if (editId.value) {
      const body = { email: form.email, status: form.statusBool ? 1 : 0 }
      if (form.password) body.password = form.password
      await api.put(`/admin/api/users/${editId.value}`, body)
    } else {
      await api.post('/admin/api/users', {
        username: form.username, email: form.email,
        password: form.password, is_admin: false
      })
    }
    dialog.value = false
    ElMessage.success(t('common.success'))
    load()
  } catch (e) {
    ElMessage.error(e.message)
  }
}

async function resetPwd(row) {
  const { value } = await ElMessageBox.prompt(t('common.resetPwd') + ' · ' + row.username, '', {
    inputType: 'password', inputPattern: /.{6,}/, inputErrorMessage: t('users.pwdTip')
  })
  await api.put(`/admin/api/users/${row.id}`, { password: value })
  ElMessage.success(t('common.success'))
}

async function del(row) {
  try {
    await ElMessageBox.confirm(t('users.delConfirm', { name: row.username }), {
      type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel')
    })
  } catch { return }
  try {
    await api.del(`/admin/api/users/${row.id}`)
    ElMessage.success(t('common.success'))
    load()
  } catch (e) {
    ElMessage.error(e.message)
  }
}

onMounted(load)
</script>
