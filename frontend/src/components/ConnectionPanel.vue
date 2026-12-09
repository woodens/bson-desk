<script setup lang="ts">
import { Copy, DatabaseZap, MoreHorizontal, Pencil, Plug, PlugZap, Plus, Trash2 } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { ConnectionView } from '../lib/types'

defineProps<{ connections: ConnectionView[]; activeConnectionId: string | null }>()
const emit = defineEmits<{ add: []; select: [id: string]; edit: [connection: ConnectionView]; duplicate: [id: string]; connect: [id: string]; disconnect: [id: string]; delete: [connection: ConnectionView] }>()

function activate(connection: ConnectionView) {
  if (connection.status === 'connected' || connection.status === 'connecting') return
  emit('connect', connection.id)
}
</script>

<template>
  <section class="connection-panel" :aria-label="t('connections.title')">
    <header class="panel-heading"><span>{{ t('connections.title') }}</span><button class="icon-button" type="button" :title="t('connections.new')" :aria-label="t('connections.new')" @click="emit('add')"><Plus :size="16" /></button></header>
    <div v-if="connections.length === 0" class="panel-empty"><DatabaseZap :size="28" /><p>{{ t('connections.empty') }}</p><button type="button" @click="emit('add')">{{ t('connections.create') }}</button></div>
    <div v-for="connection in connections" :key="connection.id" class="connection-entry" :class="{ active: activeConnectionId === connection.id }">
      <button class="connection-select" type="button" :title="connection.status === 'connected' ? connection.name : t('connections.hint', { name: connection.name })" @click="emit('select', connection.id)" @dblclick="activate(connection)">
        <span class="status-dot" :class="connection.status"></span>
        <span><b>{{ connection.name }}</b><small>{{ connection.uri.replace(/^mongodb(?:\+srv)?:\/\//, '') }}</small></span>
      </button>
      <details class="connection-menu">
        <summary :title="t('connections.actions')" :aria-label="t('connections.actions')"><MoreHorizontal :size="16" /></summary>
        <div class="menu-popover">
          <button type="button" data-action="edit" :disabled="connection.status === 'connecting'" @click="emit('edit', connection)"><Pencil :size="14" />{{ t('common.edit') }}</button>
          <button type="button" data-action="duplicate" @click="emit('duplicate', connection.id)"><Copy :size="14" />{{ t('common.duplicate') }}</button>
          <button v-if="connection.status === 'connected'" type="button" data-action="disconnect" @click="emit('disconnect', connection.id)"><PlugZap :size="14" />{{ t('common.disconnect') }}</button>
          <button v-else type="button" data-action="connect" :disabled="connection.status === 'connecting'" @click="emit('connect', connection.id)"><Plug :size="14" />{{ t('common.connect') }}</button>
          <button class="danger-menu-item" type="button" data-action="delete" :disabled="connection.status === 'connecting'" @click="emit('delete', connection)"><Trash2 :size="14" />{{ t('common.delete') }}</button>
        </div>
      </details>
    </div>
  </section>
</template>
