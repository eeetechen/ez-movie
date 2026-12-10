<script setup lang="ts">
import { useRouter } from 'vue-router'
import type { ConfigState } from '../api'
import PageState from '../components/PageState.vue'
import SetupWizard from '../components/SetupWizard.vue'
import { errorMessageForCode, t } from '../i18n'
import { applySavedConfig, configErrorCode, configLoading, configState, loadConfig, pushToast } from '../state'

const router = useRouter()

function onCompleted(saved: ConfigState): void {
  applySavedConfig(saved)
  pushToast({ message: t('setupSuccess'), tone: 'success' })
  void router.replace({ name: 'home' })
}
</script>

<template>
  <div class="page page--narrow">
    <PageState v-if="configLoading && !configState" kind="loading" :message="t('loading')" />
    <PageState
      v-else-if="!configState"
      kind="error"
      :message="errorMessageForCode(configErrorCode)"
      show-retry
      @retry="loadConfig()"
    />
    <SetupWizard v-else :initial-config="configState" @completed="onCompleted" />
  </div>
</template>
