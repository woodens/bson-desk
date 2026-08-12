<script setup lang="ts">
import { LoaderCircle, Trash2, X } from 'lucide-vue-next'

defineProps<{ open: boolean; database: string; collection: string; identity: string; busy: boolean; error: string }>()
const emit = defineEmits<{ cancel: []; confirm: [identity: string] }>()
</script>

<template>
  <div v-if="open" class="modal-backdrop" @mousedown.self="!busy && emit('cancel')">
    <section class="confirm-dialog" role="alertdialog" aria-modal="true" aria-labelledby="delete-title">
      <header><div class="danger-symbol"><Trash2 :size="20" /></div><div><p class="eyebrow">Permanent action</p><h2 id="delete-title">Delete one document?</h2></div><button class="icon-button" type="button" title="Close" aria-label="Close" :disabled="busy" @click="emit('cancel')"><X :size="18" /></button></header>
      <p>This removes exactly one document from <b>{{ database }}.{{ collection }}</b>.</p>
      <code class="delete-identity">{{ identity }}</code>
      <p v-if="error" class="dialog-error" role="alert">{{ error }}</p>
      <footer><button type="button" data-action="cancel" :disabled="busy" @click="emit('cancel')">Cancel</button><button class="danger-button" type="button" data-action="confirm" :disabled="busy" @click="emit('confirm', identity)"><LoaderCircle v-if="busy" class="spin" :size="15" /><Trash2 v-else :size="15" />{{ busy ? 'Deleting' : 'Delete document' }}</button></footer>
    </section>
  </div>
</template>
