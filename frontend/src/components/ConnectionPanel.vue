<script setup lang="ts">
import { Copy, DatabaseZap, MoreHorizontal, Pencil, Plug, PlugZap, Plus, Trash2 } from 'lucide-vue-next'
import type { ConnectionView } from '../lib/types'

defineProps<{ connections: ConnectionView[]; activeConnectionId: string | null }>()
const emit = defineEmits<{ add: []; select: [id: string]; edit: [connection: ConnectionView]; duplicate: [id: string]; connect: [id: string]; disconnect: [id: string]; delete: [connection: ConnectionView] }>()
</script>

<template>
  <section class="connection-panel" aria-label="Connections">
    <header class="panel-heading"><span>Connections</span><button class="icon-button" type="button" title="New connection" aria-label="New connection" @click="emit('add')"><Plus :size="16" /></button></header>
    <div v-if="connections.length === 0" class="panel-empty"><DatabaseZap :size="28" /><p>No saved connections</p><button type="button" @click="emit('add')">Create connection</button></div>
    <div v-for="connection in connections" :key="connection.id" class="connection-entry" :class="{ active: activeConnectionId === connection.id }">
      <button class="connection-select" type="button" @click="emit('select', connection.id)">
        <span class="status-dot" :class="connection.status"></span>
        <span><b>{{ connection.name }}</b><small>{{ connection.uri.replace(/^mongodb(?:\+srv)?:\/\//, '') }}</small></span>
      </button>
      <details class="connection-menu">
        <summary title="Connection actions" aria-label="Connection actions"><MoreHorizontal :size="16" /></summary>
        <div class="menu-popover">
          <button type="button" data-action="edit" @click="emit('edit', connection)"><Pencil :size="14" />Edit</button>
          <button type="button" data-action="duplicate" @click="emit('duplicate', connection.id)"><Copy :size="14" />Duplicate</button>
          <button v-if="connection.status === 'connected'" type="button" data-action="disconnect" @click="emit('disconnect', connection.id)"><PlugZap :size="14" />Disconnect</button>
          <button v-else type="button" data-action="connect" :disabled="connection.status === 'connecting'" @click="emit('connect', connection.id)"><Plug :size="14" />Connect</button>
          <button class="danger-menu-item" type="button" data-action="delete" @click="emit('delete', connection)"><Trash2 :size="14" />Delete</button>
        </div>
      </details>
    </div>
  </section>
</template>
