<script setup lang="ts">
import { LoaderCircle, Trash2, X } from 'lucide-vue-next'
import { t } from '../lib/i18n'

defineProps<{ open: boolean; database: string; collection: string; identity: string; busy: boolean; error: string }>()
const emit = defineEmits<{ cancel: []; confirm: [identity: string] }>()
</script>

<template>
  <div v-if="open" class="modal-backdrop" @mousedown.self="!busy && emit('cancel')">
    <section class="confirm-dialog" role="alertdialog" aria-modal="true" aria-labelledby="delete-title">
      <header><div class="danger-symbol"><Trash2 :size="20" /></div><div><p class="eyebrow">{{ t('confirm.eyebrow') }}</p><h2 id="delete-title">{{ t('confirm.title') }}</h2></div><button class="icon-button" type="button" :title="t('common.close')" :aria-label="t('common.close')" :disabled="busy" @click="emit('cancel')"><X :size="18" /></button></header>
      <p>{{ t('confirm.body', { target: `${database}.${collection}` }) }}</p>
      <code class="delete-identity">{{ identity }}</code>
      <p v-if="error" class="dialog-error" role="alert">{{ error }}</p>
      <footer><button type="button" data-action="cancel" :disabled="busy" @click="emit('cancel')">{{ t('common.cancel') }}</button><button class="danger-button" type="button" data-action="confirm" :disabled="busy" @click="emit('confirm', identity)"><LoaderCircle v-if="busy" class="spin" :size="15" /><Trash2 v-else :size="15" />{{ busy ? t('confirm.deleting') : t('inspector.deleteDocument') }}</button></footer>
    </section>
  </div>
</template>
