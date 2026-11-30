<template>
  <div class="page">
    <div class="stat-grid">
      <div class="stat-card"><div class="label">{{ t('dash.users') }}</div><div class="value">{{ stat.users }}</div></div>
      <div class="stat-card"><div class="label">{{ t('dash.peers') }}</div><div class="value">{{ stat.peers }}</div></div>
      <div class="stat-card"><div class="label">{{ t('dash.online') }}</div><div class="value" style="color:#16a34a">{{ stat.online }}</div></div>
      <div class="stat-card"><div class="label">{{ t('dash.todayConns') }}</div><div class="value">{{ stat.today_conns }}</div></div>
      <div class="stat-card"><div class="label">{{ t('dash.todayLogins') }}</div><div class="value">{{ stat.today_logins }}</div></div>
    </div>
    <div class="card-box">
      <div style="font-weight:600;margin-bottom:14px">{{ t('dash.serverInfo') }}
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
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const stat = ref({})
onMounted(async () => { stat.value = await api.get('/admin/api/dashboard') })
</script>
