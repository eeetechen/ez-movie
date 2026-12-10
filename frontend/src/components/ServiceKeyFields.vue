<script setup lang="ts">
import { t } from '../i18n'

const props = defineProps<{
  idPrefix: string
  mteamApiKey: string
  tmdbApiKey: string
  showSavedHelp: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:mteamApiKey': [value: string]
  'update:tmdbApiKey': [value: string]
}>()

function onMteamInput(event: Event): void {
  emit('update:mteamApiKey', (event.target as HTMLInputElement).value)
}

function onTmdbInput(event: Event): void {
  emit('update:tmdbApiKey', (event.target as HTMLInputElement).value)
}
</script>

<template>
  <div class="field-group">
    <div class="field">
      <label class="field__label" :for="`${props.idPrefix}-mteam-key`">
        {{ t('mteamApiKey') }}
      </label>
      <input
        :id="`${props.idPrefix}-mteam-key`"
        class="field__control field__control--mono"
        type="text"
        autocomplete="off"
        spellcheck="false"
        :value="props.mteamApiKey"
        :disabled="props.disabled"
        @input="onMteamInput"
      />
      <p v-if="props.showSavedHelp" class="field__help">
        {{ t('savedCredentialHelp') }}
      </p>
    </div>

    <div class="field">
      <label class="field__label" :for="`${props.idPrefix}-tmdb-key`">
        {{ t('tmdbApiKey') }}
      </label>
      <input
        :id="`${props.idPrefix}-tmdb-key`"
        class="field__control field__control--mono"
        type="text"
        autocomplete="off"
        spellcheck="false"
        :value="props.tmdbApiKey"
        :disabled="props.disabled"
        @input="onTmdbInput"
      />
      <p v-if="props.showSavedHelp" class="field__help">
        {{ t('savedCredentialHelp') }}
      </p>
    </div>
  </div>
</template>
