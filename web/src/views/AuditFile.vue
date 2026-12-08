<template>
  <div class="page">
    <div class="dash-row">
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('audit.fileTrend') }}
          <el-radio-group v-model="days" size="small" @change="loadChart">
            <el-radio-button :value="7">7</el-radio-button><el-radio-button :value="30">30</el-radio-button>
          </el-radio-group>
        </div>
        <EChart :option="trendOption" height="240px" />
      </div>
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('audit.fileTop') }}</div>
        <EChart :option="topOption" height="240px" />
      </div>
    </div>
    <div class="card-box">
      <div class="toolbar">
        <el-input v-model="keyword" :placeholder="t('common.keyword')" clearable style="width:200px" @keyup.enter="load" />
        <el-date-picker v-model="dateRange" type="daterange" style="width:260px" @change="load" />
        <el-button type="primary" @click="load">{{ t('common.search') }}</el-button>
        <div class="spacer"></div>
        <el-button @click="doExport">{{ t('common.export') }}</el-button>
      </div>
      <el-table ref="tableRef" border :tooltip-options="{ appendTo: 'body' }" :data="rows" v-loading="loading" stripe @header-dragend="onHeaderDragend">
        <el-table-column prop="peer_id" :label="t('audit.peerId')" min-width="110" show-overflow-tooltip />
        <el-table-column prop="from_peer" :label="t('audit.fromPeer')" min-width="110" show-overflow-tooltip />
        <el-table-column prop="ip" :label="t('audit.ip')" width="130" show-overflow-tooltip />
        <el-table-column prop="path" :label="t('audit.path')" min-width="240" show-overflow-tooltip />
        <el-table-column prop="num" :label="t('audit.num')" width="90" />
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
const { onHeaderDragend } = useColumnWidth(tableRef, 'auditfile')

const { t } = useI18n()
const rows = ref([]); const total = ref(0); const page = ref(1); const pageSize = 20
const keyword = ref(''); const loading = ref(false); const dateRange = ref(null)
const days = ref(7); const trend = ref({ dates: [], files: [] }); const top = ref([])
const palette = ['#ec4899', '#8b5cf6', '#06b6d4', '#10b981', '#f59e0b', '#ef4444']

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' }, grid: { left: 40, right: 20, top: 30, bottom: 30 },
  xAxis: { type: 'category', data: trend.value.dates || [] }, yAxis: { type: 'value', minInterval: 1 },
  series: [{ type: 'bar', data: trend.value.files || [], itemStyle: { color: palette[0], borderRadius: [4,4,0,0] } }]
}))
const topOption = computed(() => ({
  tooltip: { trigger: 'axis' }, grid: { left: 90, right: 20, top: 20, bottom: 30 },
  xAxis: { type: 'value', minInterval: 1 },
  yAxis: { type: 'category', data: (top.value || []).map(x => x.peer_id).reverse() },
  series: [{ type: 'bar', data: (top.value || []).map(x => x.files).reverse(), itemStyle: { color: palette[1], borderRadius: [0,4,4,0] } }]
}))
function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }

async function loadChart() {
  const tr = await api.get(`/admin/api/stats/trend?days=${days.value}`)
  trend.value = tr
  top.value = await api.get('/admin/api/stats/file-top')
}
async function load() {
  loading.value = true
  try {
    const p = new URLSearchParams({ page: page.value, page_size: pageSize, keyword: keyword.value })
    if (dateRange.value?.length === 2) {
      p.set('date_from', String(Math.floor(dateRange.value[0].getTime() / 1000)))
      p.set('date_to', String(Math.floor(dateRange.value[1].getTime() / 1000) + 86399))
    }
    const data = await api.get(`/admin/api/audit/file?${p}`)
    rows.value = data.list || []; total.value = data.total || 0
  } finally { loading.value = false }
}
async function doExport() {
  const data = await api.get('/admin/api/audit/file?page=1&page_size=100000&keyword=' + encodeURIComponent(keyword.value))
  exportCSV('audit-file.csv', [
    { label: t('audit.peerId'), key: 'peer_id' }, { label: t('audit.fromPeer'), key: 'from_peer' },
    { label: t('audit.ip'), key: 'ip' }, { label: t('audit.path'), key: 'path' },
    { label: t('audit.num'), key: 'num' }, { label: t('common.createdAt'), value: r => fmt(r.created_at) }
  ], data.list || [])
}
onMounted(() => { load(); loadChart() })
</script>

<style scoped>
.dash-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 16px; margin-bottom: 20px; }
.chart-card { min-height: 290px; }
.chart-title { font-weight: 600; margin-bottom: 14px; display: flex; align-items: center; justify-content: space-between; }
</style>
