<script setup lang="ts">
import { ref, watch } from 'vue'
import { t } from '../i18n'

const props = defineProps<{
  modelValue: string
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  submit: [query: string]
}>()

const inputRef = ref<HTMLInputElement | null>(null)
const showEmptyError = ref(false)

watch(
  () => props.modelValue,
  (val) => {
    if (val.trim() !== '') {
      showEmptyError.value = false
    }
  },
)

function onInput(event: Event): void {
  const target = event.target as HTMLInputElement
  emit('update:modelValue', target.value)
}

function onSubmit(): void {
  const trimmed = props.modelValue.trim()
  if (!trimmed) {
    showEmptyError.value = true
    inputRef.value?.focus()
    return
  }
  showEmptyError.value = false
  emit('submit', trimmed)
}
</script>

<template>
  <form class="search-form" role="search" novalidate @submit.prevent="onSubmit">
    <label class="search-form__label" for="media-search-input">
      {{ t('searchLabel') }}
    </label>
    <div class="search-form__row">
      <div class="search-form__input-wrap">
        <svg class="search-form__icon" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="11" cy="11" r="7" />
          <path d="m20 20-3.5-3.5" />
        </svg>
        <input
          id="media-search-input"
          ref="inputRef"
          class="search-form__input"
          type="search"
          :value="props.modelValue"
          :placeholder="t('searchPlaceholder')"
          :aria-invalid="showEmptyError ? 'true' : undefined"
          :aria-describedby="showEmptyError ? 'media-search-error' : undefined"
          autocomplete="off"
          @input="onInput"
        />
      </div>
      <button class="btn btn--primary search-form__submit" type="submit" :disabled="props.loading">
        {{ props.loading ? t('searching') : t('search') }}
      </button>
    </div>
    <p v-if="showEmptyError" id="media-search-error" class="field-error" role="alert">
      {{ t('searchRequired') }}
    </p>
  </form>
</template>
