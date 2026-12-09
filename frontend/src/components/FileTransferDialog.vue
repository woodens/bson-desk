<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
import { FileDown, FileUp, FolderOpen, LoaderCircle, X } from 'lucide-vue-next'
import { CancelFileTransfer, ExportFile, ImportFile, PreviewImportFile } from '../../wailsjs/go/main/App'
import type { main, transfer } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { n, t } from '../lib/i18n'
import type { CollectionTarget, QueryState } from '../lib/types'

const props = defineProps<{
  mode: 'import' | 'export'
  target: CollectionTarget
  connectionName: string
  query: QueryState
  identity: string | null
}>()
const emit = defineEmits<{ close: []; imported: [target: CollectionTarget] }>()

const collectionName = ref(props.target.collection)
const target = computed(() => ({ ...props.target, collection: collectionName.value.trim() }))
const preview = ref<main.ImportFilePreview | null>(null)
const phrase = ref('')
const strategy = ref('skip')
const scope = ref('query')
const format = ref('ndjson')
const fieldMode = ref('all')
const fields = ref('')
const busy = ref(false)
const canceling = ref(false)
const error = ref('')
const progress = ref<transfer.Progress | null>(null)
const outcome = ref<main.TransferOutcome | null>(null)
const canImport = computed(() => Boolean(preview.value?.total && phrase.value === preview.value.phrase))
let unsubscribe: (() => void) | undefined
const dialog = useTemplateRef<HTMLFormElement>('dialog')

onMounted(() => {
  dialog.value?.focus()
  unsubscribe = EventsOn('file-transfer-progress', (value: transfer.Progress) => { progress.value = value })
})
onBeforeUnmount(() => unsubscribe?.())

function resetPreview() {
  preview.value = null
  phrase.value = ''
  error.value = ''
}

async function run(operation: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  canceling.value = false
  error.value = ''
  progress.value = null
  outcome.value = null
  try {
    await operation()
  } catch (failure) {
    if (!canceling.value) error.value = failure instanceof Error ? failure.message : String(failure)
  } finally {
    busy.value = false
    canceling.value = false
  }
}

function chooseImport() {
  resetPreview()
  return run(async () => {
    preview.value = await PreviewImportFile(target.value)
  })
}

function submit() {
  if (props.mode === 'import') {
    const approved = preview.value
    if (!approved || !canImport.value) return
    const destination = { ...target.value }
    return run(async () => {
      resetPreview()
      const result = await ImportFile(approved.id, approved.phrase, { strategy: strategy.value })
      outcome.value = result
      if (result.progress.inserted || result.progress.replaced || result.progress.unknown) emit('imported', destination)
    })
  }
  return run(async () => {
    const names = fields.value.split('\n').map((field) => field.trim()).filter(Boolean)
    outcome.value = await ExportFile(target.value, {
      scope: scope.value, format: format.value,
      filter: props.query.filter, sort: props.query.sort, projection: props.query.projection,
      identities: props.identity ? [props.identity] : [],
      allowFields: fieldMode.value === 'allow' ? names : [],
      denyFields: fieldMode.value === 'deny' ? names : [],
    })
  })
}

async function cancel() {
  const inFlight = busy.value
  if (inFlight) canceling.value = true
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
    <form ref="dialog" class="connection-dialog transfer-dialog" role="dialog" aria-modal="true" aria-labelledby="transfer-title" tabindex="-1" @submit.prevent="submit">
      <header>
        <div>
          <h2 id="transfer-title">{{ t(mode === 'import' ? 'transfer.import' : 'transfer.export') }}</h2>
          <p class="dialog-help">{{ connectionName }} / {{ target.database }}.{{ target.collection }}</p>
        </div>
        <button type="button" class="icon-button" :aria-label="t('common.close')" :disabled="busy" @click="cancel"><X :size="18" /></button>
      </header>

      <template v-if="mode === 'import'">
        <label>
          <span>{{ t('transfer.collection') }}</span>
          <input v-model="collectionName" :disabled="busy" spellcheck="false" required @input="resetPreview" />
        </label>
        <button type="button" class="icon-text-button transfer-choose" :disabled="busy || !target.collection" @click="chooseImport">
          <FolderOpen :size="16" />{{ t('transfer.chooseFile') }}
        </button>
        <template v-if="preview">
          <details class="transfer-sample" open>
            <summary>{{ preview.filename }} · {{ t('transfer.rows', { count: n(preview.total) }) }}</summary>
            <pre v-if="preview.sample.length">{{ preview.sample.join('\n') }}</pre>
          </details>
          <label v-if="preview.total">
            <span>{{ t('transfer.conflict') }}</span>
            <select v-model="strategy" :disabled="busy">
              <option value="skip">{{ t('transfer.skip') }}</option>
              <option value="replace">{{ t('transfer.replace') }}</option>
              <option value="regenerate">{{ t('transfer.regenerate') }}</option>
            </select>
          </label>
          <label v-if="preview.total">
            <span>{{ t('transfer.confirm', { phrase: preview.phrase }) }}</span>
            <input v-model="phrase" class="mono-input" spellcheck="false" autocomplete="off" :disabled="busy" />
          </label>
        </template>
      </template>

      <template v-else>
        <label>
          <span>{{ t('transfer.scope') }}</span>
          <select v-model="scope" :disabled="busy">
            <option value="query">{{ t('transfer.query') }}</option>
            <option value="selected" :disabled="!identity">{{ t('transfer.selected') }}</option>
            <option value="collection">{{ t('transfer.all') }}</option>
          </select>
        </label>
        <label>
          <span>{{ t('transfer.format') }}</span>
          <select v-model="format" :disabled="busy">
            <option value="ndjson">Extended JSON Lines (.jsonl)</option>
            <option value="json-array">Extended JSON Array (.json)</option>
          </select>
        </label>
        <label>
          <span>{{ t('transfer.fields') }}</span>
          <select v-model="fieldMode" :disabled="busy">
            <option value="all">{{ t('transfer.allFields') }}</option>
            <option value="allow">{{ t('transfer.includeFields') }}</option>
            <option value="deny">{{ t('transfer.excludeFields') }}</option>
          </select>
        </label>
        <label v-if="fieldMode !== 'all'">
          <span>{{ t('transfer.fieldLines') }}</span>
          <textarea v-model="fields" :disabled="busy" rows="3" spellcheck="false" required />
        </label>
      </template>

      <div v-if="busy" class="transfer-progress" role="status">
        <span>{{ t('transfer.rows', { count: n(progress?.processed ?? 0) }) }}</span>
        <progress v-if="progress && progress.total > 0" :value="progress.processed" :max="progress.total" />
        <progress v-else />
      </div>
      <p v-if="error || outcome?.error" class="dialog-error" role="alert">{{ error || outcome?.error }}</p>
      <p v-if="outcome?.canceled" class="dialog-help" role="status">{{ t('transfer.canceled') }}</p>
      <p v-if="outcome && mode === 'import'" class="transfer-result" role="status">
        {{ t('transfer.counts', { ...outcome.progress }) }}
      </p>
      <p v-if="outcome?.committed" class="dialog-success" role="status">
        {{ outcome.filename }} · {{ t('transfer.rows', { count: n(outcome.progress.written) }) }}
      </p>

      <footer>
        <button type="button" :disabled="canceling" @click="cancel">{{ t(busy ? 'common.cancel' : 'common.close') }}</button>
        <button type="submit" class="primary-button" :disabled="busy || (mode === 'import' && !canImport)">
          <LoaderCircle v-if="busy" :size="16" class="spin" />
          <FileUp v-else-if="mode === 'import'" :size="16" />
          <FileDown v-else :size="16" />
          {{ t(mode === 'import' ? 'transfer.import' : 'transfer.export') }}
        </button>
      </footer>
    </form>
  </div>
</template>
