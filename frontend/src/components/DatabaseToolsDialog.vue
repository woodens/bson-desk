<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue'
import { FileDown, FolderOpen, LoaderCircle, Play, X } from 'lucide-vue-next'
import { CancelFileTransfer, ExportToolFile, PreviewToolFile, RunToolFile } from '../../wailsjs/go/main/App'
import type { dbtools, main } from '../../wailsjs/go/models'
import { n, t } from '../lib/i18n'
import type { CollectionTarget } from '../lib/types'

const props = defineProps<{ tool: string; target: CollectionTarget; connectionName: string }>()
const emit = defineEmits<{ close: []; changed: [target: CollectionTarget] }>()
const tool = props.tool
const isDump = tool === 'mongodump'
const isRestore = tool === 'mongorestore'
const isImport = tool === 'mongoimport'
const readsFile = isRestore || isImport
const formats = !isDump && !isRestore
const collection = ref(props.target.collection)
const dumpScope = ref(props.target.collection ? 'collection' : 'database')
const wholeDatabase = computed(() => isDump && dumpScope.value === 'database')
const sourceDatabase = ref(props.target.database)
const format = ref('json')
const fields = ref('')
const drop = ref(false)
const options = computed<dbtools.Options>(() => ({
  tool, database: props.target.database, collection: isRestore || wholeDatabase.value ? '' : collection.value,
  sourceDatabase: isRestore ? sourceDatabase.value : '',
  format: formats ? format.value : '', fields: format.value === 'csv' && !isImport ? fields.value.trim() : '', drop: drop.value,
}))
const targetLabel = computed(() => [props.target.database, options.value.collection].filter(Boolean).join('.'))
const valid = computed(() => isRestore ? Boolean(options.value.sourceDatabase) : wholeDatabase.value || Boolean(options.value.collection && (isImport || format.value !== 'csv' || options.value.fields)))
const preview = ref<main.ToolFilePreview | null>(null)
const outcome = ref<main.ToolFileOutcome | null>(null)
const phrase = ref('')
const busy = ref(false)
const canceling = ref(false)
const error = ref('')
const dialog = useTemplateRef<HTMLFormElement>('dialog')
onMounted(() => dialog.value?.focus())
watch(options, () => { resetPreview(); outcome.value = null; error.value = '' })

function resetPreview() {
  preview.value = null
  phrase.value = ''
}

async function run(task: () => Promise<void>) {
  if (busy.value || !valid.value) return
  busy.value = true
  error.value = ''
  outcome.value = null
  try { await task() }
  catch (failure) { if (!canceling.value) error.value = failure instanceof Error ? failure.message : String(failure) }
  finally { busy.value = false; canceling.value = false }
}

function choose() {
  resetPreview()
  return run(async () => { preview.value = await PreviewToolFile(props.target.connectionId, options.value) })
}

function submit() {
  if (!readsFile) return run(async () => { outcome.value = await ExportToolFile(props.target.connectionId, options.value) })
  const approved = preview.value
  if (!approved || phrase.value !== approved.preview.phrase) return
  return run(async () => {
    resetPreview()
    try { outcome.value = await RunToolFile(approved.id, approved.preview.phrase) }
    finally { emit('changed', { ...props.target, collection: options.value.collection }) }
  })
}

async function cancel() {
  const inFlight = busy.value
  canceling.value = true
  try {
    await CancelFileTransfer()
    if (!inFlight) emit('close')
  } catch (failure) {
    error.value = failure instanceof Error ? failure.message : String(failure)
    canceling.value = false
  }
}
</script>

<template>
  <div class="modal-backdrop" @keydown.esc.stop.prevent="!busy && cancel()">
    <form ref="dialog" class="connection-dialog transfer-dialog" role="dialog" aria-modal="true" aria-labelledby="tool-title" tabindex="-1" @submit.prevent="submit">
      <header>
        <div>
          <h2 id="tool-title">{{ tool }}</h2>
          <p class="dialog-help">{{ connectionName }} / {{ targetLabel }}</p>
        </div>
        <button type="button" class="icon-button" :aria-label="t('common.close')" :disabled="busy" @click="cancel"><X :size="18" /></button>
      </header>
      <template v-if="isRestore">
        <label><span>{{ t('tools.archiveDatabase') }}</span><input v-model="sourceDatabase" :disabled="busy" spellcheck="false" required /></label>
        <label class="operation-checkbox">
          <input v-model="drop" type="checkbox" :disabled="busy" /> <span>{{ t('tools.drop') }}</span>
        </label>
        <p v-if="drop" class="dialog-error">{{ t('tools.dropWarning') }}</p>
      </template>
      <label v-if="isDump">
        <span>{{ t('tools.dumpScope') }}</span>
        <select v-model="dumpScope" :disabled="busy">
          <option value="database">{{ t('tools.wholeDatabase') }}</option>
          <option value="collection">{{ t('transfer.all') }}</option>
        </select>
      </label>
      <label v-if="!isRestore && !wholeDatabase">
        <span>{{ t(isImport ? 'transfer.collection' : 'tools.sourceCollection') }}</span>
        <input v-model="collection" name="collection" :disabled="busy" required spellcheck="false" />
      </label>
      <label v-if="formats">
        <span>{{ t('transfer.format') }}</span>
        <select v-model="format" :disabled="busy">
          <option value="json">Extended JSON Lines (.jsonl)</option>
          <option value="array">Extended JSON Array (.json)</option>
          <option value="csv">CSV (.csv)</option>
        </select>
      </label>
      <label v-if="format === 'csv' && !isImport">
        <span>{{ t('tools.csvFields') }}</span>
        <input v-model="fields" name="fields" :disabled="busy" spellcheck="false" required />
      </label>
      <button v-if="readsFile" type="button" class="icon-text-button transfer-choose" :disabled="busy || !valid" @click="choose">
        <FolderOpen :size="16" />{{ t('transfer.chooseFile') }}
      </button>
      <template v-if="preview">
        <details class="transfer-sample" open>
          <summary>{{ preview.preview.filename }} · {{ n(preview.preview.bytes) }} B</summary>
          <pre v-if="preview.preview.output">{{ preview.preview.output }}</pre>
        </details>
        <label>
          <span>{{ t('transfer.confirm', { phrase: preview.preview.phrase }) }}</span>
          <input v-model="phrase" class="mono-input" spellcheck="false" autocomplete="off" :disabled="busy" />
        </label>
      </template>
      <p v-if="error || outcome?.error" class="dialog-error" role="alert">{{ error || outcome?.error }}</p>
      <p v-if="outcome?.result.canceled" class="dialog-help" role="status">{{ t('tools.canceled') }}</p>
      <p v-else-if="outcome && !outcome.error" class="dialog-success" role="status">{{ t('tools.completed') }} · {{ outcome.filename }}</p>
      <details v-if="outcome?.result.output" class="transfer-sample" open>
        <summary>{{ t('tools.output') }}</summary><pre>{{ outcome.result.output }}</pre>
      </details>
      <footer>
        <button type="button" :disabled="canceling" @click="cancel">{{ t(busy ? 'common.cancel' : 'common.close') }}</button>
        <button type="submit" class="primary-button" :disabled="busy || !valid || (readsFile && (!preview || phrase !== preview.preview.phrase))">
          <LoaderCircle v-if="busy" :size="16" class="spin" />
          <Play v-else-if="readsFile" :size="16" />
          <FileDown v-else :size="16" />
          {{ t(readsFile ? 'tools.run' : 'common.save') }}
        </button>
      </footer>
    </form>
  </div>
</template>
