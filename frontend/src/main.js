import { createApp } from 'vue'
import { theme } from 'ant-design-vue'
import Antd from 'ant-design-vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router/index.js'
import './style.css'
import 'ant-design-vue/dist/reset.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(Antd, {
  theme: {
    algorithm: theme.darkAlgorithm,
    token: {
      colorPrimary: '#58a6ff',
      colorBgContainer: '#161b22',
      colorBgElevated: '#21262d',
      colorBgLayout: '#0d1117',
      borderRadius: 6,
      fontFamily: 'Inter, "PingFang SC", "Microsoft YaHei", system-ui, sans-serif',
    }
  }
})

app.mount('#app')
