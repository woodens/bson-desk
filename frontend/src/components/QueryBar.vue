<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown, ChevronUp, Play } from 'lucide-vue-next'
import type { QueryState } from '../lib/types'

const props = defineProps<{ modelValue: QueryState; loading: boolean; error?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: QueryState]; run: [] }>()
const advanced = ref(false)

function update<Key extends keyof QueryState>(key: Key, value: QueryState[Key]) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>

<template>
  <section class="query-bar" aria-label="Query controls">
    <div class="query-main-row">
      <label class="query-filter-field">
        <span>Filter</span>
        <input :value="modelValue.filter" spellcheck="false" @input="update('filter', ($event.target as HTMLInputElement).value)" @keydown.meta.enter.prevent="emit('run')" />
      </label>
      <label class="query-limit-field">
        <span>Rows</span>
        <select :value="modelValue.limit" @change="update('limit', Number(($event.target as HTMLSelectElement).value))">
          <option v-for="limit in [25, 50, 100, 250]" :key="limit" :value="limit">{{ limit }}</option>
        </select>
      </label>
      <button class="icon-text-button" type="button" data-action="advanced" :aria-expanded="advanced" @click="advanced = !advanced">
        <ChevronUp v-if="advanced" :size="15" />
        <ChevronDown v-else :size="15" />
        Advanced
      </button>
      <button class="primary-button" type="button" data-action="run" :disabled="loading" @click="emit('run')">
        <Play :size="14" fill="currentColor" />
        {{ loading ? 'Running' : 'Run' }}
      </button>
    </div>
    <div v-if="advanced" class="query-advanced">
      <label><span>Sort</span><textarea name="sort" :value="modelValue.sort" spellcheck="false" @input="update('sort', ($event.target as HTMLTextAreaElement).value)" /></label>
      <label><span>Projection</span><textarea name="projection" :value="modelValue.projection" spellcheck="false" @input="update('projection', ($event.target as HTMLTextAreaElement).value)" /></label>
      <label class="query-skip"><span>Skip</span><input type="number" min="0" :value="modelValue.skip" @input="update('skip', Math.max(0, Number(($event.target as HTMLInputElement).value)))" /></label>
    </div>
    <p v-if="error" class="inline-error" role="alert">{{ error }}</p>
  </section>
</template>
