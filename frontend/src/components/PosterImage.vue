<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { posterUrl } from '../api'
import { t } from '../i18n'

const props = defineProps<{
  posterPath: string | null
  title: string
  eager?: boolean
}>()

const loadFailed = ref(false)

watch(
  () => props.posterPath,
  () => {
    loadFailed.value = false
  },
)

const imageSrc = computed(() => (loadFailed.value ? null : posterUrl(props.posterPath)))
</script>

<template>
  <div class="poster">
    <img
      v-if="imageSrc"
      class="poster__img"
      :src="imageSrc"
      :alt="t('posterAlt', { title: props.title })"
      :loading="props.eager ? 'eager' : 'lazy'"
      decoding="async"
      @error="loadFailed = true"
    />
    <div v-else class="poster__fallback" role="img" :aria-label="t('posterAlt', { title: props.title })">
      <svg class="poster__icon" viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="M7 4v16" />
        <path d="M17 4v16" />
        <path d="M3 9h4" />
        <path d="M3 15h4" />
        <path d="M17 9h4" />
        <path d="M17 15h4" />
      </svg>
      <span class="poster__missing-text">{{ t('posterMissing') }}</span>
    </div>
  </div>
</template>
