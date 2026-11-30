<template>
  <div class="page">
    <div class="card-box" style="max-width:760px">
      <div style="font-weight:600;margin-bottom:6px">{{ t('settings.title') }}</div>
      <div style="color:#6b7280;font-size:13px;margin-bottom:18px">{{ t('settings.saveTip') }}</div>
      <el-form label-position="top">
        <el-form-item :label="t('dash.idServer')">
          <el-input v-model="form.id_server" placeholder="hbbs.example.com" />
        </el-form-item>
        <el-form-item :label="t('dash.relayServer')">
          <el-input v-model="form.relay_server" placeholder="hbbr.example.com" />
        </el-form-item>
        <el-form-item :label="t('dash.apiServer')">
          <el-input v-model="form.api_server" placeholder="http://host:21115" />
        </el-form-item>
        <el-form-item :label="t('dash.key')">
          <el-input v-model="form.key" type="password" show-password placeholder="hbbs -k _ 公钥" />
        </el-form-item>

        <el-divider />
        <el-form-item :label="t('settings.retention')">
          <el-input v-model="form.retention_days" type="number" style="width:160px" />
        </el-form-item>
        <el-form-item :label="t('settings.registration')">
          <el-switch v-model="form.enable_registration" />
        </el-form-item>

        <el-divider />
        <div style="font-weight:600;margin-bottom:12px">{{ t('settings.smtpTitle') }}</div>
        <el-form-item :label="t('settings.smtpHost')">
          <el-input v-model="form.smtp.smtp_host" placeholder="smtp.example.com" />
        </el-form-item>
        <el-form-item :label="t('settings.smtpPort')">
          <el-input v-model="form.smtp.smtp_port" type="number" style="width:160px" placeholder="587 或 465" />
        </el-form-item>
        <el-form-item :label="t('settings.smtpUser')">
          <el-input v-model="form.smtp.smtp_user" />
        </el-form-item>
        <el-form-item :label="t('settings.smtpPass')">
          <el-input v-model="form.smtp.smtp_pass" type="password" show-password
            :placeholder="passSet ? (form.smtp.smtp_pass ? '' : t('settings.passKept')) : t('settings.passEmpty')" />
        </el-form-item>
        <el-form-item :label="t('settings.smtpFrom')">
          <el-input v-model="form.smtp.smtp_from" placeholder="Rustdesk <no-reply@example.com>" />
        </el-form-item>

        <div style="display:flex;gap:10px">
          <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
          <el-input v-model="testTo" :placeholder="t('settings.testTo')" style="width:240px" />
          <el-button @click="sendTest">{{ t('settings.testMail') }}</el-button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const PASS_MASK = '********'
const form = reactive({
  id_server: '', relay_server: '', api_server: '', key: '',
  retention_days: '90', enable_registration: false,
  smtp: { smtp_host: '', smtp_port: '', smtp_user: '', smtp_pass: '', smtp_from: '' }
})
const saving = ref(false)
const testTo = ref('')
const passSet = ref(false)

onMounted(async () => {
  const d = await api.get('/admin/api/settings')
  Object.assign(form, {
    id_server: d.rustdesk?.id_server || '',
    relay_server: d.rustdesk?.relay_server || '',
    api_server: d.rustdesk?.api_server || '',
    key: d.rustdesk?.key || '',
    retention_days: d.retention_days || '90',
    enable_registration: !!d.enable_registration
  })
  for (const k of ['smtp_host', 'smtp_port', 'smtp_user', 'smtp_from']) {
    form.smtp[k] = d.smtp?.[k] || ''
  }
  // 密码已设置时回掩码占位（点眼睛也只是掩码，防止明文外泄）
  passSet.value = !!(d.smtp?.smtp_pass)
  form.smtp.smtp_pass = passSet.value ? PASS_MASK : ''
})

async function save() {
  saving.value = true
  try {
    const body = {
      id_server: form.id_server, relay_server: form.relay_server,
      api_server: form.api_server, key: form.key,
      retention_days: String(form.retention_days || '0'),
      enable_registration: form.enable_registration,
      smtp: { ...form.smtp }
    }
    // 掩码值或留空 = 不修改密码
    if (!form.smtp.smtp_pass || form.smtp.smtp_pass === PASS_MASK) delete body.smtp.smtp_pass
    await api.put('/admin/api/settings', body)
    ElMessage.success(t('settings.saved'))
  } finally {
    saving.value = false
  }
}

async function sendTest() {
  if (!testTo.value) return
  await save()
  try {
    await api.post('/admin/api/mail/test', { to: testTo.value })
    ElMessage.success(t('settings.mailSent'))
  } catch (e) {
    ElMessage.error(e.message)
  }
}
</script>
