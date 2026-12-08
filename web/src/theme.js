import { reactive, watch } from 'vue'

const saved = localStorage.getItem('raspro_theme') || 'light'
const savedColor = localStorage.getItem('raspro_color') || '#ec4899'

export const theme = reactive({
  mode: saved,
  accent: savedColor,
  sidebarCollapsed: localStorage.getItem('raspro_sidebar') === '1'
})

function apply() {
  const root = document.documentElement
  const dark = theme.mode === 'dark'
  root.classList.toggle('dark', dark)
  // 让滚动条、表单原生控件跟随主题，避免深色下出现白色滚动条闪烁
  root.style.colorScheme = dark ? 'dark' : 'light'
  root.style.setProperty('--brand', theme.accent)
  localStorage.setItem('raspro_theme', theme.mode)
  localStorage.setItem('raspro_color', theme.accent)
  localStorage.setItem('raspro_sidebar', theme.sidebarCollapsed ? '1' : '0')
}
apply()
watch(() => [theme.mode, theme.accent, theme.sidebarCollapsed], apply)

export function toggleMode() { theme.mode = theme.mode === 'dark' ? 'light' : 'dark' }
export function setAccent(c) { theme.accent = c }
export function toggleSidebar() { theme.sidebarCollapsed = !theme.sidebarCollapsed }
