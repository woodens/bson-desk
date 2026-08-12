<script setup lang="ts">
import { ChevronRight, Database, FolderTree, Leaf, RefreshCw, Search } from 'lucide-vue-next'
import type { DatabaseNode } from '../lib/types'

defineProps<{ databases: DatabaseNode[]; selectedCollection: string | null; search: string; disabled: boolean }>()
const emit = defineEmits<{ 'update:search': [value: string]; toggleDatabase: [database: string]; selectCollection: [database: string, collection: string]; refresh: [] }>()
</script>

<template>
  <section class="explorer-tree" aria-label="Database explorer">
    <header class="panel-heading"><span>Explorer</span><button class="icon-button" type="button" title="Refresh explorer" aria-label="Refresh explorer" :disabled="disabled" @click="emit('refresh')"><RefreshCw :size="15" /></button></header>
    <label class="tree-search"><Search :size="14" /><input :value="search" placeholder="Filter collections" aria-label="Filter collections" @input="emit('update:search', ($event.target as HTMLInputElement).value)" /></label>
    <div v-if="disabled" class="tree-empty"><FolderTree :size="24" /><p>Connect to browse databases</p></div>
    <div v-else-if="databases.length === 0" class="tree-empty"><Database :size="24" /><p>No databases found</p></div>
    <div v-for="database in databases" :key="database.name" class="database-branch">
      <button class="database-node" type="button" :aria-expanded="database.expanded" @click="emit('toggleDatabase', database.name)"><ChevronRight :class="{ open: database.expanded }" :size="14" /><Database :size="14" /><span>{{ database.name }}</span><small v-if="database.loading">...</small></button>
      <div v-if="database.expanded" class="collection-branch">
        <button v-for="collection in database.collections.filter((name) => name.toLowerCase().includes(search.toLowerCase()))" :key="collection" class="collection-node" :class="{ selected: selectedCollection === `${database.name}.${collection}` }" type="button" @click="emit('selectCollection', database.name, collection)"><Leaf :size="13" /><span>{{ collection }}</span></button>
        <p v-if="!database.loading && database.collections.length === 0" class="collection-empty">No collections</p>
      </div>
    </div>
  </section>
</template>
