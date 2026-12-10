<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'

const props = defineProps<{
  kind: 'loading' | 'empty' | 'error'
  message?: string
  showRetry?: boolean
}>()

const emit = defineEmits<{
  retry: []
}>()

const resolvedMessage = computed(() => {
  if (props.message) {
    return props.message
  }
  if (props.kind === 'loading') {
    return t('loading')
  }
  return t('errorGeneric')
})
</script>

<template>
  <div
    class="page-state"
    :class="`page-state--${props.kind}`"
    :role="props.kind === 'error' ? 'alert' : 'status'"
  >
    <div v-if="props.kind === 'loading'" class="spinner" aria-hidden="true"></div>
    <div v-else-if="props.kind === 'error'" class="page-state__icon page-state__icon--error" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="12" cy="12" r="9" />
        <path d="M12 8v5" />
        <circle cx="12" cy="16.5" r="0.75" fill="currentColor" stroke="none" />
      </svg>
    </div>
    <div v-else class="page-state__icon" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <rect x="3" y="5" width="18" height="14" rx="2" />
        <path d="M8 12h8" />
      </svg>
    </div>

    <p class="page-state__message">{{ resolvedMessage }}</p>

    <button
      v-if="props.showRetry"
      type="button"
      class="btn btn--secondary"
      @click="emit('retry')"
    >
      {{ t('retry') }}
    </button>
  </div>
</template>
