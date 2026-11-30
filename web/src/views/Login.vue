<template>
  <div class="auth-wrap">
    <div class="auth-card">
      <div class="auth-logo">R</div>
      <h2>{{ t('login.title') }}</h2>
      <div class="sub">Rustdesk Api Server Pro</div>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item :label="t('login.username')">
          <el-input v-model="form.username" autofocus @keyup.enter="submit" />
        </el-form-item>
        <el-form-item :label="t('login.password')">
          <el-input v-model="form.password" type="password" show-password @keyup.enter="submit" />
        </el-form-item>
        <el-button type="primary" size="large" style="width:100%" :loading="loading" @click="submit">
          {{ t('login.submit') }}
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
const form = reactive({ username: '', password: '' })
const loading = ref(false)

async function submit() {
  loading.value = true
  try {
    const data = await api.post('/admin/api/login', form)
    setToken(data.token)
    router.replace('/dashboard')
  } catch (e) {
    ElMessage.error(e.message || t('login.error'))
  } finally {
    loading.value = false
  }
}
</script>
