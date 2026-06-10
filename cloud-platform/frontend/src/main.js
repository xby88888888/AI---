import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './styles/responsive.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { formatDate, formatDateTime, formatMoney, formatMoney2 } from './utils/format'

const app = createApp(App)

for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.use(ElementPlus, { size: 'default' })
app.use(createPinia())
app.use(router)
app.config.globalProperties.$money = formatMoney
app.config.globalProperties.$money2 = formatMoney2
app.config.globalProperties.$date = formatDate
app.config.globalProperties.$dateTime = formatDateTime
app.mount('#app')
