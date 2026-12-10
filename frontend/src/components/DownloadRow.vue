<script setup lang="ts">
import { computed } from 'vue'
import type { Download } from '../api'
import { errorMessageForCode, formatDateTime, formatPercent, t } from '../i18n'

const props = defineProps<{
  job: Download
}>()

const cardLink = computed<string | null>(() => {
  const parts = props.job.cardId.split(':')
  if (parts.length !== 2) return null
  const [type, id] = parts
  if ((type !== 'movie' && type !== 'tv') || !/^\d+$/.test(id)) {
    return null
  }
  return `/card/${type}/${id}`
})

const clampedProgress = computed(() =>
  Math.max(0, Math.min(100, Number.isFinite(props.job.progress) ? props.job.progress : 0)),
)

const statusLabel = computed(() => {
  switch (props.job.status) {
    case 'queued':
      return t('statusQueued')
    case 'downloading':
      return t('statusDownloading')
    case 'organizing':
      return t('statusOrganizing')
    case 'completed':
      return t('statusCompleted')
    case 'failed':
      return t('statusFailed')
  }
})

const archiveMethodLabel = computed(() => {
  if (props.job.linkMethod === 'hardlink') return t('hardlink')
  if (props.job.linkMethod === 'copy') return t('copy')
  return null
})

const errorMessage = computed(() => {
  if (!props.job.error && props.job.status !== 'failed') {
    return null
  }
  return errorMessageForCode(props.job.error?.code, 'errorDownloadFailed')
})
</script>

<template>
  <article class="download-row">
    <div class="download-row__header">
      <div class="download-row__title-wrap">
        <RouterLink v-if="cardLink" :to="cardLink" class="download-row__title-link">
          {{ props.job.title }}
        </RouterLink>
        <h2 v-else class="download-row__title">{{ props.job.title }}</h2>
        <time class="download-row__time" :datetime="props.job.updatedAt">
          {{ formatDateTime(props.job.updatedAt) }}
        </time>
      </div>
      <span class="status-pill" :class="`status-pill--${props.job.status}`">
        {{ statusLabel }}
      </span>
    </div>

    <div class="download-row__progress">
      <progress
        class="native-progress"
        :value="clampedProgress"
        max="100"
        :aria-label="t('downloadProgress', { title: props.job.title })"
      ></progress>
      <span class="download-row__percent">{{ formatPercent(clampedProgress) }}</span>
    </div>

    <dl class="download-row__meta">
      <div class="download-row__meta-item">
        <dt>{{ t('chosenName') }}</dt>
        <dd class="mono-text">{{ props.job.torrentName }}</dd>
      </div>
      <div class="download-row__meta-item">
        <dt>{{ t('downloadStatus') }}</dt>
        <dd>{{ statusLabel }}</dd>
      </div>
      <div v-if="archiveMethodLabel" class="download-row__meta-item">
        <dt>{{ t('archiveMethod') }}</dt>
        <dd>{{ archiveMethodLabel }}</dd>
      </div>
    </dl>

    <p v-if="errorMessage" class="alert-box alert-box--error" role="alert">
      {{ errorMessage }}
    </p>
  </article>
</template>
