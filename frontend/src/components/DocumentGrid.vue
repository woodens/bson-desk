<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { formatCell, parseExtJSON, valueType } from '../lib/extjson'
import type { DocumentRow } from '../lib/types'

const props = defineProps<{ documents: DocumentRow[]; total: number; skip: number; limit: number; selectedIdentity: string | null; loading: boolean }>()
const emit = defineEmits<{ select: [identity: string]; page: [skip: number] }>()
const parsedRows = computed(() => props.documents.map((row) => ({ row, value: parseExtJSON(row.document) })))
const columns = computed(() => {
  const values = new Set<string>()
  for (const item of parsedRows.value) Object.keys(item.value).forEach((key) => values.add(key))
  return [...values]
})
const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.limit)))
const currentPage = computed(() => Math.min(pageCount.value, Math.floor(props.skip / props.limit) + 1))
const canNext = computed(() => props.skip + props.documents.length < props.total)
</script>

<template>
  <section class="grid-region" aria-label="Documents grid">
    <div v-if="documents.length === 0 && !loading" class="grid-empty">No documents match this query</div>
    <div v-else class="data-grid-wrap">
      <table class="data-grid">
        <thead><tr><th class="row-number">#</th><th v-for="column in columns" :key="column">{{ column }}</th></tr></thead>
        <tbody>
          <tr v-for="(item, index) in parsedRows" :key="item.row.identity" :class="{ selected: item.row.identity === selectedIdentity }" @click="emit('select', item.row.identity)">
            <td class="row-number">{{ skip + index + 1 }}</td>
            <td v-for="column in columns" :key="column" :class="`cell-${valueType(item.value[column])}`" :title="formatCell(item.value[column])">{{ formatCell(item.value[column]) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <footer class="grid-pagination">
      <span>{{ total.toLocaleString() }} matching documents</span>
      <div class="page-controls">
        <button type="button" data-action="previous" title="Previous page" aria-label="Previous page" :disabled="skip === 0 || loading" @click="emit('page', Math.max(0, skip - limit))"><ChevronLeft :size="16" /></button>
        <span>{{ currentPage }} / {{ pageCount }}</span>
        <button type="button" data-action="next" title="Next page" aria-label="Next page" :disabled="!canNext || loading" @click="emit('page', skip + limit)"><ChevronRight :size="16" /></button>
      </div>
    </footer>
  </section>
</template>
