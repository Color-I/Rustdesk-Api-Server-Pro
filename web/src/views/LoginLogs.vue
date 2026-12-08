<template>
  <div class="page">
    <div class="dash-row">
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('logs.dist') }}</div>
        <EChart :option="distOption" height="240px" />
      </div>
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('logs.suspicious') }}</div>
        <el-table :data="suspicious" size="small" stripe v-if="suspicious.length">
          <el-table-column prop="name" :label="t('logs.ip')" min-width="150" />
          <el-table-column prop="value" :label="t('logs.count')" width="90" />
        </el-table>
        <el-empty v-else :description="t('logs.noSuspicious')" :image-size="50" />
      </div>
    </div>
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:200px" @keyup.enter="load" />
        <el-select v-model="filterUser" clearable filterable :placeholder="t('logs.user')" style="width:160px" @change="load">
          <el-option v-for="u in users" :key="u.id" :label="u.username" :value="u.id" />
        </el-select>
        <el-date-picker v-model="dateRange" type="daterange" style="width:260px" @change="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <el-button @click="doExport">{{ t('common.export') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="rows" v-loading="loading" stripe @header-dragend="onHeaderDragend">
        <el-table-column prop="username" :label="t('logs.user')" width="140" show-overflow-tooltip />
        <el-table-column :label="t('logs.ip')" width="140">
          <template #default="{ row }">
            <span>{{ row.ip }}</span>
            <el-tag v-if="isSuspicious(row.ip)" type="danger" size="small" style="margin-left:6px">{{ t('logs.abnormal') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="platform" :label="t('logs.platform')" width="120" show-overflow-tooltip />
        <el-table-column prop="device_id" :label="t('logs.deviceId')" min-width="120" show-overflow-tooltip />
        <el-table-column :label="t('logs.time')" width="160">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination layout="prev, pager, next, total" :total="total" v-model:current-page="page" :page-size="pageSize" @current-change="load" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import EChart from '../components/EChart.vue'
import { api } from '../api'
import { exportCSV } from '../export'
import { useColumnWidth } from '../composables/useColumnWidth'

const tableRef = ref()
const { onHeaderDragend } = useColumnWidth(tableRef, 'loginlogs')

const { t } = useI18n()
const rows = ref([]); const total = ref(0); const page = ref(1); const pageSize = 20
const keyword = ref(''); const loading = ref(false); const dateRange = ref(null); const filterUser = ref(null)
const users = ref([]); const dist = ref([]); const suspicious = ref([])
const palette = ['#8b5cf6', '#ec4899', '#06b6d4', '#10b981']

const distOption = computed(() => ({
  tooltip: { trigger: 'item' }, legend: { bottom: 0 },
  series: [{ type: 'pie', radius: ['40%', '68%'], center: ['50%', '45%'],
    data: (dist.value || []).map((x, i) => ({ value: x.value, name: x.name, itemStyle: { color: palette[i % palette.length] } })),
    label: { formatter: '{b}: {c}' } }]
}))
function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }
function isSuspicious(ip) { return suspicious.value.some(x => x.name === ip) }

async function load() {
  loading.value = true
  try {
    const p = new URLSearchParams({ page: page.value, page_size: pageSize, keyword: keyword.value })
    if (filterUser.value) p.set('user_id', filterUser.value)
    if (dateRange.value?.length === 2) {
      p.set('date_from', String(Math.floor(dateRange.value[0].getTime() / 1000)))
      p.set('date_to', String(Math.floor(dateRange.value[1].getTime() / 1000) + 86399))
    }
    const data = await api.get(`/admin/api/login-logs?${p}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
async function doExport() {
  const data = await api.get('/admin/api/login-logs?page=1&page_size=100000&keyword=' + encodeURIComponent(keyword.value))
  exportCSV('login-logs.csv', [
    { label: t('logs.user'), key: 'username' }, { label: t('logs.ip'), key: 'ip' },
    { label: t('logs.platform'), key: 'platform' }, { label: t('logs.deviceId'), key: 'device_id' },
    { label: t('logs.time'), value: r => fmt(r.created_at) }
  ], data.list || [])
}
onMounted(() => {
  load()
  api.get('/admin/api/stats/login-dist').then(d => { dist.value = d || [] }).catch(() => {})
  api.get('/admin/api/stats/suspicious').then(d => { suspicious.value = d || [] }).catch(() => {})
  api.get('/admin/api/users?page=1&page_size=100000').then(d => { users.value = d.list || [] }).catch(() => {})
})
</script>

<style scoped>
.dash-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 16px; margin-bottom: 20px; }
.chart-card { min-height: 290px; }
.chart-title { font-weight: 600; margin-bottom: 14px; }
</style>
