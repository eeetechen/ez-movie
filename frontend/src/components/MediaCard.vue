<script setup lang="ts">
import { computed } from 'vue'
import type { TMDBCard } from '../api'
import PosterImage from './PosterImage.vue'

const props = defineProps<{
  card: TMDBCard
}>()

const detailPath = computed(
  () => `/card/${encodeURIComponent(props.card.tmdbType)}/${encodeURIComponent(String(props.card.tmdbId))}`,
)
</script>

<template>
  <RouterLink class="media-card" :to="detailPath">
    <div class="media-card__poster">
      <PosterImage :poster-path="props.card.posterPath" :title="props.card.title" />
    </div>
    <div class="media-card__meta">
      <h3 class="media-card__title">{{ props.card.title }}</h3>
      <p v-if="props.card.year !== null" class="media-card__year">{{ props.card.year }}</p>
    </div>
  </RouterLink>
</template>
