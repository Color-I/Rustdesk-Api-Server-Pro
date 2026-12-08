<template>
  <div class="layout">
    <aside class="sidebar" :class="{ collapsed: theme.sidebarCollapsed }">
      <div class="brand"><span class="dot"></span><span>Rustdesk Api Server Pro</span></div>
      <div v-for="item in allNav" :key="item.path" class="nav-item"
        :class="{ active: $route.path === item.path }" :title="item.label" @click="$router.push(item.path)">
        <el-icon><component :is="item.icon" /></el-icon>
        <span>{{ item.label }}</span>
      </div>
      <div class="sidebar-footer">v{{ ver }} · 单文件部署</div>
    </aside>
    <div class="main">
      <div class="topbar">
        <el-button text @click="toggleSidebar" title="折叠侧栏"><el-icon><Fold /></el-icon></el-button>
        <div class="title">{{ currentTitle }}</div>
        <div class="spacer"></div>
        <el-button text @click="cmdOpen = true" title="Ctrl+K 搜索"><el-icon><Search /></el-icon></el-button>
        <el-dropdown trigger="click">
          <el-button text title="外观"><el-icon><Brush /></el-icon></el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="toggleMode">
                {{ theme.mode === 'dark' ? t('appearance.light') : t('appearance.dark') }}
              </el-dropdown-item>
              <div style="padding:8px 12px;display:flex;gap:8px">
                <span v-for="c in colors" :key="c" :style="{ width:'18px',height:'18px',borderRadius:'50%',background:c,cursor:'pointer',border:theme.accent===c?'2px solid #fff':'2px solid transparent' }" @click="setAccent(c)"></span>
              </div>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button text @click="toggleLang">{{ t('lang') }}</el-button>
        <el-dropdown>
          <span style="cursor:pointer;display:flex;align-items:center;gap:6px;color:var(--text-main)">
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

    <Mascot />

    <div v-if="cmdOpen" class="cmd-search" @click.self="cmdOpen = false">
      <div class="cmd-box">
        <input ref="cmdInput" :placeholder="t('appearance.searchTip')" v-model="cmdQuery" @keydown.esc="cmdOpen = false" @keydown.enter="goFirst" />
        <div v-for="r in filteredNav" :key="r.path" class="cmd-result" @click="go(r.path)">
          <el-icon><component :is="r.icon" /></el-icon>{{ r.label }}
        </div>
        <div v-if="!filteredNav.length" class="cmd-result" style="color:var(--text-sub)">{{ t('common.noData') }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Odometer, User, Monitor, Connection, DocumentCopy, Key, Setting, Notebook, Folder, Fold, Search, Brush
} from '@element-plus/icons-vue'
import { api, clearToken } from '../api'
import { switchLang } from '../i18n'
import { theme, toggleMode, setAccent, toggleSidebar } from '../theme'
import Mascot from '../components/Mascot.vue'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const ver = ref('')
const me = ref({})
const colors = ['#ec4899', '#8b5cf6', '#06b6d4', '#10b981', '#f59e0b', '#ef4444']

api.get('/admin/api/me').then(d => { me.value = d }).catch(() => {})
api.get('/admin/api/dashboard').then(d => { ver.value = d.version || '' }).catch(() => {})

const allNav = computed(() => [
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
  const item = allNav.value.find(i => i.path === route.path)
  return item ? item.label : ''
})
const username = computed(() => me.value.username || '')

function toggleLang() { switchLang(locale.value === 'zh-CN' ? 'en' : 'zh-CN') }
function logout() {
  api.post('/admin/api/logout').catch(() => {})
  clearToken()
  router.replace('/login')
}

const cmdOpen = ref(false)
const cmdQuery = ref('')
const cmdInput = ref(null)
const filteredNav = computed(() => {
  const q = cmdQuery.value.trim().toLowerCase()
  if (!q) return allNav.value
  return allNav.value.filter(i => i.label.toLowerCase().includes(q))
})
function go(path) { cmdOpen.value = false; cmdQuery.value = ''; router.push(path) }
function goFirst() { if (filteredNav.value.length) go(filteredNav.value[0].path) }
function onKey(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault(); cmdOpen.value = true
    nextTick(() => cmdInput.value?.focus())
  }
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>
