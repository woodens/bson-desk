<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp } from 'lucide-vue-next'
import { coerceLike, formatCell, inlineEditable, parseExtJSON, valueType } from '../lib/extjson'
import { n, t } from '../lib/i18n'
import type { DocumentRow } from '../lib/types'

const DEFAULT_WIDTH = 180
const MINIMUM_WIDTH = 60

const props = defineProps<{ documents: DocumentRow[]; columns: string[]; columnWidths: Record<string, number>; sort: string; total: number; skip: number; limit: number; selectedIdentity: string | null; loading: boolean }>()
const emit = defineEmits<{ select: [identity: string]; open: [identity: string]; commitCell: [payload: { identity: string; column: string; value: unknown }]; page: [skip: number]; sort: [column: string]; resize: [column: string, width: number]; menu: [payload: { identity: string; column: string; value: string; x: number; y: number }] }>()

const scrolledSideways = ref(false)
const editing = ref<{ identity: string; column: string; draft: string; invalid: string } | null>(null)

function isEditing(identity: string, column: string) {
  return editing.value?.identity === identity && editing.value.column === column
}

// Double-click edits what you clicked. _id is locked, and objects and arrays are too
// awkward to type into a one-line field, so those fall back to the full JSON editor.
async function beginEdit(identity: string, column: string, value: unknown, event: MouseEvent) {
  if (column === '_id' || !inlineEditable(value)) {
    emit('open', identity)
    return
  }
  emit('select', identity)
  editing.value = { identity, column, draft: formatCell(value), invalid: '' }
  const cell = event.currentTarget as HTMLElement
  await nextTick()
  const input = cell.querySelector('input')
  input?.focus()
  input?.select()
}

function commitEdit(fromKeyboard: boolean) {
  const active = editing.value
  if (!active) return
  const source = parsedRows.value.find((item) => item.row.identity === active.identity)
  const original = source?.value[active.column]
  const coerced = coerceLike(original, active.draft)
  if (!coerced.ok) {
    // Enter asks to save, so explain the problem; clicking away just abandons the edit.
    if (!fromKeyboard) editing.value = null
    else active.invalid = coerced.expected === 'number' ? t('grid.expectNumber') : t('grid.expectBoolean')
    return
  }
  editing.value = null
  if (formatCell(original) === active.draft) return
  emit('commitCell', { identity: active.identity, column: active.column, value: coerced.value })
}
const parsedRows = computed(() => props.documents.map((row) => ({ row, value: parseExtJSON(row.document) })))
const activeSort = computed(() => {
  try {
    const parsed = JSON.parse(props.sort) as Record<string, unknown>
    const keys = Object.keys(parsed)
    if (keys.length !== 1) return null
    return { column: keys[0], descending: Number(parsed[keys[0]]) < 0 }
  } catch {
    return null
  }
})
const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.limit)))
const currentPage = computed(() => Math.min(pageCount.value, Math.floor(props.skip / props.limit) + 1))
const canNext = computed(() => props.skip + props.documents.length < props.total)

function widthOf(column: string) {
  return `${props.columnWidths[column] ?? DEFAULT_WIDTH}px`
}

function startResize(column: string, event: MouseEvent) {
  const startX = event.clientX
  const startWidth = props.columnWidths[column] ?? DEFAULT_WIDTH
  const move = (moveEvent: MouseEvent) => emit('resize', column, Math.max(MINIMUM_WIDTH, Math.round(startWidth + moveEvent.clientX - startX)))
  const stop = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', stop)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', stop)
}

function openMenu(identity: string, column: string, value: unknown, event: MouseEvent) {
  emit('select', identity)
  emit('menu', { identity, column, value: formatCell(value), x: event.clientX, y: event.clientY })
}
</script>

<template>
  <section class="grid-region" :aria-label="t('grid.label')">
    <div v-if="documents.length === 0 && !loading" class="grid-empty">{{ t('grid.empty') }}</div>
    <div v-else class="data-grid-wrap" :class="{ 'scrolled-sideways': scrolledSideways }" @scroll.passive="scrolledSideways = ($event.target as HTMLElement).scrollLeft > 0">
      <table class="data-grid">
        <colgroup>
          <col style="width: 44px" />
          <col v-for="column in columns" :key="column" :style="{ width: widthOf(column) }" />
        </colgroup>
        <thead>
          <tr>
            <th class="row-number">#</th>
            <th v-for="column in columns" :key="column" :aria-sort="activeSort?.column === column ? (activeSort.descending ? 'descending' : 'ascending') : 'none'">
              <button class="column-sort" type="button" :title="t('grid.sortBy', { column })" @click="emit('sort', column)">
                <span>{{ column }}</span>
                <ChevronUp v-if="activeSort?.column === column && !activeSort.descending" :size="12" />
                <ChevronDown v-else-if="activeSort?.column === column" :size="12" />
              </button>
              <span class="column-resizer" role="separator" :aria-label="t('grid.resize', { column })" @mousedown.prevent.stop="startResize(column, $event)" @click.stop></span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, index) in parsedRows" :key="item.row.identity" :class="{ selected: item.row.identity === selectedIdentity }" @click="emit('select', item.row.identity)">
            <td class="row-number">{{ skip + index + 1 }}</td>
            <td v-for="column in columns" :key="column" :class="[`cell-${valueType(item.value[column])}`, { 'cell-editing': isEditing(item.row.identity, column) }]" :title="isEditing(item.row.identity, column) ? '' : `${formatCell(item.value[column])}\n${t('grid.editHint')}`" @dblclick="beginEdit(item.row.identity, column, item.value[column], $event)" @contextmenu.prevent="openMenu(item.row.identity, column, item.value[column], $event)"><input v-if="editing && isEditing(item.row.identity, column)" v-model="editing.draft" class="cell-input" :class="{ invalid: editing.invalid }" :title="editing.invalid" spellcheck="false" @click.stop @keydown.enter.prevent="commitEdit(true)" @keydown.esc.prevent="editing = null" @blur="commitEdit(false)" /><template v-else>{{ formatCell(item.value[column]) }}</template></td>
          </tr>
        </tbody>
      </table>
    </div>
    <footer class="grid-pagination">
      <span>{{ t('grid.matching', { count: n(total) }) }}</span>
      <div class="page-controls">
        <button type="button" data-action="previous" :title="t('grid.previous')" :aria-label="t('grid.previous')" :disabled="skip === 0 || loading" @click="emit('page', Math.max(0, skip - limit))"><ChevronLeft :size="16" /></button>
        <span>{{ currentPage }} / {{ pageCount }}</span>
        <button type="button" data-action="next" :title="t('grid.next')" :aria-label="t('grid.next')" :disabled="!canNext || loading" @click="emit('page', skip + limit)"><ChevronRight :size="16" /></button>
      </div>
    </footer>
  </section>
</template>
