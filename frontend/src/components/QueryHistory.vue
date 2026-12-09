<script setup lang="ts">
import { History, Play, RotateCcw, Trash2 } from 'lucide-vue-next'
import { dateTime, t } from '../lib/i18n'
import type { QueryHistoryEntry } from '../lib/types'

defineProps<{ entries: QueryHistoryEntry[]; selectedId: string | null; loading: boolean; error: string }>()
const emit = defineEmits<{ select: [id: string]; restore: [entry: QueryHistoryEntry]; rerun: [entry: QueryHistoryEntry]; clear: [] }>()
</script>

<template>
  <section class="secondary-view history-view" :aria-label="t('history.label')">
    <header><div><p>{{ t('history.eyebrow') }}</p><h3>{{ t('history.label') }}</h3></div><button class="icon-text-button danger-text" type="button" :disabled="loading || (entries.length === 0 && !error)" @click="emit('clear')"><Trash2 :size="14" />{{ t('history.clear') }}</button></header>
    <p v-if="loading" class="secondary-state">{{ t('history.loading') }}</p>
    <p v-else-if="error" class="secondary-state error-state">{{ error }}</p>
    <p v-else-if="entries.length === 0" class="secondary-state"><History :size="22" />{{ t('history.empty') }}</p>
    <div v-else class="history-list"><article v-for="entry in entries" :key="entry.id" :data-entry-id="entry.id" :class="{ selected: selectedId === entry.id }" :title="t('history.doubleClick')" @click="emit('select', entry.id)" @dblclick="emit('rerun', entry)"><div class="history-main"><b>{{ entry.database }}.{{ entry.collection }}</b><code>{{ entry.filter || '{}' }}</code><span>{{ t('history.meta', { time: dateTime(entry.executedAt), shown: entry.resultCount, total: entry.total, ms: entry.durationMilliseconds }) }}</span></div><div class="history-actions"><button type="button" :title="t('history.restore')" :aria-label="t('history.restore')" @click.stop="emit('restore', entry)"><RotateCcw :size="14" /></button><button type="button" data-action="rerun" :title="t('history.rerun')" :aria-label="t('history.rerun')" @click.stop="emit('rerun', entry)"><Play :size="14" fill="currentColor" /></button></div></article></div>
  </section>
</template>
