import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import HomeView from './views/HomeView.vue'
import SearchView from './views/SearchView.vue'
import CardDetailView from './views/CardDetailView.vue'
import DownloadsView from './views/DownloadsView.vue'
import SetupView from './views/SetupView.vue'
import SettingsView from './views/SettingsView.vue'
import { configState } from './state'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: HomeView,
  },
  {
    path: '/search',
    name: 'search',
    component: SearchView,
  },
  {
    path: '/card/:tmdbType/:tmdbId',
    name: 'card-detail',
    component: CardDetailView,
  },
  {
    path: '/downloads',
    name: 'downloads',
    component: DownloadsView,
  },
  {
    path: '/setup',
    name: 'setup',
    component: SetupView,
  },
  {
    path: '/settings',
    name: 'settings',
    component: SettingsView,
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/',
  },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(_to, _from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  const cfg = configState.value
  if (!cfg) {
    return true
  }
  if (cfg.setupRequired && to.name !== 'setup') {
    return { name: 'setup', replace: true }
  }
  if (!cfg.setupRequired && to.name === 'setup') {
    return { name: 'home', replace: true }
  }
  return true
})
