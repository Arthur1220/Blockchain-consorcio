import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

// Importando nossos CSS padrão
import './assets/base.css'
import './assets/main.css'

createApp(App)
  .use(router)
  .mount('#app')