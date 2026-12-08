import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from './api'

const routes = [
  { path: '/setup', component: () => import('./views/Setup.vue'), meta: { bare: true } },
  { path: '/login', component: () => import('./views/Login.vue'), meta: { bare: true } },
  {
    path: '/',
    component: () => import('./views/Layout.vue'),
    children: [
      { path: '', redirect: '/dashboard' },
      { path: 'dashboard', component: () => import('./views/Dashboard.vue') },
      { path: 'users', component: () => import('./views/Users.vue') },
      { path: 'peers', component: () => import('./views/Peers.vue') },
      { path: 'audit-conn', component: () => import('./views/AuditConn.vue') },
      { path: 'audit-file', component: () => import('./views/AuditFile.vue') },
      { path: 'login-logs', component: () => import('./views/LoginLogs.vue') },
      { path: 'address-books', component: () => import('./views/AddressBooks.vue') },
      { path: 'device-groups', component: () => import('./views/Groups.vue') },
      { path: 'settings', component: () => import('./views/Settings.vue') }
    ]
  },
  { path: '/:pathMatch(.*)*', redirect: '/' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 初始化状态在本次会话内只查一次。
// 之前每次路由跳转都打一遍 /admin/api/setup/status，导航要等网络返回，
// 表现为「切页面时先白一下再出来」。
let initialized = null

async function checkInitialized() {
  if (initialized !== null) return initialized
  try {
    const st = await fetch('/admin/api/setup/status').then(r => r.json())
    initialized = st?.data?.initialized !== false
  } catch {
    initialized = true
  }
  return initialized
}

router.beforeEach(async (to) => {
  const authed = !!getToken()

  // 已登录：直接放行，不做任何网络请求（登录态下的页面跳转必须瞬时完成）
  if (authed) {
    return to.path === '/setup' ? { path: '/dashboard' } : true
  }

  // 未登录：只在免鉴权页（登录/安装）判断一次系统是否已初始化
  const ok = await checkInitialized()
  if (to.path === '/setup') return ok ? { path: '/login' } : true
  if (to.meta.bare) return ok ? true : { path: '/setup' }
  return ok ? { path: '/login' } : { path: '/setup' }
})

export default router
