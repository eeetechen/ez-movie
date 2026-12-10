<script setup lang="ts">
import type { Download } from '../api'
import DownloadRow from './DownloadRow.vue'

defineProps<{
  downloads: Download[]
}>()
</script>

<template>
  <div class="download-list">
    <DownloadRow v-for="job in downloads" :key="job.id" :job="job" />
  </div>
</template>
