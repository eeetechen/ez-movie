<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import type { QuotaInfo } from '../api'
import { formatBytes, t } from '../i18n'

const props = defineProps<{
  open: boolean
  quota: QuotaInfo | null
  submitting: boolean
}>()

const emit = defineEmits<{
  confirm: []
  cancel: []
}>()

const dialogRef = ref<HTMLDialogElement | null>(null)
const cancelBtnRef = ref<HTMLButtonElement | null>(null)

function syncDialogState(isOpen: boolean): void {
  const el = dialogRef.value
  if (!el) return
  if (isOpen) {
    if (!el.open) {
      el.showModal()
    }
    void nextTick(() => {
      cancelBtnRef.value?.focus()
    })
  } else if (el.open) {
    el.close()
  }
}

watch(
  () => props.open,
  (isOpen) => {
    syncDialogState(isOpen)
  },
)

onMounted(() => {
  if (props.open) {
    syncDialogState(true)
  }
})

function onDismiss(): void {
  if (props.submitting) {
    return
  }
  emit('cancel')
}

function onBackdropClick(event: MouseEvent): void {
  if (event.target === dialogRef.value) {
    onDismiss()
  }
}
</script>

<template>
  <dialog
    ref="dialogRef"
    class="confirm-dialog"
    aria-labelledby="confirm-dialog-title"
    aria-describedby="confirm-dialog-body"
    @cancel.prevent="onDismiss"
    @click="onBackdropClick"
  >
    <div v-if="props.quota" class="confirm-dialog__inner">
      <h2 id="confirm-dialog-title" class="confirm-dialog__title">
        {{ t('confirmTitle') }}
      </h2>
      <p id="confirm-dialog-body" class="confirm-dialog__body">
        {{ props.quota.projectedRatio === null ? t('confirmNoSharing') : t('confirmBody') }}
      </p>

      <dl class="quota-list">
        <div class="quota-list__item">
          <dt>{{ t('confirmShared') }}</dt>
          <dd>{{ formatBytes(props.quota.uploaded) }}</dd>
        </div>
        <div class="quota-list__item">
          <dt>{{ t('confirmDownloaded') }}</dt>
          <dd>{{ formatBytes(props.quota.downloaded) }}</dd>
        </div>
        <div class="quota-list__item">
          <dt>{{ t('confirmSize') }}</dt>
          <dd>{{ formatBytes(props.quota.expectedSize) }}</dd>
        </div>
      </dl>

      <div class="confirm-dialog__actions">
        <button
          ref="cancelBtnRef"
          type="button"
          class="btn btn--secondary"
          :disabled="props.submitting"
          @click="onDismiss"
        >
          {{ t('cancel') }}
        </button>
        <button
          type="button"
          class="btn btn--primary"
          :disabled="props.submitting"
          @click="emit('confirm')"
        >
          {{ props.submitting ? t('downloadSubmitting') : t('confirmDownload') }}
        </button>
      </div>
    </div>
  </dialog>
</template>
