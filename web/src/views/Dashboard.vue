<template>
  <div class="page">
    <div class="stat-grid">
      <div class="stat-card" v-for="c in statCards" :key="c.label">
        <div class="label">{{ c.label }}</div>
        <div class="value" :style="c.color ? `color:${c.color}` : ''">{{ c.value }}</div>
      </div>
    </div>

    <div class="dash-row">
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('dash.trend') }}
          <el-radio-group v-model="days" size="small" @change="loadAll">
            <el-radio-button :value="7">7</el-radio-button>
            <el-radio-button :value="30">30</el-radio-button>
          </el-radio-group>
        </div>
        <EChart :option="trendOption" height="300px" />
      </div>
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('dash.osDist') }}</div>
        <EChart :option="osOption" height="300px" />
      </div>
    </div>

    <div class="dash-row">
      <div class="card-box chart-card gauge-card">
        <div class="chart-title">{{ t('dash.onlineRate') }}</div>
        <EChart :option="gaugeOption" height="260px" />
      </div>
      <div class="card-box chart-card">
        <div class="chart-title">{{ t('dash.quick') }}</div>
        <div class="quick-grid">
          <div class="quick-item" @click="$router.push('/users')"><el-icon><User /></el-icon><span>{{ t('nav.users') }}</span></div>
          <div class="quick-item" @click="$router.push('/peers')"><el-icon><Monitor /></el-icon><span>{{ t('nav.peers') }}</span></div>
          <div class="quick-item" @click="$router.push('/device-groups')"><el-icon><Folder /></el-icon><span>{{ t('nav.deviceGroups') }}</span></div>
          <div class="quick-item" @click="$router.push('/audit-conn')"><el-icon><Connection /></el-icon><span>{{ t('nav.auditConn') }}</span></div>
        </div>
        <el-descriptions :column="1" size="small" style="margin-top:16px">
          <el-descriptions-item :label="t('dash.uptime')">{{ uptimeText }}</el-descriptions-item>
          <el-descriptions-item :label="t('dash.dbSize')">{{ dbSizeText }}</el-descriptions-item>
          <el-descriptions-item :label="t('dash.version')">{{ stat.version }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </div>

    <div class="card-box">
      <div class="chart-title">{{ t('dash.activity') }}</div>
      <el-tabs v-model="tab">
        <el-tab-pane :label="t('nav.auditConn')" name="conn">
          <el-timeline>
            <el-timeline-item v-for="(x, i) in activities.conns" :key="i" :timestamp="fmt(x.created_at)" placement="top">
              {{ x.from_name || x.peer_id }} → {{ x.peer_id }} <el-tag size="small">{{ x.action || 'ok' }}</el-tag>
            </el-timeline-item>
            <el-empty v-if="!activities.conns?.length" :description="t('common.noData')" :image-size="50" />
          </el-timeline>
        </el-tab-pane>
        <el-tab-pane :label="t('nav.loginLogs')" name="login">
          <el-timeline>
            <el-timeline-item v-for="(x, i) in activities.logins" :key="i" :timestamp="fmt(x.created_at)" placement="top">
              {{ x.username || '-' }} · {{ x.ip }} · {{ x.platform }}
            </el-timeline-item>
            <el-empty v-if="!activities.logins?.length" :description="t('common.noData')" :image-size="50" />
          </el-timeline>
        </el-tab-pane>
      </el-tabs>
    </div>

    <div class="card-box" style="margin-top:20px">
      <div class="chart-title">{{ t('dash.serverInfo') }}
        <el-tag size="small" style="margin-left:8px">{{ t('dash.version') }} {{ stat.version }}</el-tag>
      </div>
      <el-descriptions :column="2" border>
        <el-descriptions-item :label="t('dash.idServer')">{{ stat.server?.id_server || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('dash.relayServer')">{{ stat.server?.relay_server || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('dash.apiServer')">{{ stat.server?.api_server || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('dash.key')">{{ stat.server?.key || '-' }}</el-descriptions-item>
      </el-descriptions>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { User, Monitor, Folder, Connection } from '@element-plus/icons-vue'
import EChart from '../components/EChart.vue'
import { api } from '../api'

const { t } = useI18n()
const stat = ref({})
const days = ref(7)
const trend = ref({ dates: [], conns: [], logins: [], files: [] })
const osDist = ref([])
const activities = ref({ conns: [], logins: [] })
const runtime = ref({ uptime: 0, db_size: 0 })
const tab = ref('conn')

const palette = ['#ec4899', '#8b5cf6', '#06b6d4', '#f59e0b', '#10b981', '#ef4444', '#6366f1', '#84cc16']

const statCards = computed(() => [
  { label: t('dash.users'), value: stat.value.users ?? 0 },
  { label: t('dash.peers'), value: stat.value.peers ?? 0 },
  { label: t('dash.online'), value: stat.value.online ?? 0, color: '#16a34a' },
  { label: t('dash.todayConns'), value: stat.value.today_conns ?? 0 },
  { label: t('dash.todayLogins'), value: stat.value.today_logins ?? 0 }
])

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  // 图例显式钉在顶部：不指定位置时会被 ECharts 摆到绘图区下方，
  // 跟 X 轴日期标签叠在一起（窄卡片上尤其明显）。
  legend: {
    top: 0, left: 'center', itemWidth: 14, itemHeight: 8,
    textStyle: { fontSize: 12 }
  },
  // containLabel 让坐标轴文字也算进绘图区内，避免贴边溢出
  grid: { left: 8, right: 16, top: 48, bottom: 14, containLabel: true },
  xAxis: {
    type: 'category',
    boundaryGap: false,
    data: trend.value.dates || [],
    // 只显示 MM-DD，日期多时自动隐藏重叠标签
    axisLabel: { fontSize: 11, hideOverlap: true, formatter: v => String(v).slice(5) },
    axisTick: { show: false }
  },
  yAxis: {
    type: 'value',
    minInterval: 1,
    axisLabel: { fontSize: 11 },
    splitLine: { lineStyle: { opacity: .35 } }
  },
  series: [
    { name: t('dash.conns'), type: 'line', smooth: true, data: trend.value.conns || [], itemStyle: { color: palette[0] }, areaStyle: { opacity: .1 } },
    { name: t('dash.logins'), type: 'line', smooth: true, data: trend.value.logins || [], itemStyle: { color: palette[1] }, areaStyle: { opacity: .1 } },
    { name: t('dash.files'), type: 'line', smooth: true, data: trend.value.files || [], itemStyle: { color: palette[2] }, areaStyle: { opacity: .1 } }
  ]
}))

const osOption = computed(() => ({
  tooltip: { trigger: 'item' },
  legend: { bottom: 0 },
  series: [{
    type: 'pie', radius: ['45%', '70%'], center: ['50%', '45%'],
    data: (osDist.value || []).map((x, i) => ({ value: x.value, name: x.name, itemStyle: { color: palette[i % palette.length] } })),
    label: { formatter: '{b}: {c}' }
  }]
}))

const rate = computed(() => {
  const total = stat.value.peers || 0
  return total ? Math.round((stat.value.online || 0) / total * 100) : 0
})
const gaugeOption = computed(() => ({
  series: [{
    type: 'gauge', min: 0, max: 100, radius: '90%',
    progress: { show: true, width: 18, itemStyle: { color: palette[0] } },
    axisLine: { lineStyle: { width: 18 } },
    pointer: { show: false }, axisTick: { show: false }, splitLine: { show: false }, axisLabel: { show: false },
    detail: { valueAnimation: true, formatter: '{value}%', fontSize: 30, offsetCenter: [0, '0%'] },
    title: { offsetCenter: [0, '35%'] },
    data: [{ value: rate.value, name: t('dash.onlineRate') }]
  }]
}))

const uptimeText = computed(() => {
  const s = runtime.value.uptime || 0
  const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60)
  return `${d}d ${h}h ${m}m`
})
const dbSizeText = computed(() => ((runtime.value.db_size || 0) / 1048576).toFixed(2) + ' MB')

function fmt(ts) { return ts > 0 ? new Date(ts * 1000).toLocaleString() : '-' }

async function loadAll() {
  const [s, tr, os, ac, rt] = await Promise.all([
    api.get('/admin/api/dashboard'),
    api.get(`/admin/api/stats/trend?days=${days.value}`),
    api.get('/admin/api/stats/os-dist'),
    api.get('/admin/api/stats/activities'),
    api.get('/admin/api/stats/runtime')
  ])
  stat.value = s; trend.value = tr; osDist.value = os || []
  activities.value = ac; runtime.value = rt
}
onMounted(loadAll)
</script>

<style scoped>
.dash-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(340px, 1fr)); gap: 16px; margin-bottom: 20px; }
.chart-card { min-height: 340px; }
.chart-title { font-weight: 600; margin-bottom: 14px; display: flex; align-items: center; justify-content: space-between; }
.gauge-card { display: flex; flex-direction: column; }
.quick-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
.quick-item { display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 18px 8px;
  border-radius: 14px; background: rgba(255,255,255,.45); cursor: pointer; font-size: 13px;
  transition: transform .18s, box-shadow .18s; }
.quick-item:hover { transform: translateY(-3px); box-shadow: 0 8px 20px rgba(168,85,247,.25); }
.quick-item .el-icon { font-size: 24px; color: var(--brand); }
</style>
