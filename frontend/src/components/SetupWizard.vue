<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  isApiError,
  putConfig,
  testDownloader,
  type ConfigState,
  type DownloaderInput,
  type DownloaderType,
  type LinkMethod,
  type SettingsUpdate,
} from '../api'
import { errorMessageForCode, locale, t } from '../i18n'
import { isValidDownloaderHost, isValidLibraryDir } from '../validation'
import DownloaderFields, { DOWNLOADER_DEFAULTS } from './DownloaderFields.vue'
import LibraryFields from './LibraryFields.vue'
import ServiceKeyFields from './ServiceKeyFields.vue'

const props = defineProps<{
  initialConfig: ConfigState
}>()

const emit = defineEmits<{
  completed: [saved: ConfigState]
}>()

const totalSteps = 4
const step = ref(1)

// Preserved wizard values across steps
const mteamApiKey = ref(props.initialConfig.settings.mteamApiKey ?? '')
const tmdbApiKey = ref(props.initialConfig.settings.tmdbApiKey ?? '')

const initialDownloader = props.initialConfig.settings.downloader
const initialDownloaderType: DownloaderType = initialDownloader.type || 'qbittorrent'
const initialDownloaderHost = (initialDownloader.host ?? '').trim()
const initialDownloaderUsername = initialDownloader.username ?? ''
const isDefaultQbConnection =
  initialDownloaderType === 'qbittorrent' &&
  initialDownloaderHost === DOWNLOADER_DEFAULTS.qbittorrent.host &&
  initialDownloaderUsername === DOWNLOADER_DEFAULTS.qbittorrent.username

const downloaderType = ref<DownloaderType>(initialDownloaderType)
const downloaderHost = ref(initialDownloader.host ?? '')
const downloaderUsername = ref(initialDownloaderUsername)
const downloaderPassword = ref(
  isDefaultQbConnection ? DOWNLOADER_DEFAULTS.qbittorrent.password : '',
)
const passwordEdited = ref(false)

const libraryDir = ref(props.initialConfig.settings.libraryDir ?? '')
const linkMethod = ref<LinkMethod>(props.initialConfig.settings.linkMethod || 'hardlink')

const hostInvalid = ref(false)
const libraryInvalid = ref(false)
const testing = ref(false)
const connectionVerified = ref(false)
const testState = ref<
  { kind: 'success' } | { kind: 'required' } | { kind: 'error'; code: string } | null
>(null)

const saving = ref(false)
const saveErrorCode = ref<string | null>(null)

const hostErrorMessage = computed(() => (hostInvalid.value ? t('validationHost') : null))
const libraryErrorMessage = computed(() => (libraryInvalid.value ? t('validationLibrary') : null))

const testTone = computed<'success' | 'error' | null>(() => {
  if (!testState.value) return null
  return testState.value.kind === 'success' ? 'success' : 'error'
})

const testMessage = computed<string | null>(() => {
  if (!testState.value) return null
  if (testState.value.kind === 'success') return t('connectionSuccess')
  if (testState.value.kind === 'required') return t('connectionRequired')
  return errorMessageForCode(testState.value.code, 'errorDownloaderUnavailable')
})

const saveErrorMessage = computed<string | null>(() => {
  if (!saveErrorCode.value) return null
  return errorMessageForCode(saveErrorCode.value, 'errorSave')
})

const downloaderDisplayName = computed(() =>
  downloaderType.value === 'transmission' ? 'Transmission' : 'qBittorrent',
)

function invalidateConnection(): void {
  connectionVerified.value = false
  if (testState.value?.kind === 'success' || testState.value?.kind === 'error') {
    testState.value = null
  }
}

function updateDownloaderType(val: DownloaderType): void {
  downloaderType.value = val
  invalidateConnection()
}

function updateDownloaderHost(val: string): void {
  downloaderHost.value = val
  hostInvalid.value = false
  invalidateConnection()
}

function updateDownloaderUsername(val: string): void {
  downloaderUsername.value = val
  invalidateConnection()
}

function updateDownloaderPassword(val: string): void {
  downloaderPassword.value = val
  passwordEdited.value = true
  invalidateConnection()
}

function shouldOmitPassword(): boolean {
  return (
    !passwordEdited.value &&
    downloaderType.value === initialDownloaderType &&
    downloaderHost.value.trim() === initialDownloaderHost &&
    downloaderUsername.value === initialDownloaderUsername
  )
}

function buildDownloaderInput(): DownloaderInput {
  const input: DownloaderInput = {
    type: downloaderType.value,
    host: downloaderHost.value.trim(),
    username: downloaderUsername.value,
  }
  if (!shouldOmitPassword()) {
    input.password = downloaderPassword.value
  }
  return input
}

function updateLibraryDir(val: string): void {
  libraryDir.value = val
  libraryInvalid.value = false
}

async function runConnectionTest(): Promise<void> {
  if (!isValidDownloaderHost(downloaderHost.value)) {
    hostInvalid.value = true
    connectionVerified.value = false
    testState.value = null
    return
  }
  hostInvalid.value = false
  testing.value = true
  testState.value = null
  try {
    const result = await testDownloader(buildDownloaderInput())
    if (result.connected) {
      connectionVerified.value = true
      testState.value = { kind: 'success' }
    } else {
      connectionVerified.value = false
      testState.value = { kind: 'error', code: 'downloader_unavailable' }
    }
  } catch (err) {
    connectionVerified.value = false
    testState.value = {
      kind: 'error',
      code: isApiError(err) ? err.code : 'downloader_unavailable',
    }
  } finally {
    testing.value = false
  }
}

function goBack(): void {
  saveErrorCode.value = null
  if (step.value > 1) {
    step.value -= 1
  }
}

function nextFromWelcome(): void {
  step.value = 2
}

function nextFromDownloader(): void {
  if (!isValidDownloaderHost(downloaderHost.value)) {
    hostInvalid.value = true
    return
  }
  if (!connectionVerified.value) {
    testState.value = { kind: 'required' }
    return
  }
  step.value = 3
}

function nextFromLibrary(): void {
  if (!isValidLibraryDir(libraryDir.value)) {
    libraryInvalid.value = true
    return
  }
  libraryInvalid.value = false
  saveErrorCode.value = null
  step.value = 4
}

async function finishSetup(): Promise<void> {
  if (!isValidDownloaderHost(downloaderHost.value)) {
    hostInvalid.value = true
    step.value = 2
    return
  }
  if (!connectionVerified.value) {
    testState.value = { kind: 'required' }
    step.value = 2
    return
  }
  if (!isValidLibraryDir(libraryDir.value)) {
    libraryInvalid.value = true
    step.value = 3
    return
  }

  saving.value = true
  saveErrorCode.value = null

  const payload: SettingsUpdate = {
    port: props.initialConfig.settings.port || 3000,
    downloader: buildDownloaderInput(),
    libraryDir: libraryDir.value.trim(),
    language: locale.value,
    linkMethod: linkMethod.value,
  }
  const trimmedMteam = mteamApiKey.value.trim()
  if (trimmedMteam !== '') {
    payload.mteamApiKey = trimmedMteam
  }
  const trimmedTmdb = tmdbApiKey.value.trim()
  if (trimmedTmdb !== '') {
    payload.tmdbApiKey = trimmedTmdb
  }

  try {
    const saved = await putConfig(payload)
    emit('completed', saved)
  } catch (err) {
    saveErrorCode.value = isApiError(err) ? err.code : 'save_error'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="wizard-card">
    <div class="wizard-progress">
      <p class="wizard-progress__text">
        {{ t('setupProgress', { step, total: totalSteps }) }}
      </p>
      <div class="wizard-progress__bars" aria-hidden="true">
        <span
          v-for="idx in totalSteps"
          :key="idx"
          class="wizard-progress__bar"
          :class="{ 'wizard-progress__bar--active': idx <= step }"
        ></span>
      </div>
    </div>

    <div v-if="step === 1" class="wizard-step">
      <h1 class="wizard-step__title">{{ t('setupWelcome') }}</h1>
      <p class="wizard-step__body">{{ t('setupWelcomeBody') }}</p>

      <details class="disclosure">
        <summary class="disclosure__summary">{{ t('showAdvanced') }}</summary>
        <div class="disclosure__content">
          <ServiceKeyFields
            id-prefix="wizard"
            :mteam-api-key="mteamApiKey"
            :tmdb-api-key="tmdbApiKey"
            :show-saved-help="false"
            @update:mteam-api-key="mteamApiKey = $event"
            @update:tmdb-api-key="tmdbApiKey = $event"
          />
        </div>
      </details>

      <div class="wizard-actions wizard-actions--end">
        <button type="button" class="btn btn--primary" @click="nextFromWelcome">
          {{ t('setupStart') }}
        </button>
      </div>
    </div>

    <form v-else-if="step === 2" class="wizard-step" novalidate @submit.prevent="nextFromDownloader">
      <h1 class="wizard-step__title">{{ t('setupDownloader') }}</h1>
      <p class="wizard-step__body">{{ t('setupDownloaderBody') }}</p>

      <DownloaderFields
        id-prefix="wizard"
        :type="downloaderType"
        :host="downloaderHost"
        :username="downloaderUsername"
        :password="downloaderPassword"
        :clear-password="false"
        :show-saved-password-controls="false"
        :host-error="hostErrorMessage"
        :testing="testing"
        :test-message="testMessage"
        :test-tone="testTone"
        @update:type="updateDownloaderType"
        @update:host="updateDownloaderHost"
        @update:username="updateDownloaderUsername"
        @update:password="updateDownloaderPassword"
        @test="runConnectionTest"
      />

      <div class="wizard-actions">
        <button type="button" class="btn btn--ghost" @click="goBack">
          {{ t('back') }}
        </button>
        <button type="submit" class="btn btn--primary">
          {{ t('next') }}
        </button>
      </div>
    </form>

    <form v-else-if="step === 3" class="wizard-step" novalidate @submit.prevent="nextFromLibrary">
      <h1 class="wizard-step__title">{{ t('setupLibrary') }}</h1>
      <p class="wizard-step__body">{{ t('setupLibraryBody') }}</p>

      <LibraryFields
        id-prefix="wizard"
        :library-dir="libraryDir"
        :link-method="linkMethod"
        :library-error="libraryErrorMessage"
        @update:library-dir="updateLibraryDir"
        @update:link-method="linkMethod = $event"
      />

      <div class="wizard-actions">
        <button type="button" class="btn btn--ghost" @click="goBack">
          {{ t('back') }}
        </button>
        <button type="submit" class="btn btn--primary">
          {{ t('next') }}
        </button>
      </div>
    </form>

    <div v-else class="wizard-step">
      <h1 class="wizard-step__title">{{ t('setupDone') }}</h1>
      <p class="wizard-step__body">{{ t('setupDoneBody') }}</p>

      <dl class="summary-list">
        <div class="summary-list__row">
          <dt>{{ t('downloaderType') }}</dt>
          <dd>{{ downloaderDisplayName }}</dd>
        </div>
        <div class="summary-list__row">
          <dt>{{ t('downloaderHost') }}</dt>
          <dd class="mono-text">{{ downloaderHost.trim() }}</dd>
        </div>
        <div class="summary-list__row">
          <dt>{{ t('libraryDir') }}</dt>
          <dd class="mono-text">{{ libraryDir.trim() }}</dd>
        </div>
        <div class="summary-list__row">
          <dt>{{ t('fileHandling') }}</dt>
          <dd>{{ linkMethod === 'hardlink' ? t('hardlink') : t('copy') }}</dd>
        </div>
      </dl>

      <p v-if="saveErrorMessage" class="alert-box alert-box--error" role="alert">
        {{ saveErrorMessage }}
      </p>

      <div class="wizard-actions">
        <button type="button" class="btn btn--ghost" :disabled="saving" @click="goBack">
          {{ t('back') }}
        </button>
        <button type="button" class="btn btn--primary" :disabled="saving" @click="finishSetup">
          {{ saving ? t('saving') : t('setupFinish') }}
        </button>
      </div>
    </div>
  </section>
</template>
