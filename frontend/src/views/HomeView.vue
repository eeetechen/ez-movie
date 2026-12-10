<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getDiscover, isApiError, type TMDBCard } from '../api'
import MediaGrid from '../components/MediaGrid.vue'
import PageState from '../components/PageState.vue'
import SearchForm from '../components/SearchForm.vue'
import { errorMessageForCode, t } from '../i18n'

const router = useRouter()

const query = ref('')
const rawCards = ref<TMDBCard[]>([])
const loading = ref(true)
const errorCode = ref<string | null>(null)
const viewportLimit = ref(desiredDiscoverCount())
const fetchedLimit = ref(0)

let activeController: AbortController | null = null
let requestedLimit = 0
let resizeTimer: number | null = null

function desiredDiscoverCount(): number {
  if (typeof window === 'undefined') {
    return 12
  }
  const width = window.innerWidth
  if (width < 640) return 6
  if (width < 1120) return 12
  return 20
}

function dedupeCards(items: TMDBCard[]): TMDBCard[] {
  const seen = new Set<string>()
  const result: TMDBCard[] = []
  for (const item of items) {
    if (!seen.has(item.cardId)) {
      seen.add(item.cardId)
      result.push(item)
    }
  }
  return result
}

const visibleCards = computed(() => rawCards.value.slice(0, viewportLimit.value))
const errorMessage = computed(() => (errorCode.value ? errorMessageForCode(errorCode.value) : ''))

async function fetchDiscover(count: number): Promise<void> {
  if (activeController) {
    activeController.abort()
  }
  const controller = new AbortController()
  activeController = controller
  requestedLimit = count

  loading.value = true
  errorCode.value = null
  try {
    const data = await getDiscover(count, controller.signal)
    if (controller.signal.aborted) {
      return
    }
    rawCards.value = dedupeCards(Array.isArray(data) ? data : [])
    fetchedLimit.value = count
  } catch (err) {
    if (controller.signal.aborted) {
      return
    }
    errorCode.value = isApiError(err) ? err.code : 'upstream_unavailable'
  } finally {
    if (activeController === controller) {
      loading.value = false
    }
  }
}

function onSearchSubmit(q: string): void {
  void router.push({ name: 'search', query: { q } })
}

function onResize(): void {
  if (resizeTimer !== null) {
    window.clearTimeout(resizeTimer)
  }
  resizeTimer = window.setTimeout(() => {
    const next = desiredDiscoverCount()
    viewportLimit.value = next
    if (next > fetchedLimit.value && (!loading.value || next > requestedLimit)) {
      void fetchDiscover(next)
    }
  }, 300)
}

onMounted(() => {
  viewportLimit.value = desiredDiscoverCount()
  void fetchDiscover(viewportLimit.value)
  window.addEventListener('resize', onResize)
})

onBeforeUnmount(() => {
  if (activeController) {
    activeController.abort()
  }
  if (resizeTimer !== null) {
    window.clearTimeout(resizeTimer)
  }
  window.removeEventListener('resize', onResize)
})
</script>

<template>
  <div class="page">
    <section class="search-hero">
      <SearchForm v-model="query" @submit="onSearchSubmit" />
    </section>

    <section class="page-section">
      <h1 class="page-title">{{ t('discover') }}</h1>

      <PageState v-if="loading" kind="loading" :message="t('loading')" />
      <PageState
        v-else-if="errorCode"
        kind="error"
        :message="errorMessage"
        show-retry
        @retry="fetchDiscover(viewportLimit)"
      />
      <PageState
        v-else-if="visibleCards.length === 0"
        kind="empty"
        :message="t('discoverEmpty')"
      />
      <MediaGrid v-else :cards="visibleCards" />
    </section>
  </div>
</template>
