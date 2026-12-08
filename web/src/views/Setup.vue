<template>
  <div class="auth-wrap">
    <div class="auth-card setup-card">
      <div class="auth-logo">R</div>
      <h2>{{ t('setup.title') }}</h2>
      <div class="sub">{{ t('setup.subtitle') }}</div>

      <el-steps :active="step" align-center finish-status="success" class="setup-steps">
        <el-step :title="t('setup.step1')" />
        <el-step :title="t('setup.step2')" />
        <el-step :title="t('setup.step3')" />
      </el-steps>

      <!-- 第一步：部署前提说明 -->
      <div v-if="step === 0" class="intro">
        <p class="intro-desc">{{ t('setup.introDesc') }}</p>
        <ul class="intro-list">
          <li>{{ t('setup.introItem1') }}</li>
          <li>{{ t('setup.introItem2') }}</li>
          <li>{{ t('setup.introItem3') }}</li>
        </ul>
        <el-alert :title="t('setup.introWarn')" type="warning" :closable="false" show-icon />
        <el-button type="primary" size="large" class="full-btn" @click="step = 1">
          {{ t('setup.start') }}
        </el-button>
      </div>

      <!-- 第二步：管理员账户 -->
      <el-form v-else-if="step === 1" label-position="top" @submit.prevent="toServer">
        <el-form-item :label="t('setup.username')">
          <el-input v-model="form.username" :placeholder="t('setup.usernameTip')" autofocus />
        </el-form-item>
        <el-form-item :label="t('setup.password')">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('setup.confirmPwd')">
          <el-input v-model="form.confirm" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('setup.email')">
          <el-input v-model="form.email" :placeholder="t('setup.emailTip')" />
        </el-form-item>
        <div class="btn-row">
          <el-button size="large" @click="step = 0">{{ t('setup.prev') }}</el-button>
          <el-button type="primary" size="large" class="grow" @click="toServer">{{ t('setup.next') }}</el-button>
        </div>
      </el-form>

      <!-- 第三步：服务器连接信息（主机与端口分开填，端口不预置默认值） -->
      <el-form v-else label-position="top" @submit.prevent="submit">
        <div class="section-tip">{{ t('setup.serverTip') }}</div>

        <el-form-item :label="t('setup.idServer')" required>
          <div class="hp">
            <el-input v-model="form.server.id_host" class="host" placeholder="hbbs.example.com" />
            <el-input v-model="form.server.id_port" class="port" :placeholder="t('setup.port')" />
          </div>
        </el-form-item>

        <el-form-item :label="t('setup.relayServer')">
          <div class="hp">
            <el-input v-model="form.server.relay_host" class="host" :placeholder="t('setup.relayTip')" />
            <el-input v-model="form.server.relay_port" class="port" :placeholder="t('setup.port')" />
          </div>
        </el-form-item>

        <el-form-item :label="t('setup.apiServer')" required>
          <div class="hp">
            <el-input v-model="form.server.api_host" class="host" placeholder="api.example.com" />
            <el-input v-model="form.server.api_port" class="port" :placeholder="t('setup.port')" />
          </div>
        </el-form-item>

        <el-form-item :label="t('setup.key')">
          <el-input v-model="form.server.key" type="password" show-password :placeholder="t('setup.keyTip')" />
        </el-form-item>

        <el-form-item :label="t('setup.deliverKey')">
          <div class="sw">
            <el-switch v-model="form.deliver_key" />
            <span class="sw-tip">{{ t('setup.deliverKeyTip') }}</span>
          </div>
        </el-form-item>
        <el-alert v-if="!form.deliver_key" :title="t('setup.deliverKeyOff')" type="warning"
          :closable="false" show-icon style="margin-bottom:14px" />

        <el-collapse class="adv">
          <el-collapse-item :title="t('setup.advanced')" name="adv">
            <el-form-item :label="t('setup.smtpHost')">
              <el-input v-model="form.smtp.smtp_host" placeholder="smtp.example.com" />
            </el-form-item>
            <div class="hp">
              <el-form-item :label="t('setup.smtpPort')" class="host">
                <el-input v-model="form.smtp.smtp_port" :placeholder="t('setup.port')" />
              </el-form-item>
              <el-form-item :label="t('setup.smtpSsl')" class="port">
                <el-switch v-model="form.smtpSSL" />
              </el-form-item>
            </div>
            <el-form-item :label="t('setup.smtpUser')">
              <el-input v-model="form.smtp.smtp_user" />
            </el-form-item>
            <el-form-item :label="t('setup.smtpPass')">
              <el-input v-model="form.smtp.smtp_pass" type="password" show-password />
            </el-form-item>
            <el-form-item :label="t('setup.smtpFrom')">
              <el-input v-model="form.smtp.smtp_from" placeholder="Rustdesk <no-reply@example.com>" />
            </el-form-item>
            <el-form-item :label="t('setup.retention')">
              <el-input v-model="form.retention_days" style="width:160px" />
            </el-form-item>
            <el-form-item :label="t('setup.registration')">
              <el-switch v-model="form.enable_registration" />
            </el-form-item>
          </el-collapse-item>
        </el-collapse>

        <div class="btn-row">
          <el-button size="large" @click="step = 1">{{ t('setup.prev') }}</el-button>
          <el-button type="primary" size="large" class="grow" :loading="loading" @click="submit">
            {{ t('setup.finish') }}
          </el-button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api, setToken } from '../api'

const { t } = useI18n()
const router = useRouter()
const step = ref(0)
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
  confirm: '',
  email: '',
  server: {
    id_host: '', id_port: '',
    relay_host: '', relay_port: '',
    api_host: '', api_port: '',
    key: ''
  },
  smtp: { smtp_host: '', smtp_port: '', smtp_user: '', smtp_pass: '', smtp_from: '' },
  deliver_key: true,
  smtpSSL: true,
  retention_days: '',
  enable_registration: false
})

function toServer() {
  if (form.username.trim().length < 2) {
    ElMessage.warning(t('setup.usernameTip'))
    return
  }
  if (form.password.length < 6) {
    ElMessage.warning(t('setup.password'))
    return
  }
  if (form.password !== form.confirm) {
    ElMessage.warning(t('setup.mismatch'))
    return
  }
  step.value = 2
}

function validateServer() {
  if (!form.server.id_host.trim() || !form.server.id_port.trim()) {
    ElMessage.warning(t('setup.needIdServer'))
    return false
  }
  if (!form.server.api_host.trim() || !form.server.api_port.trim()) {
    ElMessage.warning(t('setup.needApiServer'))
    return false
  }
  return true
}

async function submit() {
  if (!validateServer()) return
  loading.value = true
  try {
    const payload = {
      username: form.username.trim(),
      password: form.password,
      email: form.email.trim(),
      server: {
        id_host: form.server.id_host.trim(), id_port: form.server.id_port.trim(),
        relay_host: form.server.relay_host.trim(), relay_port: form.server.relay_port.trim(),
        api_host: form.server.api_host.trim(), api_port: form.server.api_port.trim(),
        key: form.server.key.trim()
      },
      deliver_key: form.deliver_key,
      smtp: { ...form.smtp, smtp_ssl: form.smtpSSL ? '1' : '0' },
      retention_days: form.retention_days.trim(),
      enable_registration: form.enable_registration
    }
    const data = await api.post('/admin/api/setup', payload)
    setToken(data.token)
    ElMessage.success(t('setup.done'))
    router.replace('/dashboard')
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.setup-card { width: 620px; max-width: 92vw; }
.setup-steps { margin: 6px 0 24px; }
.intro-desc { color: var(--text-main); font-size: 14px; line-height: 1.7; margin: 0 0 12px; }
.intro-list { margin: 0 0 16px; padding-left: 20px; color: var(--text-sub); font-size: 13px; line-height: 1.9; }
.full-btn { width: 100%; margin-top: 18px; }
.btn-row { display: flex; gap: 10px; margin-top: 6px; }
.btn-row .grow { flex: 1; }
.section-tip { font-size: 13px; color: var(--text-sub); margin-bottom: 14px; line-height: 1.6; }
.hp { display: flex; gap: 10px; width: 100%; }
.hp .host { flex: 1; }
.hp .port { width: 130px; flex: none; }
.adv { margin-top: 4px; }
.sw { display: flex; align-items: center; gap: 12px; }
.sw-tip { color: var(--text-sub); font-size: 13px; }
</style>
