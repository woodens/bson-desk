<script setup lang="ts">
import { CircleAlert, CircleCheck, Info, X } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { Toast } from '../lib/types'

defineProps<{ toasts: Toast[] }>()
const emit = defineEmits<{ dismiss: [id: number] }>()
</script>

<template>
  <TransitionGroup tag="div" name="toast" class="toast-stack" role="status" aria-live="polite">
    <article v-for="toast in toasts" :key="toast.id" class="toast" :class="`toast-${toast.kind}`">
      <CircleAlert v-if="toast.kind === 'error'" :size="15" />
      <CircleCheck v-else-if="toast.kind === 'success'" :size="15" />
      <Info v-else :size="15" />
      <p>{{ toast.message }}</p>
      <button type="button" :aria-label="t('toast.dismiss', { message: toast.message })" @click="emit('dismiss', toast.id)"><X :size="13" /></button>
    </article>
  </TransitionGroup>
</template>
