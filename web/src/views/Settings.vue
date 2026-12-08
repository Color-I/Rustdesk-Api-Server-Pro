<template>
  <div class="page">
    <div class="card-box" style="max-width:860px">
      <div style="font-weight:600;margin-bottom:6px">{{ t('settings.title') }}</div>
      <div style="color:var(--text-sub);font-size:13px;margin-bottom:18px">{{ t('settings.saveTip') }}</div>

      <el-collapse v-model="openPanels">
        <el-collapse-item :title="t('settings.serverInfo')" name="server">
          <el-form label-position="top" style="margin-top:12px">
            <el-form-item :label="t('dash.idServer')">
              <el-input v-model="form.id_server" placeholder="hbbs.example.com"><template #append>
                <el-button @click="copy(form.id_server)">{{ t('settings.copy') }}</el-button>
              </template></el-input>
            </el-form-item>
            <el-form-item :label="t('dash.relayServer')">
              <el-input v-model="form.relay_server" placeholder="hbbr.example.com"><template #append>
                <el-button @click="copy(form.relay_server)">{{ t('settings.copy') }}</el-button>
              </template></el-input>
            </el-form-item>
            <el-form-item :label="t('dash.apiServer')">
              <el-input v-model="form.api_server" placeholder="http://host:21114"><template #append>
                <el-button @click="copy(form.api_server)">{{ t('settings.copy') }}</el-button>
              </template></el-input>
            </el-form-item>
            <el-form-item :label="t('dash.key')">
              <el-input v-model="form.key" type="password" show-password placeholder="hbbs -k _ 公钥"><template #append>
                <el-button @click="copy(form.key)">{{ t('settings.copy') }}</el-button>
              </template></el-input>
            </el-form-item>
            <el-form-item :label="t('settings.deliverKey')">
              <div style="display:flex;align-items:center;gap:12px">
                <el-switch v-model="form.deliver_key" />
                <span style="color:var(--text-sub);font-size:13px">{{ t('settings.deliverKeyTip') }}</span>
              </div>
            </el-form-item>
            <el-alert v-if="!form.deliver_key" :title="t('settings.deliverKeyOff')" type="warning"
              :closable="false" show-icon style="margin-bottom:14px" />
            <div style="display:flex;gap:10px;align-items:center;flex-wrap:wrap">
              <el-button @click="genQR">{{ t('settings.qr') }}</el-button>
              <el-button @click="runCheck" :loading="checking">{{ t('settings.check') }}</el-button>
            </div>
            <div v-if="qrData" style="margin-top:14px;text-align:center">
              <img :src="qrData" style="width:180px;height:180px;background:#fff;padding:8px;border-radius:8px" />
              <div style="color:var(--text-sub);font-size:12px;margin-top:6px">{{ t('settings.qrTip') }}</div>
            </div>
            <el-alert v-if="health" style="margin-top:14px" :type="healthOk ? 'success' : 'warning'" :closable="false">
              ID: {{ health.id_server }} · {{ t('dash.relayServer') }}: {{ health.relay_server }} · API: {{ health.api_server }}
            </el-alert>
          </el-form>
        </el-collapse-item>

        <el-collapse-item :title="t('settings.advanced')" name="advanced">
          <el-form label-position="top" style="margin-top:12px">
            <el-form-item :label="t('settings.retention')">
              <el-input v-model="form.retention_days" type="number" style="width:180px" />
            </el-form-item>
            <el-form-item :label="t('settings.registration')"><el-switch v-model="form.enable_registration" /></el-form-item>
          </el-form>
        </el-collapse-item>

        <el-collapse-item :title="t('settings.smtpTitle')" name="smtp">
          <el-steps :active="smtpStep" finish-status="success" simple style="margin-top:12px">
            <el-step :title="t('settings.smtpStep1')" /><el-step :title="t('settings.smtpStep2')" /><el-step :title="t('settings.smtpStep3')" />
          </el-steps>
          <el-form label-position="top" style="margin-top:16px">
            <el-form-item :label="t('settings.smtpHost')"><el-input v-model="form.smtp.smtp_host" placeholder="smtp.example.com" /></el-form-item>
            <el-form-item :label="t('settings.smtpPort')"><el-input v-model="form.smtp.smtp_port" type="number" style="width:180px" placeholder="587 或 465" /></el-form-item>
            <el-form-item :label="t('settings.smtpUser')"><el-input v-model="form.smtp.smtp_user" /></el-form-item>
            <el-form-item :label="t('settings.smtpPass')">
              <el-input v-model="form.smtp.smtp_pass" type="password" show-password
                :placeholder="passSet ? (form.smtp.smtp_pass ? '' : t('settings.passKept')) : t('settings.passEmpty')" />
            </el-form-item>
            <el-form-item :label="t('settings.smtpFrom')"><el-input v-model="form.smtp.smtp_from" placeholder="Rustdesk <no-reply@example.com>" /></el-form-item>
          </el-form>
        </el-collapse-item>
      </el-collapse>

      <div style="display:flex;gap:10px;align-items:center;margin-top:24px;padding-top:18px;border-top:1px solid var(--glass-border);flex-wrap:wrap">
        <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
        <div style="flex:1"></div>
        <el-input v-model="testTo" :placeholder="t('settings.testTo')" style="width:220px" />
        <el-button @click="sendTest">{{ t('settings.testMail') }}</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { api } from '../api'

const { t } = useI18n()
const PASS_MASK = '********'
const form = reactive({
  id_server: '', relay_server: '', api_server: '', key: '',
  deliver_key: true,
  retention_days: '90', enable_registration: false,
  smtp: { smtp_host: '', smtp_port: '', smtp_user: '', smtp_pass: '', smtp_from: '' }
})
const openPanels = ref(['server'])
const saving = ref(false); const testTo = ref(''); const passSet = ref(false)
const qrData = ref(''); const health = ref(null); const checking = ref(false)
const smtpStep = computed(() => {
  let s = 0
  if (form.smtp.smtp_host) s = 1
  if (form.smtp.smtp_user && form.smtp.smtp_pass) s = 2
  if (form.smtp.smtp_from) s = 3
  return s
})
const healthOk = computed(() => health.value && Object.entries(health.value)
  .filter(([k]) => ['id_server', 'relay_server', 'api_server'].includes(k))
  .every(([, v]) => v === '正常'))

onMounted(async () => {
  const d = await api.get('/admin/api/settings')
  Object.assign(form, {
    id_server: d.rustdesk?.id_server || '', relay_server: d.rustdesk?.relay_server || '',
    api_server: d.rustdesk?.api_server || '', key: d.rustdesk?.key || '',
    deliver_key: d.deliver_key !== false,
    retention_days: d.retention_days || '90', enable_registration: !!d.enable_registration
  })
  for (const k of ['smtp_host', 'smtp_port', 'smtp_user', 'smtp_from']) form.smtp[k] = d.smtp?.[k] || ''
  passSet.value = !!(d.smtp?.smtp_pass)
  form.smtp.smtp_pass = passSet.value ? PASS_MASK : ''
})
async function copy(v) {
  if (!v) return
  try { await navigator.clipboard.writeText(v); ElMessage.success(t('settings.copied')) }
  catch { ElMessage.error(t('settings.copyFail')) }
}
async function genQR() {
  // 关闭「下发公钥」时二维码里不带 key：客户端扫码导入后本地 key 为空，
  // 登录态连接时就不会走 secure_tcp（规避开源版 hbbs 的 Failed to secure tcp）。
  const key = form.deliver_key ? form.key : ''
  const text = [form.id_server, form.relay_server, form.api_server, key].filter(Boolean).join('\n')
  if (!text) { ElMessage.warning(t('settings.qrEmpty')); return }
  qrData.value = await QRCode.toDataURL(text, { width: 360, margin: 1 })
}
async function runCheck() {
  checking.value = true
  try { health.value = await api.post('/admin/api/maintenance/health-check') }
  finally { checking.value = false }
}
async function save() {
  saving.value = true
  try {
    const body = {
      id_server: form.id_server, relay_server: form.relay_server, api_server: form.api_server, key: form.key,
      deliver_key: form.deliver_key,
      retention_days: String(form.retention_days || '0'), enable_registration: form.enable_registration,
      smtp: { ...form.smtp }
    }
    if (!form.smtp.smtp_pass || form.smtp.smtp_pass === PASS_MASK) delete body.smtp.smtp_pass
    await api.put('/admin/api/settings', body)
    ElMessage.success(t('settings.saved'))
  } finally { saving.value = false }
}
async function sendTest() {
  if (!testTo.value) return
  await save()
  try { await api.post('/admin/api/mail/test', { to: testTo.value }); ElMessage.success(t('settings.mailSent')) }
  catch (e) { ElMessage.error(e.message) }
}
</script>
