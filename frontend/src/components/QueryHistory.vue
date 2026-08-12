<script setup lang="ts">
import { History, Play, RotateCcw, Trash2 } from 'lucide-vue-next'
import type { QueryHistoryEntry } from '../lib/types'

defineProps<{ entries: QueryHistoryEntry[]; selectedId: string | null; loading: boolean; error: string }>()
const emit = defineEmits<{ restore: [entry: QueryHistoryEntry]; rerun: [entry: QueryHistoryEntry]; clear: [] }>()

function displayTime(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}
</script>

<template>
  <section class="secondary-view history-view" aria-label="Query history">
    <header><div><p>Latest successful queries</p><h3>Query history</h3></div><button class="icon-text-button danger-text" type="button" :disabled="entries.length === 0" @click="emit('clear')"><Trash2 :size="14" />Clear</button></header>
    <p v-if="loading" class="secondary-state">Loading query history...</p>
    <p v-else-if="error" class="secondary-state error-state">{{ error }}</p>
    <p v-else-if="entries.length === 0" class="secondary-state"><History :size="22" />Run a query to build history</p>
    <div v-else class="history-list"><article v-for="entry in entries" :key="entry.id" :data-entry-id="entry.id" :class="{ selected: selectedId === entry.id }" @click="emit('restore', entry)"><div class="history-main"><b>{{ entry.database }}.{{ entry.collection }}</b><code>{{ entry.filter || '{}' }}</code><span>{{ displayTime(entry.executedAt) }} · {{ entry.resultCount }}/{{ entry.total }} rows · {{ entry.durationMilliseconds }}ms</span></div><div class="history-actions"><button type="button" title="Restore query" aria-label="Restore query" @click.stop="emit('restore', entry)"><RotateCcw :size="14" /></button><button type="button" data-action="rerun" title="Restore and rerun query" aria-label="Restore and rerun query" @click.stop="emit('rerun', entry)"><Play :size="14" fill="currentColor" /></button></div></article></div>
  </section>
</template>
