import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import HomeView from './views/HomeView.vue'
import WorkDetailView from './views/WorkDetailView.vue'
import NovelReaderView from './views/NovelReaderView.vue'
import ComicReaderView from './views/ComicReaderView.vue'
import './styles.css'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    { path: '/', component: HomeView },
    { path: '/works/:id', component: WorkDetailView },
    { path: '/read/novel/:id', component: NovelReaderView },
    { path: '/read/comic/:id', component: ComicReaderView },
  ],
})

createApp(App).use(router).mount('#app')
