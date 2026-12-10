import { ref } from 'vue'
import { getConfig, isApiError, type ConfigState } from './api'
import { syncLocaleFromConfig } from './i18n'

export type ToastTone = 'info' | 'success' | 'error'

export interface ToastItem {
  id: number
  message: string
  tone: ToastTone
  actionLabel?: string
  actionTo?: string
}

export const configState = ref<ConfigState | null>(null)
export const configLoading = ref<boolean>(true)
export const configErrorCode = ref<string | null>(null)
export const restartBannerVisible = ref<boolean>(false)

export const toasts = ref<ToastItem[]>([])
let nextToastId = 1
const toastTimers = new Map<number, number>()

export function pushToast(options: {
  message: string
  tone?: ToastTone
  actionLabel?: string
  actionTo?: string
  durationMs?: number
}): number {
  const id = nextToastId++
  const item: ToastItem = {
    id,
    message: options.message,
    tone: options.tone ?? 'info',
    actionLabel: options.actionLabel,
    actionTo: options.actionTo,
  }
  toasts.value = [...toasts.value, item]
  const duration = options.durationMs ?? (options.actionTo ? 8000 : 5000)
  if (duration > 0) {
    const timer = window.setTimeout(() => {
      dismissToast(id)
    }, duration)
    toastTimers.set(id, timer)
  }
  return id
}

export function dismissToast(id: number): void {
  const timer = toastTimers.get(id)
  if (timer !== undefined) {
    window.clearTimeout(timer)
    toastTimers.delete(id)
  }
  toasts.value = toasts.value.filter((item) => item.id !== id)
}

export async function loadConfig(): Promise<ConfigState | null> {
  configLoading.value = true
  configErrorCode.value = null
  try {
    const data = await getConfig()
    configState.value = data
    if (data.settings.language) {
      syncLocaleFromConfig(data.settings.language)
    }
    return data
  } catch (err) {
    if (isApiError(err)) {
      configErrorCode.value = err.code
    } else {
      configErrorCode.value = 'internal_error'
    }
    return null
  } finally {
    configLoading.value = false
  }
}

export function applySavedConfig(data: ConfigState): void {
  configState.value = data
  configErrorCode.value = null
  if (data.requiresRestart !== undefined) {
    restartBannerVisible.value = data.requiresRestart
  }
}
