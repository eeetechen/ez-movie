<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getCardDetail,
  isApiError,
  postDownload,
  postDownloadConfirm,
  type CardDetail,
  type MediaType,
  type QuotaInfo,
} from '../api'
import DownloadConfirmDialog from '../components/DownloadConfirmDialog.vue'
import MediaDetail from '../components/MediaDetail.vue'
import PageState from '../components/PageState.vue'
import { errorMessageForCode, t } from '../i18n'
import { loadConfig, pushToast } from '../state'

const route = useRoute()
const router = useRouter()

const detailRef = ref<InstanceType<typeof MediaDetail> | null>(null)
const detail = ref<CardDetail | null>(null)
const loading = ref(true)
const errorCode = ref<string | null>(null)

const submitting = ref(false)
const unavailableOverride = ref(false)

const confirmOpen = ref(false)
const confirmSubmitting = ref(false)
const quotedCardId = ref<string | null>(null)
const confirmQuota = ref<QuotaInfo | null>(null)

let activeController: AbortController | null = null

const errorMessage = computed(() => (errorCode.value ? errorMessageForCode(errorCode.value) : ''))

function parseParams(): { type: MediaType; id: string } | null {
  const rawType = String(route.params.tmdbType ?? '')
  const rawId = String(route.params.tmdbId ?? '')
  if ((rawType !== 'movie' && rawType !== 'tv') || !/^[1-9]\d*$/.test(rawId)) {
    return null
  }
  return { type: rawType, id: rawId }
}

async function fetchDetail(): Promise<void> {
  if (activeController) {
    activeController.abort()
    activeController = null
  }

  detail.value = null
  unavailableOverride.value = false
  confirmOpen.value = false
  quotedCardId.value = null
  confirmQuota.value = null

  const params = parseParams()
  if (!params) {
    loading.value = false
    errorCode.value = 'invalid_request'
    return
  }

  const controller = new AbortController()
  activeController = controller
  loading.value = true
  errorCode.value = null

  try {
    const data = await getCardDetail(params.type, params.id, controller.signal)
    if (controller.signal.aborted) {
      return
    }
    detail.value = data
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      return
    }
    errorCode.value = isApiError(err) ? err.code : 'upstream_unavailable'
  } finally {
    if (activeController === controller) {
      loading.value = false
    }
  }
}

async function handleSetupRequired(): Promise<void> {
  pushToast({ message: t('errorSetupRequired'), tone: 'error' })
  await loadConfig()
  void router.replace({ name: 'setup' })
}

async function startDownload(): Promise<void> {
  const current = detail.value
  if (!current || submitting.value) {
    return
  }

  submitting.value = true
  try {
    await postDownload(current.tmdbCard.cardId)
    pushToast({
      message: t('downloadAdded', { title: current.tmdbCard.title }),
      tone: 'success',
      actionLabel: t('openDownloads'),
      actionTo: '/downloads',
    })
  } catch (err) {
    if (isApiError(err)) {
      if (err.code === 'confirm_required' && err.details?.quota) {
        quotedCardId.value = err.details.cardId || current.tmdbCard.cardId
        confirmQuota.value = err.details.quota
        confirmOpen.value = true
        return
      }
      if (err.code === 'no_candidates') {
        unavailableOverride.value = true
        pushToast({ message: t('downloadUnavailable'), tone: 'error' })
        return
      }
      if (err.code === 'setup_required') {
        await handleSetupRequired()
        return
      }
      pushToast({ message: errorMessageForCode(err.code), tone: 'error' })
    } else {
      pushToast({ message: t('errorGeneric'), tone: 'error' })
    }
  } finally {
    submitting.value = false
  }
}

function closeConfirmDialog(): void {
  confirmOpen.value = false
  quotedCardId.value = null
  confirmQuota.value = null
}

async function confirmDownload(): Promise<void> {
  const current = detail.value
  const cardId = quotedCardId.value
  if (!current || !cardId || confirmSubmitting.value) {
    return
  }

  confirmSubmitting.value = true
  try {
    await postDownloadConfirm(cardId)
    closeConfirmDialog()
    pushToast({
      message: t('downloadAdded', { title: current.tmdbCard.title }),
      tone: 'success',
      actionLabel: t('openDownloads'),
      actionTo: '/downloads',
    })
  } catch (err) {
    closeConfirmDialog()
    if (isApiError(err)) {
      if (err.code === 'confirmation_expired') {
        pushToast({ message: t('errorConfirmationExpired'), tone: 'error' })
        return
      }
      if (err.code === 'setup_required') {
        await handleSetupRequired()
        return
      }
      pushToast({ message: errorMessageForCode(err.code), tone: 'error' })
    } else {
      pushToast({ message: t('errorGeneric'), tone: 'error' })
    }
  } finally {
    confirmSubmitting.value = false
  }
}

watch(confirmOpen, (isOpen, wasOpen) => {
  if (wasOpen && !isOpen) {
    void nextTick(() => {
      detailRef.value?.focusDownloadButton()
    })
  }
})

watch(
  () => [route.params.tmdbType, route.params.tmdbId],
  () => {
    void fetchDetail()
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
    <PageState v-if="loading" kind="loading" :message="t('loading')" />
    <PageState
      v-else-if="errorCode || !detail"
      kind="error"
      :message="errorMessage || t('errorNotFound')"
      :show-retry="errorCode !== 'invalid_request'"
      @retry="fetchDetail"
    />
    <template v-else>
      <MediaDetail
        ref="detailRef"
        :detail="detail"
        :submitting="submitting"
        :unavailable="unavailableOverride"
        @download="startDownload"
      />
      <DownloadConfirmDialog
        :open="confirmOpen"
        :quota="confirmQuota"
        :submitting="confirmSubmitting"
        @confirm="confirmDownload"
        @cancel="closeConfirmDialog"
      />
    </template>
  </div>
</template>
