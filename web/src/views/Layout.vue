<template>
  <div class="layout">
    <aside class="sidebar">
      <div class="brand"><span class="dot"></span>Rustdesk Api Server Pro</div>
      <div v-for="item in navItems" :key="item.path" class="nav-item"
        :class="{ active: $route.path === item.path }" @click="$router.push(item.path)">
        <el-icon><component :is="item.icon" /></el-icon>
        <span>{{ item.label }}</span>
      </div>
      <div class="sidebar-footer">v{{ ver }} · 单文件部署</div>
    </aside>
    <div class="main">
      <div class="topbar">
        <div class="title">{{ currentTitle }}</div>
        <div class="spacer"></div>
        <el-button text @click="toggleLang">{{ t('lang') }}</el-button>
        <el-dropdown>
          <span style="cursor:pointer;display:flex;align-items:center;gap:6px;color:#374151">
            <el-icon><User /></el-icon>{{ username }}
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="logout">{{ t('common.logout') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
      <div class="content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Odometer, User, Monitor, Connection, DocumentCopy, Key, Setting, Notebook, Folder
} from '@element-plus/icons-vue'
import { api, clearToken } from '../api'
import { switchLang } from '../i18n'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const ver = ref('')
const me = ref({})

api.get('/admin/api/me').then(d => { me.value = d }).catch(() => {})
api.get('/admin/api/dashboard').then(d => { ver.value = d.version || '' }).catch(() => {})

const navItems = computed(() => [
  { path: '/dashboard', label: t('nav.dashboard'), icon: Odometer },
  { path: '/users', label: t('nav.users'), icon: User, admin: true },
  { path: '/peers', label: t('nav.peers'), icon: Monitor },
  { path: '/audit-conn', label: t('nav.auditConn'), icon: Connection },
  { path: '/audit-file', label: t('nav.auditFile'), icon: DocumentCopy },
  { path: '/login-logs', label: t('nav.loginLogs'), icon: Key },
  { path: '/address-books', label: t('nav.addressBooks'), icon: Notebook, admin: true },
  { path: '/device-groups', label: t('nav.deviceGroups'), icon: Folder, admin: true },
  { path: '/settings', label: t('nav.settings'), icon: Setting, admin: true }
].filter(i => !i.admin || me.value.is_admin))

const currentTitle = computed(() => {
  const item = navItems.value.find(i => i.path === route.path)
  return item ? item.label : ''
})

function toggleLang() {
  switchLang(locale.value === 'zh-CN' ? 'en' : 'zh-CN')
}

function logout() {
  api.post('/admin/api/logout').catch(() => {})
  clearToken()
  router.replace('/login')
}
</script>
