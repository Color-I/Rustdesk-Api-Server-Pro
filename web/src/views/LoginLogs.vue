<template>
  <div class="page">
    <div class="card-box">
      <el-table :data="rows" v-loading="loading" stripe>
        <el-table-column prop="username" :label="t('logs.user')" width="140" />
        <el-table-column prop="ip" :label="t('logs.ip')" width="140" />
        <el-table-column prop="platform" :label="t('logs.platform')" width="120" />
        <el-table-column prop="device_id" :label="t('logs.deviceId')" min-width="120" />
        <el-table-column prop="uuid" label="UUID" min-width="220" show-overflow-tooltip />
        <el-table-column :label="t('logs.time')" width="170">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page"
          :page-size="pageSize" @current-change="load" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const rows = ref([]); const total = ref(0); const page = ref(1)
const pageSize = 20; const loading = ref(false)

function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }

async function load() {
  loading.value = true
  try {
    const data = await api.get(`/admin/api/login-logs?page=${page.value}&page_size=${pageSize}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
onMounted(load)
</script>
