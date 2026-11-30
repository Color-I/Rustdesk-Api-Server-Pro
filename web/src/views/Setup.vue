<template>
  <div class="auth-wrap">
    <div class="auth-card">
      <div class="auth-logo">R</div>
      <h2>{{ t('setup.title') }}</h2>
      <div class="sub">{{ t('setup.subtitle') }}</div>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item :label="t('setup.username')">
          <el-input v-model="form.username" :placeholder="t('setup.usernameTip')" />
        </el-form-item>
        <el-form-item :label="t('setup.password')">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('setup.confirmPwd')">
          <el-input v-model="form.confirm" type="password" show-password @keyup.enter="submit" />
        </el-form-item>
        <el-button type="primary" size="large" style="width:100%" :loading="loading" @click="submit">
          {{ t('setup.submit') }}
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
const form = reactive({ username: '', password: '', confirm: '' })
const loading = ref(false)

async function submit() {
  if (form.username.length < 2) {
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
    const data = await api.post('/admin/api/setup', { username: form.username, password: form.password })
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
