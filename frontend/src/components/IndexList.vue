<script setup lang="ts">
import { KeyRound, RefreshCw } from 'lucide-vue-next'
import type { IndexInfo } from '../lib/types'

defineProps<{ indexes: IndexInfo[]; loading: boolean; error: string }>()
const emit = defineEmits<{ refresh: [] }>()
</script>

<template>
  <section class="secondary-view index-view" aria-label="Indexes">
    <header><div><p>Read-only metadata</p><h3>Indexes</h3></div><button class="icon-text-button" type="button" :disabled="loading" @click="emit('refresh')"><RefreshCw :size="14" />Refresh</button></header>
    <p v-if="loading" class="secondary-state">Loading indexes...</p>
    <div v-else-if="error" class="secondary-state error-state"><p>{{ error }}</p><button type="button" @click="emit('refresh')">Retry</button></div>
    <p v-else-if="indexes.length === 0" class="secondary-state">This collection has no indexes</p>
    <div v-else class="index-table"><div class="index-table-header"><span>Name</span><span>Ordered keys</span><span>Options</span></div><div v-for="index in indexes" :key="index.name" class="index-row"><span class="index-name"><KeyRound :size="14" />{{ index.name }}</span><code>{{ index.keys }}</code><span class="index-options"><b v-if="index.unique">Unique</b><b v-if="index.sparse">Sparse</b><b v-if="index.expireAfterSeconds !== undefined">TTL {{ index.expireAfterSeconds }}s</b><em v-if="!index.unique && !index.sparse && index.expireAfterSeconds === undefined">Standard</em></span></div></div>
  </section>
</template>
