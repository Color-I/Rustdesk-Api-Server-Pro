<template>
  <div class="page">
    <div class="dash-row">
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('audit.successRate') }}</div>
        <EChart :option="pieOption" height="240px" />
      </div>
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('audit.durationDist') }}</div>
        <div class="stat-list">
          <div><span>{{ t('audit.attempted') }}</span><b>{{ summary.attempted || 0 }}</b></div>
          <div><span>{{ t('audit.established') }}</span><b style="color:#16a34a">{{ summary.established || 0 }}</b></div>
          <div><span>{{ t('audit.closed') }}</span><b>{{ summary.closed || 0 }}</b></div>
          <div><span>{{ t('audit.successRate') }}</span><b>{{ successRate }}%</b></div>
        </div>
      </div>
    </div>
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:200px" @keyup.enter="load" />
        <el-date-picker v-model="dateRange" type="daterange" :range-separator="t('audit.to')" :start-placeholder="t('audit.startDate')" :end-placeholder="t('audit.endDate')" style="width:260px" @change="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <el-button @click="doExport">{{ t('common.export') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="rows" v-loading="loading" stripe @header-dragend="onHeaderDragend">
        <el-table-column prop="peer_id" :label="t('audit.peerId')" min-width="110" show-overflow-tooltip />
        <el-table-column :label="t('audit.fromPeer')" min-width="110" show-overflow-tooltip>
          <template #default="{ row }">{{ row.from_peer || t('audit.notLogged') }}</template>
        </el-table-column>
        <el-table-column :label="t('audit.fromName')" min-width="110" show-overflow-tooltip>
          <template #default="{ row }">{{ row.from_name || t('audit.notLogged') }}</template>
        </el-table-column>
        <el-table-column prop="ip" :label="t('audit.ip')" width="130" />
        <el-table-column prop="conn_id" :label="t('audit.connId')" width="100" />
        <el-table-column :label="t('audit.duration')" width="110">
          <template #default="{ row }">{{ duration(row) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="160">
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
const { onHeaderDragend } = useColumnWidth(tableRef, 'auditconn')

const { t } = useI18n()
const rows = ref([]); const total = ref(0); const page = ref(1); const pageSize = 20
const keyword = ref(''); const loading = ref(false); const dateRange = ref(null)
const summary = ref({})
const successRate = computed(() => {
  const a = summary.value.attempted || 0
  return a ? Math.round((summary.value.established || 0) / a * 100) : 0
})
const palette = ['#10b981', '#ef4444', '#8b5cf6']
const pieOption = computed(() => ({
  tooltip: { trigger: 'item' }, legend: { bottom: 0 },
  series: [{ type: 'pie', radius: ['40%', '68%'], center: ['50%', '45%'],
    data: [
      { value: summary.value.established || 0, name: t('audit.established'), itemStyle: { color: palette[0] } },
      { value: Math.max(0, (summary.value.attempted || 0) - (summary.value.established || 0)), name: t('audit.failed'), itemStyle: { color: palette[1] } },
      { value: summary.value.closed || 0, name: t('audit.closed'), itemStyle: { color: palette[2] } }
    ], label: { formatter: '{b}: {c}' } }]
}))

function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }
function duration(row) {
  if (!row.close_time || !row.created_at) return '-'
  const s = row.close_time - row.created_at
  return s > 0 ? (s > 60 ? Math.floor(s / 60) + 'm ' + (s % 60) + 's' : s + 's') : '-'
}
async function load() {
  loading.value = true
  try {
    const p = new URLSearchParams({ page: page.value, page_size: pageSize, keyword: keyword.value })
    if (dateRange.value?.length === 2) {
      p.set('date_from', String(Math.floor(dateRange.value[0].getTime() / 1000)))
      p.set('date_to', String(Math.floor(dateRange.value[1].getTime() / 1000) + 86399))
    }
    const data = await api.get(`/admin/api/audit/conn?${p}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
async function doExport() {
  const data = await api.get('/admin/api/audit/conn?page=1&page_size=100000&keyword=' + encodeURIComponent(keyword.value))
  exportCSV('audit-conn.csv', [
    { label: t('audit.peerId'), key: 'peer_id' },
    { label: t('audit.fromPeer'), value: r => r.from_peer || t('audit.notLogged') },
    { label: t('audit.fromName'), value: r => r.from_name || t('audit.notLogged') },
    { label: t('audit.ip'), key: 'ip' }, { label: t('audit.connId'), key: 'conn_id' },
    { label: t('audit.duration'), value: duration },
    { label: t('common.createdAt'), value: r => fmt(r.created_at) }
  ], data.list || [])
}
onMounted(() => {
  load()
  api.get('/admin/api/stats/conn-summary').then(d => { summary.value = d }).catch(() => {})
})
</script>

<style scoped>
.dash-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 16px; margin-bottom: 20px; }
.chart-card { min-height: 290px; }
.chart-title { font-weight: 600; margin-bottom: 14px; }
.stat-list div { display: flex; justify-content: space-between; padding: 10px 0; border-bottom: 1px solid var(--glass-border); font-size: 14px; }
.stat-list b { font-size: 18px; }
</style>
