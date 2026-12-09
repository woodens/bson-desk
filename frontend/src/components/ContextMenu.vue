<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import type { ContextMenuItem } from '../lib/types'

const props = defineProps<{ x: number; y: number; items: ContextMenuItem[] }>()
const emit = defineEmits<{ select: [action: string]; close: [] }>()

const style = computed(() => ({
  left: `${Math.max(8, Math.min(props.x, window.innerWidth - 208))}px`,
  top: `${Math.max(8, Math.min(props.y, window.innerHeight - (props.items.length * 30 + 16)))}px`,
}))

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') emit('close')
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div class="context-menu-layer" @mousedown="emit('close')" @contextmenu.prevent="emit('close')">
    <div class="context-menu" role="menu" :style="style" @mousedown.stop>
      <button v-for="item in items" :key="item.action" class="context-menu-item" :class="{ 'danger-menu-item': item.danger }" type="button" role="menuitem" :disabled="item.disabled" @click="emit('select', item.action)">{{ item.label }}</button>
    </div>
  </div>
</template>
