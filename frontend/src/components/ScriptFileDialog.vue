<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
import { FileDown, FolderOpen, ListEnd, LoaderCircle, Play, X } from 'lucide-vue-next'
import { ApproveScriptStep, CancelFileTransfer, DumpScriptFile, PreviewScriptFile, RunScriptFile } from '../../wailsjs/go/main/App'
import type { main } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { n, t } from '../lib/i18n'
import type { CollectionTarget } from '../lib/types'

const props = defineProps<{ mode: 'script-run' | 'script-dump'; target: CollectionTarget; connectionName: string }>()
const emit = defineEmits<{ close: []; changed: [target: CollectionTarget] }>()
const runsScript = props.mode === 'script-run'
const targetLabel = runsScript ? props.target.database : `${props.target.database}.${props.target.collection}`
const preview = ref<main.ScriptFilePreview | null>(null)
const outcome = ref<main.ScriptFileOutcome | null>(null)
const dump = ref<main.ScriptDumpOutcome | null>(null)
const scriptMode = ref('step')
const dumpMode = ref('structure')
const phrase = ref('')
const busy = ref(false)
const canceling = ref(false)
const error = ref('')
const runId = ref('')
const pending = ref<number | null>(null)
const runningOutput = ref('')
const canRun = computed(() => Boolean(preview.value?.plan.steps.length && phrase.value === preview.value.plan.phrase))
const step = computed(() => pending.value === null ? null : preview.value?.plan.steps[pending.value])
const warnings = computed(() => preview.value?.plan.steps.filter((item) => item.warnings?.length) ?? [])
const dialog = useTemplateRef<HTMLFormElement>('dialog')
let unsubscribe: (() => void) | undefined

onMounted(() => {
  dialog.value?.focus()
  if (!runsScript) return
  unsubscribe = EventsOn('script-step', (value: { id: string; index: number; output: string }) => {
    if (runId.value && value.id === runId.value && !canceling.value) {
      pending.value = value.index
      runningOutput.value += value.output ?? ''
    }
  })
})
onBeforeUnmount(() => unsubscribe?.())

async function run(task: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  outcome.value = null
  dump.value = null
  runningOutput.value = ''
  try { await task() }
  catch (failure) { if (!canceling.value) error.value = failure instanceof Error ? failure.message : String(failure) }
  finally { busy.value = false; canceling.value = false; pending.value = null; runId.value = '' }
}

function choose() {
  return run(async () => {
    preview.value = null
    phrase.value = ''
    preview.value = await PreviewScriptFile(props.target)
  })
}

function submit() {
  if (!runsScript) return run(async () => { dump.value = await DumpScriptFile(props.target, dumpMode.value === 'data') })
  const approved = preview.value
  if (!approved || !canRun.value) return
  return run(async () => {
    phrase.value = ''
    runId.value = approved.id
    try { outcome.value = await RunScriptFile(approved.id, approved.plan.phrase, scriptMode.value === 'step') }
    finally {
      preview.value = null
      emit('changed', { ...props.target, collection: '' })
    }
  })
}

async function approve() {
  if (pending.value === null || !runId.value || canceling.value) return
  const index = pending.value
  pending.value = null
  try { await ApproveScriptStep(runId.value, index) }
  catch (failure) { if (!canceling.value) error.value = failure instanceof Error ? failure.message : String(failure) }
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
    <form ref="dialog" class="connection-dialog transfer-dialog" role="dialog" aria-modal="true" aria-labelledby="script-title" tabindex="-1" @submit.prevent="submit">
      <header>
        <div><h2 id="script-title">{{ t(runsScript ? 'tools.scriptRun' : 'tools.scriptDump') }}</h2>
          <p class="dialog-help">{{ connectionName }} / {{ targetLabel }}</p>
        </div>
        <button type="button" class="icon-button" :aria-label="t('common.close')" :disabled="busy" @click="cancel"><X :size="18" /></button>
      </header>
      <template v-if="runsScript">
        <p class="dialog-help">{{ t('tools.scriptTrust') }}</p>
        <button type="button" class="icon-text-button transfer-choose" :disabled="busy" @click="choose"><FolderOpen :size="16" />{{ t('transfer.chooseFile') }}</button>
        <template v-if="preview && !runId">
          <details class="transfer-sample" open>
            <summary>{{ preview.plan.filename }} · {{ t('tools.steps', { count: n(preview.plan.steps.length) }) }}</summary>
            <pre>{{ preview.plan.source }}</pre>
          </details>
          <p v-if="!preview.plan.steps.length" class="dialog-help">{{ t('tools.emptyScript') }}</p>
          <details v-if="warnings.length" class="transfer-sample" open>
            <summary class="operation-warning">{{ t('tools.flaggedLines', { count: n(warnings.length) }) }}</summary>
            <pre>{{ warnings.map((item) => t('tools.lineCalls', { line: n(item.line), calls: item.warnings.join(', ') })).join('\n') }}</pre>
          </details>
          <template v-if="preview.plan.steps.length">
            <label>
              <span>{{ t('tools.mode') }}</span>
              <select v-model="scriptMode" :disabled="busy">
                <option value="step">{{ t('tools.step') }}</option>
                <option value="continuous">{{ t('tools.continuous') }}</option>
              </select>
            </label>
            <label><span>{{ t('transfer.confirm', { phrase: preview.plan.phrase }) }}</span>
              <input v-model="phrase" class="mono-input" spellcheck="false" autocomplete="off" :disabled="busy" />
            </label>
          </template>
        </template>
        <details v-if="step" class="transfer-sample" open>
          <summary>{{ t('tools.waitingStep', { step: n((pending ?? 0) + 1), line: n(step.line) }) }}</summary>
          <pre>{{ step.source }}</pre>
        </details>
      </template>
      <label v-else>
        <span>{{ t('tools.contents') }}</span>
        <select v-model="dumpMode" :disabled="busy">
          <option value="structure">{{ t('tools.structure') }}</option>
          <option value="data">{{ t('tools.structureData') }}</option>
        </select>
      </label>
      <p v-if="error || outcome?.error" class="dialog-error" role="alert">{{ error || outcome?.error }}</p>
      <p v-if="dump?.canceled || outcome?.result.canceled" class="dialog-help" role="status">{{ t('tools.canceled') }}</p>
      <p v-else-if="dump" class="dialog-success" role="status">
        {{ dump.filename }} · {{ t('transfer.rows', { count: n(dump.documents) }) }} · {{ t('tools.indexCount', { count: n(dump.indexes) }) }}
      </p>
      <p v-else-if="outcome && !outcome.error" class="dialog-success" role="status">
        {{ t('tools.completed') }} · {{ t('tools.steps', { count: n(outcome.result.stepsCompleted) }) }}
      </p>
      <details v-if="outcome?.result.output || runningOutput" class="transfer-sample" open>
        <summary>{{ t('tools.output') }}</summary><pre>{{ outcome?.result.output || runningOutput }}</pre>
      </details>
      <footer>
        <button type="button" :disabled="canceling" @click="cancel">{{ t(busy ? 'common.cancel' : 'common.close') }}</button>
        <button v-if="step" type="button" class="primary-button" :disabled="canceling" data-step-approval @click="approve"><ListEnd :size="16" />{{ t('tools.approveStep') }}</button>
        <button v-else type="submit" class="primary-button" :disabled="busy || (runsScript && !canRun)">
          <LoaderCircle v-if="busy" :size="16" class="spin" />
          <Play v-else-if="runsScript" :size="16" />
          <FileDown v-else :size="16" />
          {{ t(runsScript ? 'tools.run' : 'common.save') }}
        </button>
      </footer>
    </form>
  </div>
</template>
