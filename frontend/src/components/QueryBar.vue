<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { ChevronDown, ChevronUp, Play } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { QueryState } from '../lib/types'

const props = defineProps<{ modelValue: QueryState; loading: boolean; error?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: QueryState]; run: [] }>()
const advanced = ref(false)
const filterInput = useTemplateRef<HTMLInputElement>('filterInput')

defineExpose({
  focus() {
    filterInput.value?.focus()
    filterInput.value?.select()
  },
})

function update<Key extends keyof QueryState>(key: Key, value: QueryState[Key]) {
  const next = { ...props.modelValue, [key]: value }
  if (key === 'limit' || key === 'filter' || key === 'sort' || key === 'projection') next.skip = 0
  emit('update:modelValue', next)
}
</script>

<template>
  <section class="query-bar" :aria-label="t('query.controls')">
    <div class="query-main-row">
      <label class="query-filter-field">
        <span>{{ t('query.filter') }}</span>
        <input ref="filterInput" :value="modelValue.filter" spellcheck="false" @input="update('filter', ($event.target as HTMLInputElement).value)" @keydown.meta.enter.prevent="emit('run')" />
      </label>
      <label class="query-limit-field">
        <span>{{ t('query.rows') }}</span>
        <select :value="modelValue.limit" @change="update('limit', Number(($event.target as HTMLSelectElement).value))">
          <option v-for="limit in [25, 50, 100, 250]" :key="limit" :value="limit">{{ limit }}</option>
        </select>
      </label>
      <button class="icon-text-button" type="button" data-action="advanced" :aria-expanded="advanced" @click="advanced = !advanced">
        <ChevronUp v-if="advanced" :size="15" />
        <ChevronDown v-else :size="15" />
        {{ t('query.advanced') }}
      </button>
      <button class="primary-button" type="button" data-action="run" :disabled="loading" @click="emit('run')">
        <Play :size="14" fill="currentColor" />
        {{ loading ? t('query.running') : t('query.run') }}
      </button>
    </div>
    <div v-if="advanced" class="query-advanced">
      <label><span>{{ t('query.sort') }}</span><textarea name="sort" :value="modelValue.sort" spellcheck="false" @input="update('sort', ($event.target as HTMLTextAreaElement).value)" /></label>
      <label><span>{{ t('query.projection') }}</span><textarea name="projection" :value="modelValue.projection" spellcheck="false" @input="update('projection', ($event.target as HTMLTextAreaElement).value)" /></label>
      <label class="query-skip"><span>{{ t('query.skip') }}</span><input type="number" min="0" :value="modelValue.skip" @input="update('skip', Math.max(0, Number(($event.target as HTMLInputElement).value)))" /></label>
    </div>
    <p v-if="error" class="inline-error" role="alert">{{ error }}</p>
  </section>
</template>
