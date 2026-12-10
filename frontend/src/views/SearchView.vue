<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isApiError, postSearch, type TMDBCard } from '../api'
import MediaGrid from '../components/MediaGrid.vue'
import PageState from '../components/PageState.vue'
import SearchForm from '../components/SearchForm.vue'
import { errorMessageForCode, t } from '../i18n'

const route = useRoute()
const router = useRouter()

const inputQuery = ref('')
const activeQuery = ref('')
const cards = ref<TMDBCard[]>([])
const loading = ref(false)
const errorCode = ref<string | null>(null)

let activeController: AbortController | null = null

const errorMessage = computed(() => (errorCode.value ? errorMessageForCode(errorCode.value) : ''))

function readRouteQuery(): string {
  const raw = route.query.q
  if (Array.isArray(raw)) {
    return typeof raw[0] === 'string' ? raw[0] : ''
  }
  return typeof raw === 'string' ? raw : ''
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

async function runSearch(q: string): Promise<void> {
  const trimmed = q.trim()
  activeQuery.value = trimmed

  if (activeController) {
    activeController.abort()
    activeController = null
  }

  if (!trimmed) {
    cards.value = []
    errorCode.value = null
    loading.value = false
    return
  }

  const controller = new AbortController()
  activeController = controller
  loading.value = true
  errorCode.value = null

  try {
    const results = await postSearch(trimmed, controller.signal)
    if (controller.signal.aborted) {
      return
    }
    const list = Array.isArray(results) ? results.map((item) => item.tmdbCard) : []
    cards.value = dedupeCards(list)
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      return
    }
    cards.value = []
    errorCode.value = isApiError(err) ? err.code : 'upstream_unavailable'
  } finally {
    if (activeController === controller) {
      loading.value = false
    }
  }
}

function onSearchSubmit(q: string): void {
  const current = readRouteQuery().trim()
  if (current === q) {
    void runSearch(q)
  } else {
    void router.push({ name: 'search', query: { q } })
  }
}

watch(
  () => route.query.q,
  () => {
    const q = readRouteQuery()
    inputQuery.value = q
    void runSearch(q)
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (activeController) {
    activeController.abort()
  }
})
</script>

<template>
  <div class="page">
    <section class="search-hero">
      <SearchForm v-model="inputQuery" :loading="loading" @submit="onSearchSubmit" />
    </section>

    <section class="page-section">
      <h1 v-if="activeQuery" class="page-title">
        {{ t('searchTitle', { query: activeQuery }) }}
      </h1>

      <PageState v-if="!activeQuery" kind="empty" :message="t('searchRequired')" />
      <PageState v-else-if="loading" kind="loading" :message="t('searching')" />
      <PageState
        v-else-if="errorCode"
        kind="error"
        :message="errorMessage"
        show-retry
        @retry="runSearch(activeQuery)"
      />
      <PageState
        v-else-if="cards.length === 0"
        kind="empty"
        :message="t('searchEmpty')"
      />
      <MediaGrid v-else :cards="cards" />
    </section>
  </div>
</template>
