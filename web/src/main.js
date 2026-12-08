import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import enLocale from 'element-plus/es/locale/lang/en'
import App from './App.vue'
import router from './router'
import i18n from './i18n'
import { resizable } from './directives/resizable'
import './theme'
import './style.css'

const app = createApp(App)
app.directive('resizable', resizable)

// Element Plus 组件库语言跟随 vue-i18n
app.use(i18n)
app.use(router)
app.use(ElementPlus, {
  locale: document.documentElement.lang === 'en' ? enLocale : zhCn
})
app.mount('#app')
