<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { locale, setLocale, t, type Locale } from '../i18n'
import { restartBannerVisible } from '../state'

const props = defineProps<{
  setupMode?: boolean
}>()

const route = useRoute()

const isHomeActive = computed(
  () => route.name === 'home' || route.name === 'search' || route.name === 'card-detail',
)
const isDownloadsActive = computed(() => route.name === 'downloads')
const isSettingsActive = computed(() => route.name === 'settings')

function onLanguageChange(event: Event): void {
  const target = event.target as HTMLSelectElement
  const next = target.value as Locale
  if (next === 'zh' || next === 'en') {
    setLocale(next, true)
  }
}
</script>

<template>
  <div class="app-shell" :class="{ 'app-shell--setup': props.setupMode }">
    <aside v-if="!props.setupMode" class="sidebar" :aria-label="t('navLabel')">
      <div class="sidebar__top">
        <RouterLink to="/" class="brand">
          <span class="brand__mark" aria-hidden="true">
            <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="2" y="4" width="20" height="16" rx="3" />
              <polygon points="10,9 16,12 10,15" fill="currentColor" stroke="none" />
            </svg>
          </span>
          <span class="brand__name">{{ t('appName') }}</span>
        </RouterLink>

        <nav class="nav-list" :aria-label="t('navLabel')">
          <RouterLink
            to="/"
            class="nav-item"
            :class="{ 'nav-item--active': isHomeActive }"
            :aria-current="isHomeActive ? 'page' : undefined"
          >
            <svg class="nav-item__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M3 10.5 12 3l9 7.5" />
              <path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5" />
            </svg>
            <span>{{ t('navHome') }}</span>
          </RouterLink>

          <RouterLink
            to="/downloads"
            class="nav-item"
            :class="{ 'nav-item--active': isDownloadsActive }"
            :aria-current="isDownloadsActive ? 'page' : undefined"
          >
            <svg class="nav-item__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M12 3v12" />
              <path d="m7 10 5 5 5-5" />
              <path d="M4 19h16" />
            </svg>
            <span>{{ t('navDownloads') }}</span>
          </RouterLink>
        </nav>
      </div>

      <div class="sidebar__bottom">
        <div class="lang-control">
          <label class="lang-control__label" for="sidebar-language">{{ t('language') }}</label>
          <select
            id="sidebar-language"
            class="lang-control__select"
            :value="locale"
            @change="onLanguageChange"
          >
            <option value="zh">{{ t('languageZh') }}</option>
            <option value="en">{{ t('languageEn') }}</option>
          </select>
        </div>

        <RouterLink
          to="/settings"
          class="nav-item"
          :class="{ 'nav-item--active': isSettingsActive }"
          :aria-current="isSettingsActive ? 'page' : undefined"
        >
          <svg class="nav-item__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
          </svg>
          <span>{{ t('navSettings') }}</span>
        </RouterLink>
      </div>
    </aside>

    <div class="shell-body">
      <header class="topbar" :class="{ 'topbar--setup': props.setupMode }">
        <div class="topbar__inner">
          <RouterLink v-if="!props.setupMode" to="/" class="brand brand--compact">
            <span class="brand__mark" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect x="2" y="4" width="20" height="16" rx="3" />
                <polygon points="10,9 16,12 10,15" fill="currentColor" stroke="none" />
              </svg>
            </span>
            <span class="brand__name">{{ t('appName') }}</span>
          </RouterLink>
          <div v-else class="brand brand--compact">
            <span class="brand__mark" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect x="2" y="4" width="20" height="16" rx="3" />
                <polygon points="10,9 16,12 10,15" fill="currentColor" stroke="none" />
              </svg>
            </span>
            <span class="brand__name">{{ t('appName') }}</span>
          </div>

          <div class="topbar__lang">
            <label class="sr-only" for="topbar-language">{{ t('language') }}</label>
            <select
              id="topbar-language"
              class="lang-control__select lang-control__select--compact"
              :value="locale"
              :aria-label="t('language')"
              @change="onLanguageChange"
            >
              <option value="zh">{{ t('languageZh') }}</option>
              <option value="en">{{ t('languageEn') }}</option>
            </select>
          </div>
        </div>
      </header>

      <main class="main-content">
        <div v-if="restartBannerVisible && !props.setupMode && !isSettingsActive" class="banner banner--warning" role="status">
          <span>{{ t('restartRequired') }}</span>
        </div>
        <slot />
      </main>
    </div>

    <nav v-if="!props.setupMode" class="mobile-nav" :aria-label="t('navLabel')">
      <RouterLink
        to="/"
        class="mobile-nav__item"
        :class="{ 'mobile-nav__item--active': isHomeActive }"
        :aria-current="isHomeActive ? 'page' : undefined"
      >
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M3 10.5 12 3l9 7.5" />
          <path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5" />
        </svg>
        <span>{{ t('navHome') }}</span>
      </RouterLink>

      <RouterLink
        to="/downloads"
        class="mobile-nav__item"
        :class="{ 'mobile-nav__item--active': isDownloadsActive }"
        :aria-current="isDownloadsActive ? 'page' : undefined"
      >
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M12 3v12" />
          <path d="m7 10 5 5 5-5" />
          <path d="M4 19h16" />
        </svg>
        <span>{{ t('navDownloads') }}</span>
      </RouterLink>

      <RouterLink
        to="/settings"
        class="mobile-nav__item"
        :class="{ 'mobile-nav__item--active': isSettingsActive }"
        :aria-current="isSettingsActive ? 'page' : undefined"
      >
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="12" cy="12" r="3" />
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
        </svg>
        <span>{{ t('navSettings') }}</span>
      </RouterLink>
    </nav>
  </div>
</template>
