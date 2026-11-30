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

router.beforeEach(async (to) => {
  // 查询初始化状态（接口异常按已初始化处理，走登录页）
  let initialized = true
  try {
    const st = await fetch('/admin/api/setup/status').then(r => r.json())
    initialized = st?.data?.initialized !== false
  } catch { /* 忽略 */ }

  if (to.path === '/setup') {
    // 已初始化还访问安装页 → 回登录页
    return initialized ? { path: '/login' } : true
  }
  if (to.meta.bare) {
    // 免鉴权页（如 /login）：系统未初始化时统一引导到安装向导
    return initialized ? true : { path: '/setup' }
  }
  if (!getToken()) {
    return initialized ? { path: '/login' } : { path: '/setup' }
  }
  return true
})

export default router
