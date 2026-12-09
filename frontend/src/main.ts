import {createApp} from 'vue'
import App from './App.vue'
import './style.css';
import { restoreTheme } from './lib/theme'

if (navigator.userAgent.includes('Macintosh')) document.documentElement.dataset.platform = 'darwin'
restoreTheme()

createApp(App).mount('#app')
