<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppShell from './components/AppShell.vue'
import PageState from './components/PageState.vue'
import ToastRegion from './components/ToastRegion.vue'
import { errorMessageForCode, t } from './i18n'
import { configErrorCode, configLoading, configState, loadConfig } from './state'

const route = useRoute()
const router = useRouter()

const isSetupMode = computed(() => {
  if (!configState.value) {
    return true
  }
  return configState.value.setupRequired || route.name === 'setup'
})

function syncRouteWithConfig(): void {
  const cfg = configState.value
  if (!cfg) {
    return
  }
  if (cfg.setupRequired && route.name !== 'setup') {
    void router.replace({ name: 'setup' })
  } else if (!cfg.setupRequired && route.name === 'setup') {
    void router.replace({ name: 'home' })
  }
}

watch(
  () => [configState.value?.setupRequired, route.name],
  () => {
    syncRouteWithConfig()
  },
)

onMounted(async () => {
  await loadConfig()
  syncRouteWithConfig()
})
</script>

<template>
  <AppShell :setup-mode="isSetupMode">
    <PageState v-if="configLoading && !configState" kind="loading" :message="t('loading')" />
    <PageState
      v-else-if="!configState"
      kind="error"
      :message="errorMessageForCode(configErrorCode)"
      show-retry
      @retry="loadConfig()"
    />
    <RouterView v-else />
  </AppShell>
  <ToastRegion />
</template>
