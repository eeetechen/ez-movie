<script setup lang="ts">
import type { LinkMethod } from '../api'
import { t } from '../i18n'

const props = defineProps<{
  idPrefix: string
  libraryDir: string
  linkMethod: LinkMethod
  libraryError?: string | null
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:libraryDir': [value: string]
  'update:linkMethod': [value: LinkMethod]
}>()

function onDirInput(event: Event): void {
  emit('update:libraryDir', (event.target as HTMLInputElement).value)
}

function onMethodChange(method: LinkMethod): void {
  emit('update:linkMethod', method)
}
</script>

<template>
  <div class="field-group">
    <div class="field">
      <label class="field__label" :for="`${props.idPrefix}-library-dir`">
        {{ t('libraryDir') }}
      </label>
      <input
        :id="`${props.idPrefix}-library-dir`"
        class="field__control"
        type="text"
        spellcheck="false"
        placeholder="/volume1/media"
        :value="props.libraryDir"
        :disabled="props.disabled"
        :aria-invalid="props.libraryError ? 'true' : undefined"
        :aria-describedby="props.libraryError ? `${props.idPrefix}-library-error` : `${props.idPrefix}-library-help`"
        @input="onDirInput"
      />
      <p :id="`${props.idPrefix}-library-help`" class="field__help">
        {{ t('libraryDirHelp') }}
      </p>
      <p v-if="props.libraryError" :id="`${props.idPrefix}-library-error`" class="field-error" role="alert">
        {{ props.libraryError }}
      </p>
    </div>

    <fieldset class="radio-fieldset" :disabled="props.disabled">
      <legend class="field__label">{{ t('fileHandling') }}</legend>
      <div class="radio-cards">
        <label
          class="radio-card"
          :class="{ 'radio-card--selected': props.linkMethod === 'hardlink' }"
        >
          <input
            type="radio"
            :name="`${props.idPrefix}-link-method`"
            value="hardlink"
            :checked="props.linkMethod === 'hardlink'"
            @change="onMethodChange('hardlink')"
          />
          <span class="radio-card__body">
            <span class="radio-card__title">{{ t('hardlink') }}</span>
            <span class="radio-card__help">{{ t('hardlinkHelp') }}</span>
          </span>
        </label>

        <label
          class="radio-card"
          :class="{ 'radio-card--selected': props.linkMethod === 'copy' }"
        >
          <input
            type="radio"
            :name="`${props.idPrefix}-link-method`"
            value="copy"
            :checked="props.linkMethod === 'copy'"
            @change="onMethodChange('copy')"
          />
          <span class="radio-card__body">
            <span class="radio-card__title">{{ t('copy') }}</span>
            <span class="radio-card__help">{{ t('copyHelp') }}</span>
          </span>
        </label>
      </div>
    </fieldset>
  </div>
</template>
