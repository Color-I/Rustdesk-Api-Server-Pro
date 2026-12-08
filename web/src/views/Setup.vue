<template>
  <div class="auth-wrap">
    <div class="auth-card setup-card">
      <div class="auth-logo">R</div>
      <h2>{{ t('setup.title') }}</h2>
      <div class="sub">{{ t('setup.subtitle') }}</div>

      <el-form label-position="top" @submit.prevent="submit">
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

        <el-alert :title="t('setup.afterNote')" type="info" :closable="false" show-icon />
        <div class="port-note">{{ t('setup.portNote') }}</div>

        <el-button type="primary" size="large" class="full-btn" :loading="loading" @click="submit">
          {{ t('setup.finish') }}
        </el-button>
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
const loading = ref(false)

const form = reactive({ username: '', password: '', confirm: '', email: '' })

async function submit() {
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
  loading.value = true
  try {
    const data = await api.post('/admin/api/setup', {
      username: form.username.trim(),
      password: form.password,
      email: form.email.trim()
    })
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
.setup-card { width: 460px; max-width: 92vw; }
.full-btn { width: 100%; margin-top: 18px; }
.port-note { margin-top: 12px; font-size: 12px; line-height: 1.7; color: var(--text-sub); }
</style>
