<script setup lang="ts">
import { ChevronRight, Database, FolderTree, Leaf, RefreshCw, Search } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { DatabaseNode } from '../lib/types'

defineProps<{ databases: DatabaseNode[]; selectedCollection: string | null; contextCollection: string | null; contextDatabase: string | null; search: string; disabled: boolean }>()
const emit = defineEmits<{ 'update:search': [value: string]; toggleDatabase: [database: string]; selectCollection: [database: string, collection: string]; refresh: []; expandDatabase: [database: string]; menuDatabase: [payload: { database: string; x: number; y: number }]; menuCollection: [payload: { database: string; collection: string; x: number; y: number }] }>()
</script>

<template>
  <section class="explorer-tree" :aria-label="t('explorer.label')">
    <header class="panel-heading"><span>{{ t('explorer.title') }}</span><button class="icon-button" type="button" :title="t('explorer.refresh')" :aria-label="t('explorer.refresh')" :disabled="disabled" @click="emit('refresh')"><RefreshCw :size="15" /></button></header>
    <label class="tree-search"><Search :size="14" /><input :value="search" :placeholder="t('explorer.filter')" :aria-label="t('explorer.filter')" @input="emit('update:search', ($event.target as HTMLInputElement).value)" /></label>
    <div v-if="disabled" class="tree-empty"><FolderTree :size="24" /><p>{{ t('explorer.connectFirst') }}</p></div>
    <div v-else-if="databases.length === 0" class="tree-empty"><Database :size="24" /><p>{{ t('explorer.noDatabases') }}</p></div>
    <div v-for="database in databases" :key="database.name" class="database-branch">
      <button class="database-node" :class="{ context: contextDatabase === database.name }" type="button" :aria-expanded="database.expanded" @click="emit('toggleDatabase', database.name)" @dblclick="emit('expandDatabase', database.name)" @contextmenu.prevent="emit('menuDatabase', { database: database.name, x: $event.clientX, y: $event.clientY })"><ChevronRight :class="{ open: database.expanded }" :size="14" /><Database :size="14" /><span>{{ database.name }}</span><small v-if="database.loading">...</small></button>
      <div v-if="database.expanded" class="collection-branch">
        <button v-for="collection in database.collections.filter((name) => name.toLowerCase().includes(search.toLowerCase()))" :key="collection" class="collection-node" :class="{ selected: selectedCollection === `${database.name}.${collection}`, context: contextCollection === `${database.name}.${collection}` }" type="button" @click="emit('selectCollection', database.name, collection)" @contextmenu.prevent="emit('menuCollection', { database: database.name, collection, x: $event.clientX, y: $event.clientY })"><Leaf :size="13" /><span>{{ collection }}</span></button>
        <p v-if="!database.loading && database.collections.length === 0" class="collection-empty">{{ t('explorer.noCollections') }}</p>
      </div>
    </div>
  </section>
</template>
