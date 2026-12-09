import { computed, reactive, ref } from 'vue'
import { parseExtJSON } from '../lib/extjson'
import type { Backend, CollectionTarget, DocumentRow, QuerySession, QueryState, WorkspaceView } from '../lib/types'

const defaultQuery = (): QueryState => ({ filter: '{}', sort: '{}', projection: '{}', skip: 0, limit: 100 })

export function collectionKey(target: CollectionTarget) {
  return `${target.connectionId}\u0000${target.database}\u0000${target.collection}`
}

function newSession(): QuerySession {
  return { ...defaultQuery(), view: 'documents', inspectorMode: 'tree', inspectorOpen: true, selectedIdentity: null, columns: [], columnWidths: {}, page: null, document: null, queryLoading: false, queryError: '', inspectorLoading: false, inspectorError: '' }
}

function mergeColumns(previous: string[], documents: DocumentRow[]) {
  const present = new Set<string>()
  for (const row of documents) {
    try {
      for (const key of Object.keys(parseExtJSON(row.document))) present.add(key)
    } catch {
      // a row that will not parse contributes no columns
    }
  }
  const ordered = previous.filter((column) => present.has(column))
  for (const column of present) if (!ordered.includes(column)) ordered.push(column)
  const identity = ordered.indexOf('_id')
  if (identity > 0) ordered.unshift(...ordered.splice(identity, 1))
  return ordered
}

function queryStateOf(session: QuerySession): QueryState {
  return { filter: session.filter, sort: session.sort, projection: session.projection, skip: session.skip, limit: session.limit }
}

export function useCollectionWorkspace(backend: Backend) {
  const target = ref<CollectionTarget | null>(null)
  const tabs = ref<CollectionTarget[]>([])
  const sessions = reactive(new Map<string, QuerySession>())
  const requests = new Map<string, { query: number; inspector: number }>()

  const session = computed(() => target.value ? sessions.get(collectionKey(target.value)) ?? null : null)
  const page = computed(() => session.value?.page ?? null)
  const selectedDocument = computed(() => session.value?.document ?? null)
  const queryLoading = computed(() => session.value?.queryLoading ?? false)
  const queryError = computed(() => session.value?.queryError ?? '')
  const inspectorLoading = computed(() => session.value?.inspectorLoading ?? false)
  const inspectorError = computed(() => session.value?.inspectorError ?? '')

  function counters(key: string) {
    let value = requests.get(key)
    if (!value) {
      value = { query: 0, inspector: 0 }
      requests.set(key, value)
    }
    return value
  }

  function openCollection(nextTarget: CollectionTarget) {
    const key = collectionKey(nextTarget)
    if (!sessions.has(key)) {
      sessions.set(key, newSession())
      tabs.value.push({ ...nextTarget })
    }
    target.value = { ...nextTarget }
  }

  function closeCollection(closing: CollectionTarget) {
    const key = collectionKey(closing)
    const index = tabs.value.findIndex((item) => collectionKey(item) === key)
    if (index === -1) return
    tabs.value.splice(index, 1)
    sessions.delete(key)
    requests.delete(key)
    if (target.value && collectionKey(target.value) === key) {
      const next = tabs.value[index] ?? tabs.value[index - 1] ?? null
      target.value = next ? { ...next } : null
    }
  }

  function closeOtherCollections(keep: CollectionTarget) {
    const key = collectionKey(keep)
    for (const tab of [...tabs.value]) {
      if (collectionKey(tab) !== key) closeCollection(tab)
    }
  }

  function closeAllCollections() {
    for (const tab of [...tabs.value]) closeCollection(tab)
  }

  function closeConnection(connectionId: string) {
    for (const tab of [...tabs.value]) {
      if (tab.connectionId === connectionId) closeCollection(tab)
    }
  }

  function setView(view: WorkspaceView) {
    if (session.value) session.value.view = view
  }

  async function runQuery(overrides: Partial<QueryState> = {}) {
    const current = target.value
    const active = session.value
    if (!current || !active) return
    Object.assign(active, overrides)
    const key = collectionKey(current)
    const tracker = counters(key)
    const request = ++tracker.query
    active.queryLoading = true
    active.queryError = ''
    try {
      const result = await backend.findDocuments({ ...current, ...queryStateOf(active) })
      if (request !== tracker.query) return
      active.page = result
      active.columns = mergeColumns(active.columns, result.documents)
      active.skip = result.skip
      active.limit = result.limit
      if (active.selectedIdentity && !result.documents.some((row) => row.identity === active.selectedIdentity)) {
        clearSelectionOf(key)
      }
    } catch (error) {
      if (request === tracker.query) active.queryError = messageOf(error)
    } finally {
      if (request === tracker.query) active.queryLoading = false
    }
  }

  async function toggleSort(column: string) {
    const active = session.value
    if (!active) return
    let current = 0
    try {
      const parsed = JSON.parse(active.sort) as Record<string, unknown>
      if (Object.keys(parsed).length === 1 && column in parsed) current = Number(parsed[column]) < 0 ? -1 : 1
    } catch {
      current = 0
    }
    const next = current === 1 ? -1 : current === -1 ? 0 : 1
    active.sort = next === 0 ? '{}' : JSON.stringify({ [column]: next })
    active.skip = 0
    await runQuery()
  }

  function setColumnWidth(column: string, width: number) {
    if (session.value) session.value.columnWidths[column] = width
  }

  async function selectDocument(identity: string) {
    const current = target.value
    const active = session.value
    if (!current || !active) return
    active.selectedIdentity = identity
    active.document = null
    active.inspectorOpen = true
    const key = collectionKey(current)
    const tracker = counters(key)
    const request = ++tracker.inspector
    active.inspectorLoading = true
    active.inspectorError = ''
    try {
      const result = await backend.getDocument(current, identity)
      if (request === tracker.inspector) active.document = result
    } catch (error) {
      if (request === tracker.inspector) active.inspectorError = messageOf(error)
    } finally {
      if (request === tracker.inspector) active.inspectorLoading = false
    }
  }

  function clearSelectionOf(key: string) {
    const value = sessions.get(key)
    if (!value) return
    counters(key).inspector += 1
    value.selectedIdentity = null
    value.document = null
    value.inspectorError = ''
    value.inspectorLoading = false
  }

  function clearSelection() {
    if (target.value) clearSelectionOf(collectionKey(target.value))
  }

  function restoreQuery(entry: QueryState) {
    if (!session.value) return
    session.value.filter = entry.filter
    session.value.sort = entry.sort
    session.value.projection = entry.projection
    session.value.skip = entry.skip
    session.value.limit = entry.limit
  }

  return { target, tabs, session, page, queryLoading, queryError, selectedDocument, inspectorLoading, inspectorError, openCollection, closeCollection, closeOtherCollections, closeAllCollections, closeConnection, setView, toggleSort, setColumnWidth, runQuery, selectDocument, clearSelection, restoreQuery }
}

function messageOf(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}
