import { createRouter, createWebHistory } from 'vue-router'
import UploadView from '../views/UploadView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', component: UploadView },
    { path: '/review/:taskId', component: () => import('../views/ReviewView.vue') },
    { path: '/download/:taskId', component: () => import('../views/DownloadView.vue') },
  ],
})

export default router
