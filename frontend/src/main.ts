import { createApp } from 'vue'
import App from './App.vue'
import { applyDocumentLocale } from './i18n'
import { router } from './router'
import './styles.css'

applyDocumentLocale()

const app = createApp(App)
app.use(router)
app.mount('#app')
