<script setup lang="ts">
import { computed } from 'vue'
import { ChevronRight, Copy, Pencil, RefreshCw, Trash2, X } from 'lucide-vue-next'
import { buildTreeRows, parseExtJSON, prettyExtJSON } from '../lib/extjson'
import type { DocumentResult, InspectorMode } from '../lib/types'

const props = defineProps<{ document: DocumentResult | null; mode: InspectorMode; loading: boolean; error: string; open: boolean }>()
const emit = defineEmits<{ 'update:mode': [mode: InspectorMode]; close: []; retry: []; edit: []; duplicate: []; delete: [] }>()
const treeRows = computed(() => props.document ? buildTreeRows(parseExtJSON(props.document.document)) : [])
const formatted = computed(() => props.document ? prettyExtJSON(props.document.document) : '')
</script>

<template>
  <aside v-if="open" class="document-inspector" aria-label="Document inspector">
    <header class="inspector-header">
      <div><p>Selected document</p><h3>Inspector</h3></div>
      <button class="icon-button" type="button" title="Collapse inspector" aria-label="Collapse inspector" @click="emit('close')"><X :size="16" /></button>
    </header>
    <div class="inspector-toolbar">
      <div class="segmented-control" aria-label="Inspector view">
        <button type="button" :class="{ active: mode === 'tree' }" @click="emit('update:mode', 'tree')">Tree</button>
        <button type="button" :class="{ active: mode === 'json' }" @click="emit('update:mode', 'json')">JSON</button>
      </div>
      <div class="inspector-actions">
        <button type="button" title="Edit document" aria-label="Edit document" :disabled="!document" data-action="edit-document" @click="emit('edit')"><Pencil :size="15" /></button>
        <button type="button" title="Duplicate document" aria-label="Duplicate document" :disabled="!document" data-action="duplicate-document" @click="emit('duplicate')"><Copy :size="15" /></button>
        <button class="danger-icon" type="button" title="Delete document" aria-label="Delete document" :disabled="!document" data-action="delete-document" @click="emit('delete')"><Trash2 :size="15" /></button>
      </div>
    </div>
    <div v-if="loading" class="inspector-state">Loading complete document...</div>
    <div v-else-if="error" class="inspector-state error-state"><p>{{ error }}</p><button type="button" @click="emit('retry')"><RefreshCw :size="14" />Retry</button></div>
    <div v-else-if="!document" class="inspector-state">Select a grid row to inspect the complete document</div>
    <div v-else-if="mode === 'tree'" class="inspector-tree" data-testid="document-tree">
      <div class="inspector-tree-header"><span>Field</span><span>Type</span><span>Value</span></div>
      <div v-for="row in treeRows" :key="row.path" class="inspector-tree-row">
        <span class="tree-field" :style="{ paddingLeft: `${12 + row.depth * 16}px` }"><ChevronRight v-if="row.type === 'object' || row.type === 'array'" :size="12" />{{ row.key }}</span>
        <span class="tree-type">{{ row.type }}</span><span class="tree-value" :title="row.value">{{ row.value }}</span>
      </div>
    </div>
    <pre v-else class="inspector-json">{{ formatted }}</pre>
  </aside>
</template>
