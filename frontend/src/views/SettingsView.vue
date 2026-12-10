<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getConfig,
  isApiError,
  putConfig,
  testDownloader,
  type ConfigState,
  type DownloaderInput,
  type DownloaderType,
  type LinkMethod,
  type SettingsUpdate,
} from '../api'
import DownloaderFields from '../components/DownloaderFields.vue'
import LibraryFields from '../components/LibraryFields.vue'
import PageState from '../components/PageState.vue'
import ServiceKeyFields from '../components/ServiceKeyFields.vue'
import { errorMessageForCode, locale, setLocale, t, type Locale } from '../i18n'
import { applySavedConfig, pushToast } from '../state'
import { isValidDownloaderHost, isValidLibraryDir, isValidPort } from '../validation'

const loading = ref(true)
const loadErrorCode = ref<string | null>(null)

const downloaderType = ref<DownloaderType>('qbittorrent')
const downloaderHost = ref('')
const downloaderUsername = ref('')
const downloaderPassword = ref('')
const clearPassword = ref(false)

const libraryDir = ref('')
const linkMethod = ref<LinkMethod>('hardlink')
const port = ref('3000')
const mteamApiKey = ref('')
const tmdbApiKey = ref('')

const hostInvalid = ref(false)
const libraryInvalid = ref(false)
const portInvalid = ref(false)

const testing = ref(false)
const testState = ref<{ kind: 'success' } | { kind: 'error'; code: string } | null>(null)

const saving = ref(false)
const saveErrorCode = ref<string | null>(null)
const restartRequired = ref(false)

const loadErrorMessage = computed(() =>
  loadErrorCode.value ? errorMessageForCode(loadErrorCode.value) : '',
)
const hostErrorMessage = computed(() => (hostInvalid.value ? t('validationHost') : null))
const libraryErrorMessage = computed(() => (libraryInvalid.value ? t('validationLibrary') : null))
const portErrorMessage = computed(() => (portInvalid.value ? t('validationPort') : null))

const testTone = computed<'success' | 'error' | null>(() => {
  if (!testState.value) return null
  return testState.value.kind === 'success' ? 'success' : 'error'
})

const testMessage = computed<string | null>(() => {
  if (!testState.value) return null
  if (testState.value.kind === 'success') return t('connectionSuccess')
  return errorMessageForCode(testState.value.code, 'errorDownloaderUnavailable')
})

const saveErrorMessage = computed<string | null>(() =>
  saveErrorCode.value ? errorMessageForCode(saveErrorCode.value, 'errorSave') : null,
)

function populateFromConfig(cfg: ConfigState): void {
  downloaderType.value = cfg.settings.downloader.type || 'qbittorrent'
  downloaderHost.value = cfg.settings.downloader.host ?? ''
  downloaderUsername.value = cfg.settings.downloader.username ?? ''
  downloaderPassword.value = ''
  clearPassword.value = false
  libraryDir.value = cfg.settings.libraryDir ?? ''
  linkMethod.value = cfg.settings.linkMethod || 'hardlink'
  port.value = String(cfg.settings.port || 3000)
  mteamApiKey.value = ''
  tmdbApiKey.value = ''
}

async function fetchSettings(): Promise<void> {
  loading.value = true
  loadErrorCode.value = null
  try {
    const cfg = await getConfig()
    applySavedConfig(cfg)
    populateFromConfig(cfg)
  } catch (err) {
    loadErrorCode.value = isApiError(err) ? err.code : 'internal_error'
  } finally {
    loading.value = false
  }
}

function buildDownloaderInput(): DownloaderInput {
  const input: DownloaderInput = {
    type: downloaderType.value,
    host: downloaderHost.value.trim(),
    username: downloaderUsername.value,
  }
  if (clearPassword.value) {
    input.password = ''
  } else if (downloaderPassword.value !== '') {
    input.password = downloaderPassword.value
  }
  return input
}

function onLanguageChange(event: Event): void {
  const next = (event.target as HTMLSelectElement).value as Locale
  if (next === 'zh' || next === 'en') {
    setLocale(next, true)
  }
}

function onHostChange(val: string): void {
  downloaderHost.value = val
  hostInvalid.value = false
  testState.value = null
}

function onLibraryDirChange(val: string): void {
  libraryDir.value = val
  libraryInvalid.value = false
}

function onPortInput(event: Event): void {
  port.value = (event.target as HTMLInputElement).value
  portInvalid.value = false
}

async function runConnectionTest(): Promise<void> {
  if (!isValidDownloaderHost(downloaderHost.value)) {
    hostInvalid.value = true
    testState.value = null
    return
  }
  hostInvalid.value = false
  testing.value = true
  testState.value = null
  try {
    const res = await testDownloader(buildDownloaderInput())
    if (res.connected) {
      testState.value = { kind: 'success' }
    } else {
      testState.value = { kind: 'error', code: 'downloader_unavailable' }
    }
  } catch (err) {
    testState.value = {
      kind: 'error',
      code: isApiError(err) ? err.code : 'downloader_unavailable',
    }
  } finally {
    testing.value = false
  }
}

async function onSave(): Promise<void> {
  const validHost = isValidDownloaderHost(downloaderHost.value)
  const validLib = isValidLibraryDir(libraryDir.value)
  const validPort = isValidPort(port.value)

  hostInvalid.value = !validHost
  libraryInvalid.value = !validLib
  portInvalid.value = !validPort
  saveErrorCode.value = null

  if (!validHost || !validLib || !validPort) {
    return
  }

  saving.value = true
  const payload: SettingsUpdate = {
    port: Number(port.value.trim()),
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
    applySavedConfig(saved)
    populateFromConfig(saved)
    testState.value = null
    restartRequired.value = Boolean(saved.requiresRestart)
    pushToast({ message: t('settingsSaved'), tone: 'success' })
  } catch (err) {
    saveErrorCode.value = isApiError(err) ? err.code : 'save_error'
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void fetchSettings()
})
</script>

<template>
  <div class="page page--medium">
    <h1 class="page-title">{{ t('navSettings') }}</h1>

    <PageState v-if="loading" kind="loading" :message="t('loading')" />
    <PageState
      v-else-if="loadErrorCode"
      kind="error"
      :message="loadErrorMessage"
      show-retry
      @retry="fetchSettings"
    />

    <form v-else class="settings-form" novalidate @submit.prevent="onSave">
      <div v-if="restartRequired" class="alert-box alert-box--warning" role="status">
        {{ t('restartRequired') }}
      </div>

      <section class="settings-card">
        <h2 class="settings-card__title">{{ t('downloaderType') }}</h2>
        <DownloaderFields
          id-prefix="settings"
          :type="downloaderType"
          :host="downloaderHost"
          :username="downloaderUsername"
          :password="downloaderPassword"
          :clear-password="clearPassword"
          :show-saved-password-controls="true"
          :host-error="hostErrorMessage"
          :testing="testing"
          :test-message="testMessage"
          :test-tone="testTone"
          :disabled="saving"
          @update:type="downloaderType = $event; testState = null"
          @update:host="onHostChange"
          @update:username="downloaderUsername = $event; testState = null"
          @update:password="downloaderPassword = $event; testState = null"
          @update:clear-password="clearPassword = $event; testState = null"
          @test="runConnectionTest"
        />
      </section>

      <section class="settings-card">
        <h2 class="settings-card__title">{{ t('libraryDir') }}</h2>
        <LibraryFields
          id-prefix="settings"
          :library-dir="libraryDir"
          :link-method="linkMethod"
          :library-error="libraryErrorMessage"
          :disabled="saving"
          @update:library-dir="onLibraryDirChange"
          @update:link-method="linkMethod = $event"
        />
      </section>

      <section class="settings-card">
        <h2 class="settings-card__title">{{ t('showAdvanced') }}</h2>
        <div class="field-group">
          <div class="field-row">
            <div class="field">
              <label class="field__label" for="settings-language">
                {{ t('language') }}
              </label>
              <select
                id="settings-language"
                class="field__control"
                :value="locale"
                :disabled="saving"
                @change="onLanguageChange"
              >
                <option value="zh">{{ t('languageZh') }}</option>
                <option value="en">{{ t('languageEn') }}</option>
              </select>
            </div>

            <div class="field">
              <label class="field__label" for="settings-port">
                {{ t('port') }}
              </label>
              <input
                id="settings-port"
                class="field__control"
                type="text"
                inputmode="numeric"
                :value="port"
                :disabled="saving"
                :aria-invalid="portErrorMessage ? 'true' : undefined"
                :aria-describedby="portErrorMessage ? 'settings-port-error' : undefined"
                @input="onPortInput"
              />
              <p v-if="portErrorMessage" id="settings-port-error" class="field-error" role="alert">
                {{ portErrorMessage }}
              </p>
            </div>
          </div>

          <ServiceKeyFields
            id-prefix="settings"
            :mteam-api-key="mteamApiKey"
            :tmdb-api-key="tmdbApiKey"
            :show-saved-help="true"
            :disabled="saving"
            @update:mteam-api-key="mteamApiKey = $event"
            @update:tmdb-api-key="tmdbApiKey = $event"
          />
        </div>
      </section>

      <p v-if="saveErrorMessage" class="alert-box alert-box--error" role="alert">
        {{ saveErrorMessage }}
      </p>

      <div class="settings-actions">
        <button type="submit" class="btn btn--primary btn--large" :disabled="saving">
          {{ saving ? t('saving') : t('save') }}
        </button>
      </div>
    </form>
  </div>
</template>
