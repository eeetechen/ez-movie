<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { getDownloads, isApiError, type Download } from '../api'
import DownloadList from '../components/DownloadList.vue'
import PageState from '../components/PageState.vue'
import { errorMessageForCode, t } from '../i18n'

const POLL_INTERVAL_MS = 2000

const downloads = ref<Download[]>([])
const loading = ref(true)
const errorCode = ref<string | null>(null)
const pollErrorCode = ref<string | null>(null)

let activeController: AbortController | null = null
let pollTimer: number | null = null
let unmounted = false

const hasActiveJobs = computed(() =>
  downloads.value.some(
    (job) =>
      job.status === 'queued' ||
      job.status === 'downloading' ||
      job.status === 'organizing',
  ),
)

const errorMessage = computed(() => (errorCode.value ? errorMessageForCode(errorCode.value) : ''))
const pollErrorMessage = computed(() =>
  pollErrorCode.value ? errorMessageForCode(pollErrorCode.value) : null,
)

function clearPollTimer(): void {
  if (pollTimer !== null) {
    window.clearTimeout(pollTimer)
    pollTimer = null
  }
}

function scheduleNextPoll(): void {
  clearPollTimer()
  if (unmounted || !hasActiveJobs.value) {
    return
  }
  pollTimer = window.setTimeout(() => {
    void fetchDownloads(false)
  }, POLL_INTERVAL_MS)
}

async function fetchDownloads(isInitial: boolean): Promise<void> {
  if (activeController) {
    activeController.abort()
  }
  const controller = new AbortController()
  activeController = controller

  if (isInitial) {
    loading.value = true
    errorCode.value = null
  }

  try {
    const data = await getDownloads(controller.signal)
    if (controller.signal.aborted || unmounted) {
      return
    }
    downloads.value = Array.isArray(data) ? data : []
    errorCode.value = null
    pollErrorCode.value = null
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      return
    }
    const code = isApiError(err) ? err.code : 'internal_error'
    if (isInitial && downloads.value.length === 0) {
      errorCode.value = code
    } else {
      pollErrorCode.value = code
    }
  } finally {
    if (activeController === controller) {
      loading.value = false
    }
    if (!unmounted) {
      scheduleNextPoll()
    }
  }
}

function onVisibilityChange(): void {
  if (document.visibilityState === 'visible' && hasActiveJobs.value) {
    clearPollTimer()
    void fetchDownloads(false)
  }
}

onMounted(() => {
  void fetchDownloads(true)
  document.addEventListener('visibilitychange', onVisibilityChange)
})

onBeforeUnmount(() => {
  unmounted = true
  clearPollTimer()
  if (activeController) {
    activeController.abort()
  }
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <div class="page">
    <section class="page-section">
      <h1 class="page-title">{{ t('navDownloads') }}</h1>

      <p v-if="pollErrorMessage && downloads.length > 0" class="alert-box alert-box--error" role="alert">
        {{ pollErrorMessage }}
      </p>

      <PageState v-if="loading" kind="loading" :message="t('loading')" />
      <PageState
        v-else-if="errorCode"
        kind="error"
        :message="errorMessage"
        show-retry
        @retry="fetchDownloads(true)"
      />
      <PageState
        v-else-if="downloads.length === 0"
        kind="empty"
        :message="t('downloadsEmpty')"
      />
      <DownloadList v-else :downloads="downloads" />
    </section>
  </div>
</template>
