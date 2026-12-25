import { createApp } from 'vue'
import './style.css'
import App from './App.vue'

document.documentElement.dataset.theme = localStorage.getItem('dockdeck-theme') ?? 'light'

createApp(App).mount('#app')
