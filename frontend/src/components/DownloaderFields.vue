<script lang="ts">
import type { DownloaderType } from '../api'

export const DOWNLOADER_DEFAULTS: Record<
  DownloaderType,
  { host: string; username: string; password: string }
> = {
  qbittorrent: {
    host: 'http://qbittorrent:8080',
    username: 'admin',
    password: 'ezmovie2026',
  },
  transmission: {
    host: 'http://transmission:9091',
    username: '',
    password: '',
  },
}
</script>

<script setup lang="ts">
import { t } from '../i18n'

const props = defineProps<{
  idPrefix: string
  type: DownloaderType
  host: string
  username: string
  password: string
  clearPassword: boolean
  showSavedPasswordControls: boolean
  hostError?: string | null
  testing?: boolean
  testMessage?: string | null
  testTone?: 'success' | 'error' | null
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:type': [value: DownloaderType]
  'update:host': [value: string]
  'update:username': [value: string]
  'update:password': [value: string]
  'update:clearPassword': [value: boolean]
  test: []
}>()

function onTypeChange(event: Event): void {
  const nextType = (event.target as HTMLSelectElement).value as DownloaderType
  const prevType = props.type
  if (nextType === prevType) {
    return
  }

  const prevDefaults = DOWNLOADER_DEFAULTS[prevType]
  const nextDefaults = DOWNLOADER_DEFAULTS[nextType]
  const currentHost = props.host.trim()
  const currentUsername = props.username
  const currentPassword = props.password

  emit('update:type', nextType)

  if (currentHost === '' || currentHost === prevDefaults.host) {
    emit('update:host', nextDefaults.host)
  }

  if (currentUsername === '' || currentUsername === prevDefaults.username) {
    emit('update:username', nextDefaults.username)
  }

  if (currentPassword === '' || currentPassword === prevDefaults.password) {
    emit('update:password', nextDefaults.password)
    if (props.showSavedPasswordControls) {
      emit('update:clearPassword', nextDefaults.password === '')
    }
  }
}

function onHostInput(event: Event): void {
  emit('update:host', (event.target as HTMLInputElement).value)
}

function onUsernameInput(event: Event): void {
  emit('update:username', (event.target as HTMLInputElement).value)
}

function onPasswordInput(event: Event): void {
  emit('update:password', (event.target as HTMLInputElement).value)
}

function onClearPasswordChange(event: Event): void {
  const checked = (event.target as HTMLInputElement).checked
  emit('update:clearPassword', checked)
  if (checked) {
    emit('update:password', '')
  }
}
</script>

<template>
  <div class="field-group">
    <div class="field">
      <label class="field__label" :for="`${props.idPrefix}-type`">
        {{ t('downloaderType') }}
      </label>
      <select
        :id="`${props.idPrefix}-type`"
        class="field__control"
        :value="props.type"
        :disabled="props.disabled"
        @change="onTypeChange"
      >
        <option value="qbittorrent">qBittorrent</option>
        <option value="transmission">Transmission</option>
      </select>
    </div>

    <div class="field">
      <label class="field__label" :for="`${props.idPrefix}-host`">
        {{ t('downloaderHost') }}
      </label>
      <input
        :id="`${props.idPrefix}-host`"
        class="field__control"
        type="url"
        inputmode="url"
        autocomplete="url"
        spellcheck="false"
        :placeholder="DOWNLOADER_DEFAULTS[props.type].host"
        :value="props.host"
        :disabled="props.disabled"
        :aria-invalid="props.hostError ? 'true' : undefined"
        :aria-describedby="props.hostError ? `${props.idPrefix}-host-error` : `${props.idPrefix}-host-help`"
        @input="onHostInput"
      />
      <p :id="`${props.idPrefix}-host-help`" class="field__help">
        {{ t('downloaderHostHelp') }}
      </p>
      <p v-if="props.hostError" :id="`${props.idPrefix}-host-error`" class="field-error" role="alert">
        {{ props.hostError }}
      </p>
    </div>

    <div class="field-row">
      <div class="field">
        <label class="field__label" :for="`${props.idPrefix}-username`">
          {{ t('downloaderUsername') }}
        </label>
        <input
          :id="`${props.idPrefix}-username`"
          class="field__control"
          type="text"
          autocomplete="username"
          :value="props.username"
          :disabled="props.disabled"
          @input="onUsernameInput"
        />
      </div>

      <div class="field">
        <label class="field__label" :for="`${props.idPrefix}-password`">
          {{ t('downloaderPassword') }}
        </label>
        <input
          :id="`${props.idPrefix}-password`"
          class="field__control"
          type="password"
          autocomplete="current-password"
          :value="props.password"
          :disabled="props.disabled || props.clearPassword"
          @input="onPasswordInput"
        />
        <p v-if="props.showSavedPasswordControls" class="field__help">
          {{ t('savedCredentialHelp') }}
        </p>
      </div>
    </div>

    <label v-if="props.showSavedPasswordControls" class="checkbox-field">
      <input
        type="checkbox"
        :checked="props.clearPassword"
        :disabled="props.disabled"
        @change="onClearPasswordChange"
      />
      <span>{{ t('clearPassword') }}</span>
    </label>

    <div class="test-connection">
      <button
        type="button"
        class="btn btn--secondary"
        :disabled="props.disabled || props.testing"
        @click="emit('test')"
      >
        {{ props.testing ? t('testingConnection') : t('testConnection') }}
      </button>
      <p
        v-if="props.testMessage"
        class="test-connection__status"
        :class="props.testTone === 'success' ? 'test-connection__status--success' : 'test-connection__status--error'"
        :role="props.testTone === 'error' ? 'alert' : 'status'"
      >
        {{ props.testMessage }}
      </p>
    </div>
  </div>
</template>
