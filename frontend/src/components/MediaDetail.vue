<script setup lang="ts">
import { computed, ref } from 'vue'
import type { CardDetail } from '../api'
import { t } from '../i18n'
import PosterImage from './PosterImage.vue'

const props = defineProps<{
  detail: CardDetail
  submitting: boolean
  unavailable?: boolean
}>()

const emit = defineEmits<{
  download: []
}>()

const downloadBtnRef = ref<HTMLButtonElement | null>(null)

const isDownloadAvailable = computed(() => props.detail.downloadAvailable && !props.unavailable)
const synopsisText = computed(() => props.detail.synopsis.trim() || t('synopsisMissing'))

function focusDownloadButton(): void {
  downloadBtnRef.value?.focus()
}

defineExpose({ focusDownloadButton })
</script>

<template>
  <article class="media-detail">
    <div class="media-detail__poster">
      <PosterImage
        :poster-path="props.detail.tmdbCard.posterPath"
        :title="props.detail.tmdbCard.title"
        eager
      />
    </div>

    <div class="media-detail__info">
      <header class="media-detail__header">
        <h1 class="media-detail__title">{{ props.detail.tmdbCard.title }}</h1>
        <p v-if="props.detail.tmdbCard.year !== null" class="media-detail__year">
          {{ props.detail.tmdbCard.year }}
        </p>
      </header>

      <div class="media-detail__action">
        <button
          ref="downloadBtnRef"
          type="button"
          class="btn btn--primary btn--large"
          :disabled="!isDownloadAvailable || props.submitting"
          @click="emit('download')"
        >
          {{ props.submitting ? t('downloadSubmitting') : t('download') }}
        </button>
        <p v-if="!isDownloadAvailable" class="media-detail__unavailable" role="status">
          {{ t('downloadUnavailable') }}
        </p>
      </div>

      <section class="media-detail__synopsis">
        <h2 class="section-subtitle">{{ t('synopsis') }}</h2>
        <p class="media-detail__synopsis-text">{{ synopsisText }}</p>
      </section>
    </div>
  </article>
</template>
