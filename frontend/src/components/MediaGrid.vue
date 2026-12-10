<script setup lang="ts">
import type { TMDBCard } from '../api'
import MediaCard from './MediaCard.vue'

defineProps<{
  cards: TMDBCard[]
}>()
</script>

<template>
  <div class="media-grid">
    <MediaCard v-for="card in cards" :key="card.cardId" :card="card" />
  </div>
</template>
