<script setup lang="ts">
import { t } from '../i18n'
import { dismissToast, toasts } from '../state'
</script>

<template>
  <div class="toast-region" aria-live="polite" aria-atomic="false">
    <div
      v-for="item in toasts"
      :key="item.id"
      class="toast"
      :class="`toast--${item.tone}`"
      :role="item.tone === 'error' ? 'alert' : 'status'"
    >
      <div class="toast__content">
        <span class="toast__message">{{ item.message }}</span>
        <RouterLink
          v-if="item.actionTo && item.actionLabel"
          :to="item.actionTo"
          class="toast__link"
          @click="dismissToast(item.id)"
        >
          {{ item.actionLabel }}
        </RouterLink>
      </div>
      <button
        type="button"
        class="toast__close"
        :aria-label="t('close')"
        @click="dismissToast(item.id)"
      >
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
          <path d="M6 6l12 12M18 6 6 18" />
        </svg>
      </button>
    </div>
  </div>
</template>
