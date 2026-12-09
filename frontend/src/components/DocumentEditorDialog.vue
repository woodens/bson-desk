<script setup lang="ts">
import { ref, watch } from 'vue'
import { LoaderCircle, Save, X } from 'lucide-vue-next'
import { t } from '../lib/i18n'

const props = defineProps<{ open: boolean; mode: 'insert' | 'edit'; identity?: string; document: string; busy: boolean; error: string }>()
const emit = defineEmits<{ close: []; save: [document: string] }>()
const source = ref('{}')
watch(() => [props.open, props.document] as const, () => { if (props.open) source.value = props.document }, { immediate: true })
</script>

<template>
  <div v-if="open" class="modal-backdrop" @mousedown.self="!busy && emit('close')">
    <form class="document-editor-dialog" role="dialog" aria-modal="true" aria-labelledby="document-editor-title" @submit.prevent="emit('save', source)">
      <header><div><p class="eyebrow">{{ t('editor.eyebrow') }}</p><h2 id="document-editor-title">{{ mode === 'insert' ? t('editor.insertTitle') : t('editor.editTitle') }}</h2></div><button class="icon-button" type="button" :title="t('common.close')" :aria-label="t('common.close')" :disabled="busy" @click="emit('close')"><X :size="18" /></button></header>
      <label v-if="mode === 'edit'" class="immutable-identity"><span>{{ t('editor.identity') }}</span><code>{{ identity }}</code></label>
      <label class="editor-field"><span>{{ t('editor.document') }}</span><textarea v-model="source" spellcheck="false" autofocus /></label>
      <p class="dialog-help">{{ t('editor.help') }}</p>
      <p v-if="error" class="dialog-error" role="alert">{{ error }}</p>
      <footer><button type="button" :disabled="busy" @click="emit('close')">{{ t('common.cancel') }}</button><button class="primary-button" type="submit" :disabled="busy"><LoaderCircle v-if="busy" class="spin" :size="15" /><Save v-else :size="15" />{{ busy ? t('editor.saving') : mode === 'insert' ? t('workspace.insert') : t('editor.saveChanges') }}</button></footer>
    </form>
  </div>
</template>
