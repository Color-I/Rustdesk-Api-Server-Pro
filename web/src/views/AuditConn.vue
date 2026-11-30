<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:220px" @keyup.enter="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
      </div>
      <el-table :data="rows" v-loading="loading" stripe>
        <el-table-column prop="peer_id" :label="t('audit.peerId')" min-width="110" />
        <el-table-column prop="from_peer" :label="t('audit.fromPeer')" min-width="110" />
        <el-table-column prop="from_name" :label="t('audit.fromName')" min-width="110" />
        <el-table-column prop="ip" :label="t('audit.ip')" width="130" />
        <el-table-column prop="conn_id" :label="t('audit.connId')" width="110" />
        <el-table-column prop="session_id" :label="t('audit.sessionId')" width="160" />
        <el-table-column :label="t('common.createdAt')" width="170">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('audit.closeTime')" width="170">
          <template #default="{ row }">{{ fmt(row.close_time) }}</template>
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
const pageSize = 20; const keyword = ref(''); const loading = ref(false)

function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }

async function load() {
  loading.value = true
  try {
    const data = await api.get(`/admin/api/audit/conn?page=${page.value}&page_size=${pageSize}&keyword=${encodeURIComponent(keyword.value)}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
onMounted(load)
</script>
