<script setup lang="ts">
import { computed, onMounted, reactive, ref, useTemplateRef, watch, type Ref } from 'vue'
import { Braces, FileDown, FilePlus2, FileUp, History, Moon, PanelRightClose, PanelRightOpen, RefreshCw, Rows3, Sun, Wrench, X } from 'lucide-vue-next'
import brandMark from './assets/brand-mark.svg'
import ConfirmDeleteDialog from './components/ConfirmDeleteDialog.vue'
import ConnectionDialog from './components/ConnectionDialog.vue'
import CommandPalette from './components/CommandPalette.vue'
import ConnectionPanel from './components/ConnectionPanel.vue'
import ContextMenu from './components/ContextMenu.vue'
import DatabaseToolsDialog from './components/DatabaseToolsDialog.vue'
import DocumentEditorDialog from './components/DocumentEditorDialog.vue'
import DocumentGrid from './components/DocumentGrid.vue'
import DocumentInspector from './components/DocumentInspector.vue'
import ExplorerTree from './components/ExplorerTree.vue'
import FileTransferDialog from './components/FileTransferDialog.vue'
import ScriptFileDialog from './components/ScriptFileDialog.vue'
import ToastStack from './components/ToastStack.vue'
import IndexList from './components/IndexList.vue'
import QueryBar from './components/QueryBar.vue'
import QueryHistory from './components/QueryHistory.vue'
import { useCollectionWorkspace } from './composables/useCollectionWorkspace'
import { useShortcuts } from './composables/useShortcuts'
import { useToasts } from './composables/useToasts'
import { createBackend } from './lib/backend'
import { copyText } from './lib/clipboard'
import { readStoredNumber, writeStoredNumber } from './lib/preferences'
import { LOCALES, LOCALE_LABELS, locale, n as num, setLocale, t, type Locale } from './lib/i18n'
import type { MessageKey } from './lib/messages'
import { applyTheme, storedTheme, systemTheme, type Theme } from './lib/theme'
import { parseExtJSON, prettyExtJSON, withoutTopLevelID } from './lib/extjson'
import type { CollectionTarget, Command, ConnectionView, ContextMenuItem, DatabaseNode, QueryHistoryEntry, QueryState, SaveConnectionInput, SavedConnection, WorkspaceView } from './lib/types'

const INSPECTOR_WIDTH_KEY = 'bson-desk:inspector-width'
const DEFAULT_INSPECTOR_WIDTH = 380
const SIDEBAR_WIDTH_KEY = 'bson-desk:sidebar-width'
const DEFAULT_SIDEBAR_WIDTH = 286

const backend = createBackend()
const workspace = useCollectionWorkspace(backend)
const { toasts, notify, dismiss } = useToasts()
const connections = ref<ConnectionView[]>([])
const databasesByConnection = reactive<Record<string, DatabaseNode[]>>({})
const activeConnectionId = ref<string | null>(null)
const search = ref('')
const activeView = computed<WorkspaceView>(() => workspace.session.value?.view ?? 'documents')
const statusMessage = ref<{ key: MessageKey; params?: Record<string, string | number> }>({ key: 'status.ready' })
const statusText = computed(() => t(statusMessage.value.key, statusMessage.value.params ?? {}))
const theme = ref<Theme>(storedTheme() ?? systemTheme())
const inspectorWidth = ref(readStoredNumber(INSPECTOR_WIDTH_KEY, DEFAULT_INSPECTOR_WIDTH))
const resizingInspector = ref(false)
const sidebarWidth = ref(readStoredNumber(SIDEBAR_WIDTH_KEY, DEFAULT_SIDEBAR_WIDTH))
const resizingSidebar = ref(false)
const paletteOpen = ref(false)
const queryBar = useTemplateRef<{ focus: () => void }>('queryBar')
const modifierLabel = document.documentElement.dataset.platform === 'darwin' ? '\u2318' : 'Ctrl+'

const connectionDialogOpen = ref(false)
const connectionProfile = ref<SavedConnection | null>(null)
const connectionBusy = ref(false)
const connectionTesting = ref(false)
const connectionTestSucceeded = ref(false)
const connectionError = ref('')

const editorOpen = ref(false)
const editorMode = ref<'insert' | 'edit'>('insert')
const editorDocument = ref('{}')
const editorIdentity = ref('')
const editorTarget = ref<CollectionTarget | null>(null)
const editorBusy = ref(false)
const editorError = ref('')

const deleteTarget = ref<{ collection: CollectionTarget; identity: string } | null>(null)
const deleteDocumentBusy = ref(false)
const deleteDocumentError = ref('')
const nativeApp = (window as Window & { go?: { main?: { App?: { PreviewImportFile?: unknown; PreviewScriptFile?: unknown } } } }).go?.main?.App
const nativeFileTransfers = Boolean(nativeApp?.PreviewImportFile)
const nativeOperations = Boolean(nativeApp?.PreviewScriptFile)
const transferDialog = ref<{ mode: 'import' | 'export'; target: CollectionTarget; query: QueryState; identity: string | null } | null>(null)
const scriptModes = ['script-run', 'script-dump'] as const
const databaseTools = ['mongodump', 'mongorestore', 'mongoimport', 'mongoexport'] as const
type ScriptMode = typeof scriptModes[number]
type DatabaseTool = typeof databaseTools[number]
type Operation = ScriptMode | DatabaseTool
const operationDialog = ref<{ action: Operation; target: CollectionTarget } | null>(null)
const scriptDialog = computed(() => {
  const current = operationDialog.value
  return current && (current.action === 'script-run' || current.action === 'script-dump') ? { mode: current.action, target: current.target } : null
})
const toolsDialog = computed(() => {
  const current = operationDialog.value
  return current && !scriptDialog.value ? { tool: current.action, target: current.target } : null
})

function operationItem(action: Operation): ContextMenuItem {
  return { action, label: action === 'script-run' ? t('tools.scriptRun') : action === 'script-dump' ? t('tools.scriptDump') : action }
}

type MenuState =
  | { kind: 'grid'; x: number; y: number; identity: string; column: string; value: string }
  | { kind: 'collection'; x: number; y: number; connectionId: string; database: string; collection: string }
  | { kind: 'database'; x: number; y: number; connectionId: string; database: string }
  | { kind: 'tab'; x: number; y: number; tab: CollectionTarget }
  | { kind: 'tools'; x: number; y: number; target: CollectionTarget }

const menu = ref<MenuState | null>(null)
const menuItems = computed<ContextMenuItem[]>(() => {
  const active = menu.value
  if (!active) return []
  if (active.kind === 'tools') return [...scriptModes, ...databaseTools].map(operationItem)
  if (active.kind === 'grid') return [
    { label: t('menu.copyValue'), action: 'copy-value' },
    { label: t('menu.copyDocument'), action: 'copy-document' },
    { label: t('inspector.editDocument'), action: 'edit' },
    { label: t('inspector.duplicateDocument'), action: 'duplicate' },
    { label: t('inspector.deleteDocument'), action: 'delete', danger: true },
  ]
  if (active.kind === 'collection') return [
    { label: t('menu.open'), action: 'open' },
    { label: t('menu.showIndexes'), action: 'indexes' },
    { label: t('menu.copyName'), action: 'copy-name' },
    ...(nativeOperations ? (['script-dump', 'mongoimport', 'mongoexport', 'mongodump'] as const).map(operationItem) : []),
  ]
  if (active.kind === 'database') return [
    { label: t('menu.refreshCollections'), action: 'refresh' },
    { label: t('menu.copyName'), action: 'copy-name' },
    ...(nativeOperations ? (['script-run', 'mongodump', 'mongorestore', 'mongoimport'] as const).map(operationItem) : []),
  ]
  const only = workspace.tabs.value.length < 2
  return [
    { label: t('menu.closeTab'), action: 'close' },
    { label: t('menu.closeOthers'), action: 'close-others', disabled: only },
    { label: t('menu.closeAll'), action: 'close-all' },
    { label: t('menu.copyName'), action: 'copy-name' },
  ]
})

const indexes = ref<Awaited<ReturnType<typeof backend.listIndexes>>>([])
const indexesLoading = ref(false)
const indexesError = ref('')
const historyEntries = ref<QueryHistoryEntry[]>([])
const historyLoading = ref(false)
const historyError = ref('')
const selectedHistoryId = ref<string | null>(null)

const activeConnection = computed(() => connections.value.find((item) => item.id === activeConnectionId.value) ?? null)
const activeDatabases = computed(() => activeConnectionId.value ? databasesByConnection[activeConnectionId.value] ?? [] : [])
const selectedCollectionKey = computed(() => workspace.target.value ? `${workspace.target.value.database}.${workspace.target.value.collection}` : null)
const workspaceTitle = computed(() => workspace.target.value ? `${workspace.target.value.database}.${workspace.target.value.collection}` : 'No collection selected')
const queryModel = computed<QueryState>(() => workspace.session.value ?? { filter: '{}', sort: '{}', projection: '{}', skip: 0, limit: 100 })
const inspectorOpen = computed(() => Boolean(workspace.session.value?.inspectorOpen))

onMounted(async () => {
  await refreshConnections()
  const first = connections.value[0]
  if (first) {
    activeConnectionId.value = first.id
    if (first.status === 'connected') await loadDatabases(first.id)
  }
})

async function refreshConnections() {
  try {
    const saved = await backend.listConnections()
    const oldStatus = new Map(connections.value.map((item) => [item.id, item.status]))
    connections.value = await Promise.all(saved.map(async (item) => {
      const previous = oldStatus.get(item.id)
      if (previous === 'connecting') return { ...item, status: previous }
      const connected = await backend.isConnected(item.id)
      return { ...item, status: connected ? 'connected' : previous === 'error' ? 'error' : 'idle' }
    }))
    if (activeConnectionId.value && !connections.value.some((item) => item.id === activeConnectionId.value)) activeConnectionId.value = null
  } catch (error) {
    notify(messageOf(error), 'error')
  }
}

function selectConnection(id: string) {
  activeConnectionId.value = id
  const item = connections.value.find((connection) => connection.id === id)
  if (item?.status === 'connected' && !databasesByConnection[id]) void loadDatabases(id)
}

async function connectConnection(id: string): Promise<string | null> {
  const connection = connections.value.find((item) => item.id === id)
  if (!connection) return 'The saved connection could not be loaded'
  if (connection.status === 'connecting') return 'The connection is already in progress'
  connection.status = 'connecting'
  statusMessage.value = { key: 'status.connecting', params: { name: connection.name } }
  try {
    await backend.connect(id)
    connection.status = 'connected'
    activeConnectionId.value = id
    await loadDatabases(id)
    statusMessage.value = { key: 'status.ready' }
    notify(t('toast.connected', { name: connection.name }), 'success')
    return null
  } catch (error) {
    const message = messageOf(error)
    connection.status = 'error'
    statusMessage.value = { key: 'status.ready' }
    notify(t('toast.connectionFailed', { message }), 'error')
    return message
  }
}

async function disconnectConnection(id: string) {
  const connection = connections.value.find((item) => item.id === id)
  if (!connection) return
  try {
    await backend.disconnect(id)
    connection.status = 'idle'
    delete databasesByConnection[id]
    workspace.closeConnection(id)
    notify(t('toast.disconnected', { name: connection.name }))
  } catch (error) {
    notify(t('toast.disconnectFailed', { message: messageOf(error) }), 'error')
  }
}

async function loadDatabases(connectionId: string) {
  try {
    const names = await backend.listDatabases(connectionId)
    const previous = new Map((databasesByConnection[connectionId] ?? []).map((item) => [item.name, item]))
    databasesByConnection[connectionId] = names.map((name) => previous.get(name) ?? { name, expanded: false, loading: false, collections: [] })
  } catch (error) {
    notify(t('toast.loadDatabasesFailed', { message: messageOf(error) }), 'error')
  }
}

async function toggleDatabase(database: string) {
  if (!activeConnectionId.value) return
  const node = activeDatabases.value.find((item) => item.name === database)
  if (!node) return
  node.expanded = !node.expanded
  if (!node.expanded || node.collections.length > 0) return
  node.loading = true
  try {
    node.collections = await backend.listCollections(activeConnectionId.value, database)
  } catch (error) {
    notify(t('toast.loadCollectionsFailed', { message: messageOf(error) }), 'error')
  } finally {
    node.loading = false
  }
}

async function expandDatabase(database: string) {
  const node = activeDatabases.value.find((item) => item.name === database)
  if (!node || node.expanded) return
  await toggleDatabase(database)
}

async function refreshExplorer() {
  if (!activeConnectionId.value) return
  const expanded = new Set(activeDatabases.value.filter((item) => item.expanded).map((item) => item.name))
  await loadDatabases(activeConnectionId.value)
  for (const database of expanded) {
    const node = activeDatabases.value.find((item) => item.name === database)
    if (node) {
      node.expanded = false
      await toggleDatabase(database)
    }
  }
}

async function selectCollection(database: string, collection: string) {
  if (!activeConnectionId.value) return
  await activateTab({ connectionId: activeConnectionId.value, database, collection })
}

async function activateTab(tab: CollectionTarget) {
  workspace.openCollection(tab)
  if (!workspace.page.value) {
    await runQuery()
    return
  }
  statusMessage.value = { key: 'status.matchingIn', params: { count: num(workspace.page.value.total), target: workspaceTitle.value } }
}

function sameTarget(one: CollectionTarget | null | undefined, other: CollectionTarget) {
  return Boolean(one && one.connectionId === other.connectionId && one.database === other.database && one.collection === other.collection)
}

function isActiveTab(tab: CollectionTarget) {
  return sameTarget(workspace.target.value, tab)
}

function updateQuery(value: QueryState) {
  if (workspace.session.value) Object.assign(workspace.session.value, value)
}

async function runQuery() {
  await workspace.runQuery()
  if (!workspace.queryError.value && workspace.page.value) {
    statusMessage.value = { key: 'status.matchingIn', params: { count: num(workspace.page.value.total), target: workspaceTitle.value } }
  }
}

async function pageTo(skip: number) {
  if (workspace.session.value) workspace.session.value.skip = skip
  await runQuery()
}

async function selectDocument(identity: string) {
  await workspace.selectDocument(identity)
  if (workspace.inspectorError.value) notify(workspace.inspectorError.value, 'error')
}

function openFileTransfer(mode: 'import' | 'export') {
  const target = workspace.target.value
  if (!nativeFileTransfers || !target) return
  transferDialog.value = { mode, target: { ...target }, query: { ...queryModel.value }, identity: workspace.session.value?.selectedIdentity ?? null }
}

function openTools(event: MouseEvent) {
  const target = workspace.target.value
  if (!target) return
  const bounds = (event.currentTarget as HTMLButtonElement).getBoundingClientRect()
  menu.value = { kind: 'tools', target: { ...target }, x: bounds.right - 192, y: bounds.bottom + 4 }
}

function openOperation(action: string, target: CollectionTarget) {
  const operation = [...scriptModes, ...databaseTools].find((item) => item === action)
  if (!nativeOperations || !operation) return false
  operationDialog.value = { action: operation, target: { ...target } }
  return true
}

async function refreshImport(target: CollectionTarget) {
  const node = databasesByConnection[target.connectionId]?.find((item) => item.name === target.database)
  if (node) {
    try { node.collections = await backend.listCollections(target.connectionId, target.database) }
    catch (error) { notify(t('toast.loadCollectionsFailed', { message: messageOf(error) }), 'error') }
  }
  const current = workspace.target.value
  if (current?.connectionId === target.connectionId && current.database === target.database &&
    (!target.collection || current.collection === target.collection)) {
    if (activeView.value === 'indexes') await loadIndexes()
    if (activeView.value === 'documents') await runQuery()
  }
}

async function copyToClipboard(value: string, done: string) {
  if (await copyText(value)) notify(done, 'success')
  else notify(t('toast.copyFailed'), 'error')
}

async function runMenu(action: string) {
  const active = menu.value
  menu.value = null
  if (!active) return
  if (active.kind === 'tools') return void openOperation(action, active.target)
  if (active.kind === 'grid') return runGridMenu(active, action)
  if ((active.kind === 'database' || active.kind === 'collection') &&
    openOperation(action, {
      connectionId: active.connectionId, database: active.database,
      collection: active.kind === 'collection' ? active.collection : '',
    })) return
  if (active.kind === 'database') {
    if (action === 'refresh') await refreshImport({ connectionId: active.connectionId, database: active.database, collection: '' })
    else await copyToClipboard(active.database, t('toast.copied', { what: active.database }))
    return
  }
  if (active.kind === 'collection') {
    const name = `${active.database}.${active.collection}`
    if (action === 'copy-name') return copyToClipboard(name, t('toast.copied', { what: name }))
    await activateTab({ connectionId: active.connectionId, database: active.database, collection: active.collection })
    if (action === 'indexes') workspace.setView('indexes')
    return
  }
  if (action === 'close') workspace.closeCollection(active.tab)
  else if (action === 'close-others') workspace.closeOtherCollections(active.tab)
  else if (action === 'close-all') workspace.closeAllCollections()
  else await copyToClipboard(`${active.tab.database}.${active.tab.collection}`, t('toast.copied', { what: `${active.tab.database}.${active.tab.collection}` }))
}

async function runGridMenu(active: Extract<MenuState, { kind: 'grid' }>, action: string) {
  if (action === 'copy-value') {
    await copyToClipboard(active.value, t('toast.copied', { what: active.column }))
    return
  }
  const row = workspace.page.value?.documents.find((item) => item.identity === active.identity)
  if (action === 'copy-document') {
    if (row) await copyToClipboard(prettyExtJSON(row.document), t('toast.documentCopied'))
    return
  }
  if (!await inspectCurrentDocument(active.identity)) return
  if (action === 'edit') openEdit()
  else if (action === 'duplicate') openDuplicateDocument()
  else if (action === 'delete') openDeleteDocument()
}

// The backend has no partial-update path, so read the document back, change the one
// field, and go through the audited replace. The read-to-write window is milliseconds,
// which is far tighter than holding the JSON dialog open.
async function commitCell(payload: { identity: string; column: string; value: unknown }) {
  const target = workspace.target.value
  if (!target) return
  try {
    const current = await backend.getDocument(target, payload.identity)
    const document = parseExtJSON(current.document)
    document[payload.column] = payload.value
    await backend.replaceDocument(target, payload.identity, JSON.stringify(document))
    await runQuery()
    await workspace.selectDocument(payload.identity)
    notify(t('toast.documentUpdated'), 'success')
  } catch (error) {
    notify(messageOf(error), 'error')
  }
}

async function openDocument(identity: string) {
  if (await inspectCurrentDocument(identity)) openEdit()
}

async function inspectCurrentDocument(identity: string) {
  const session = workspace.session.value
  if (workspace.selectedDocument.value?.identity !== identity) await selectDocument(identity)
  return session === workspace.session.value && workspace.selectedDocument.value?.identity === identity
}

function dragSplitter(event: MouseEvent, options: { width: Ref<number>; active: Ref<boolean>; key: string; minimum: number; keepFree: number; measure: (bounds: DOMRect, clientX: number) => number }) {
  const container = (event.currentTarget as HTMLElement).parentElement
  if (!container) return
  const bounds = container.getBoundingClientRect()
  options.active.value = true
  const move = (moveEvent: MouseEvent) => {
    const largest = Math.max(options.minimum, Math.round(bounds.width - options.keepFree))
    options.width.value = Math.min(Math.max(options.measure(bounds, moveEvent.clientX), options.minimum), largest)
  }
  const stop = () => {
    options.active.value = false
    writeStoredNumber(options.key, options.width.value)
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', stop)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', stop)
}

function startInspectorResize(event: MouseEvent) {
  dragSplitter(event, { width: inspectorWidth, active: resizingInspector, key: INSPECTOR_WIDTH_KEY, minimum: 280, keepFree: 320, measure: (bounds, clientX) => Math.round(bounds.right - clientX) })
}

function resetInspectorWidth() {
  inspectorWidth.value = DEFAULT_INSPECTOR_WIDTH
  writeStoredNumber(INSPECTOR_WIDTH_KEY, DEFAULT_INSPECTOR_WIDTH)
}

function startSidebarResize(event: MouseEvent) {
  dragSplitter(event, { width: sidebarWidth, active: resizingSidebar, key: SIDEBAR_WIDTH_KEY, minimum: 200, keepFree: 520, measure: (bounds, clientX) => Math.round(clientX - bounds.left) })
}

function resetSidebarWidth() {
  sidebarWidth.value = DEFAULT_SIDEBAR_WIDTH
  writeStoredNumber(SIDEBAR_WIDTH_KEY, DEFAULT_SIDEBAR_WIDTH)
}

function openConnectionDialog(profile: SavedConnection | null = null) {
  connectionProfile.value = profile
  connectionError.value = ''
  connectionTestSucceeded.value = false
  connectionDialogOpen.value = true
}

async function testConnection(input: SaveConnectionInput) {
  connectionTesting.value = true
  connectionError.value = ''
  connectionTestSucceeded.value = false
  try {
    await backend.testConnection(input)
    connectionTestSucceeded.value = true
  } catch (error) {
    connectionError.value = messageOf(error)
  } finally {
    connectionTesting.value = false
  }
}

async function saveConnection(input: SaveConnectionInput, connectAfter: boolean) {
  connectionBusy.value = true
  connectionError.value = ''
  try {
    const saved = await backend.saveConnection(input)
    await refreshConnections()
    if (connections.value.find((item) => item.id === saved.id)?.status !== 'connected') {
      delete databasesByConnection[saved.id]
      workspace.closeConnection(saved.id)
    }
    activeConnectionId.value = saved.id
    if (connectAfter) {
      const connectError = await connectConnection(saved.id)
      if (connectError) {
        connectionProfile.value = saved
        connectionError.value = connectError
        return
      }
    }
    connectionDialogOpen.value = false
    notify(connectAfter ? t('toast.savedConnected', { name: saved.name }) : t('toast.saved', { name: saved.name }), 'success')
  } catch (error) {
    connectionError.value = messageOf(error)
  } finally {
    connectionBusy.value = false
  }
}

async function duplicateConnection(id: string) {
  try {
    const duplicated = await backend.duplicateConnection(id)
    await refreshConnections()
    activeConnectionId.value = duplicated.id
    openConnectionDialog(duplicated)
  } catch (error) {
    notify(t('toast.duplicateFailed', { message: messageOf(error) }), 'error')
  }
}

async function deleteConnection(profile: SavedConnection) {
  if (!window.confirm(`Delete connection profile "${profile.name}"? MongoDB data will not be changed.`)) return
  try {
    await backend.deleteConnection(profile.id)
    workspace.closeConnection(profile.id)
    delete databasesByConnection[profile.id]
    if (activeConnectionId.value === profile.id) activeConnectionId.value = null
    await refreshConnections()
    notify(t('toast.connectionDeleted', { name: profile.name }), 'success')
  } catch (error) {
    notify(t('toast.deleteConnectionFailed', { message: messageOf(error) }), 'error')
  }
}

function openInsert() {
  editorTarget.value = workspace.target.value
  if (!editorTarget.value) return
  editorMode.value = 'insert'
  editorDocument.value = '{\n  \n}'
  editorIdentity.value = ''
  editorError.value = ''
  editorOpen.value = true
}

function openEdit() {
  const selected = workspace.selectedDocument.value
  if (!selected) return
  editorTarget.value = workspace.target.value
  editorMode.value = 'edit'
  editorDocument.value = prettyExtJSON(selected.document)
  editorIdentity.value = selected.identity
  editorError.value = ''
  editorOpen.value = true
}

function openDuplicateDocument() {
  const selected = workspace.selectedDocument.value
  if (!selected) return
  editorTarget.value = workspace.target.value
  editorMode.value = 'insert'
  editorDocument.value = withoutTopLevelID(selected.document)
  editorIdentity.value = ''
  editorError.value = ''
  editorOpen.value = true
}

async function saveDocument(source: string) {
  const target = editorTarget.value
  if (!target || !sameTarget(workspace.target.value, target) || editorBusy.value) return
  editorBusy.value = true
  editorError.value = ''
  try {
    const inserting = editorMode.value === 'insert'
    let identity = editorIdentity.value
    if (inserting) identity = (await backend.insertDocument(target, source)).identity
    else await backend.replaceDocument(target, identity, source)
    editorOpen.value = false
    if (sameTarget(workspace.target.value, target)) {
      await runQuery()
      if (sameTarget(workspace.target.value, target)) await workspace.selectDocument(identity)
    }
    notify(inserting ? t('toast.documentInserted') : t('toast.documentUpdated'), 'success')
  } catch (error) {
    editorError.value = messageOf(error)
  } finally {
    editorBusy.value = false
  }
}

function openDeleteDocument() {
  const collection = workspace.target.value
  const document = workspace.selectedDocument.value
  if (!collection || !document) return
  deleteDocumentError.value = ''
  deleteTarget.value = { collection, identity: document.identity }
}

async function confirmDeleteDocument() {
  const target = deleteTarget.value
  if (!target || !sameTarget(workspace.target.value, target.collection) || deleteDocumentBusy.value) return
  deleteDocumentBusy.value = true
  deleteDocumentError.value = ''
  try {
    await backend.deleteDocument(target.collection, target.identity)
    deleteTarget.value = null
    if (sameTarget(workspace.target.value, target.collection)) {
      if (workspace.session.value?.selectedIdentity === target.identity) workspace.clearSelection()
      await runQuery()
    }
    notify(t('toast.documentDeleted'), 'success')
  } catch (error) {
    deleteDocumentError.value = messageOf(error)
  } finally {
    deleteDocumentBusy.value = false
  }
}

function selectView(view: WorkspaceView) {
  workspace.setView(view)
}

watch([() => workspace.target.value, activeView], () => {
  if (deleteTarget.value && !sameTarget(workspace.target.value, deleteTarget.value.collection)) deleteTarget.value = null
  if (editorTarget.value && !sameTarget(workspace.target.value, editorTarget.value)) editorOpen.value = false
  if (!workspace.target.value) statusMessage.value = { key: 'status.ready' }
  if (activeView.value === 'indexes') void loadIndexes()
  else if (activeView.value === 'history') void loadHistory()
})

async function loadIndexes() {
  if (!workspace.target.value) return
  indexesLoading.value = true
  indexesError.value = ''
  try { indexes.value = await backend.listIndexes(workspace.target.value) }
  catch (error) { indexesError.value = messageOf(error) }
  finally { indexesLoading.value = false }
}

async function loadHistory() {
  historyLoading.value = true
  historyError.value = ''
  try { historyEntries.value = await backend.listQueryHistory() }
  catch (error) { historyError.value = messageOf(error) }
  finally { historyLoading.value = false }
}

async function restoreHistory(entry: QueryHistoryEntry, rerun: boolean) {
  selectedHistoryId.value = entry.id
  const connection = connections.value.find((item) => item.id === entry.connectionId)
  if (!connection) { historyError.value = 'The saved connection for this query no longer exists'; return }
  activeConnectionId.value = connection.id
  if (connection.status !== 'connected') await connectConnection(connection.id)
  if (!databasesByConnection[connection.id]) await loadDatabases(connection.id)
  const database = activeDatabases.value.find((item) => item.name === entry.database)
  if (database && database.collections.length === 0) {
    database.expanded = false
    await toggleDatabase(database.name)
  }
  workspace.openCollection({ connectionId: entry.connectionId, database: entry.database, collection: entry.collection })
  workspace.restoreQuery(entry)
  workspace.setView('documents')
  if (rerun) await runQuery()
}

async function clearHistory() {
  try { await backend.clearQueryHistory(); historyEntries.value = []; selectedHistoryId.value = null; historyError.value = '' }
  catch (error) { historyError.value = messageOf(error) }
}

const commands = computed<Command[]>(() => {
  const list: Command[] = []
  const connectionId = activeConnectionId.value
  if (connectionId) {
    for (const database of activeDatabases.value) {
      for (const collection of database.collections) {
        const name = `${database.name}.${collection}`
        list.push({ id: `go:${name}`, group: t('palette.groupGo'), label: t('palette.openCollection', { name }), run: () => void selectCollection(database.name, collection) })
      }
    }
  }
  const target = workspace.target.value
  for (const tab of workspace.tabs.value) {
    if (sameTarget(target, tab)) continue
    const name = `${tab.database}.${tab.collection}`
    list.push({ id: `tab:${name}`, group: t('palette.groupTabs'), label: t('palette.switchTab', { name }), run: () => void activateTab(tab) })
  }
  if (target) {
    list.push({ id: 'tab:close', group: t('palette.groupTabs'), label: t('menu.closeTab'), hint: `${modifierLabel}W`, run: () => workspace.closeCollection(target) })
    if (workspace.tabs.value.length > 1) list.push({ id: 'tab:others', group: t('palette.groupTabs'), label: t('menu.closeOthers'), run: () => workspace.closeOtherCollections(target) })
    list.push({ id: 'tab:all', group: t('palette.groupTabs'), label: t('menu.closeAll'), run: () => workspace.closeAllCollections() })
    list.push({ id: 'view:documents', group: t('palette.groupView'), label: t('workspace.documents'), run: () => selectView('documents') })
    list.push({ id: 'view:indexes', group: t('palette.groupView'), label: t('workspace.indexes'), run: () => selectView('indexes') })
    list.push({ id: 'view:history', group: t('palette.groupView'), label: t('workspace.history'), run: () => selectView('history') })
    list.push({ id: 'view:inspector', group: t('palette.groupView'), label: inspectorOpen.value ? t('inspector.collapse') : t('workspace.openInspector', { key: modifierLabel }), hint: `${modifierLabel}I`, run: () => workspace.session.value && (workspace.session.value.inspectorOpen = !inspectorOpen.value) })
    list.push({ id: 'action:run', group: t('palette.groupAction'), label: t('query.run'), hint: `${modifierLabel}R`, run: () => void runQuery() })
    list.push({ id: 'action:filter', group: t('palette.groupAction'), label: t('query.filter'), hint: `${modifierLabel}F`, run: () => queryBar.value?.focus() })
    list.push({ id: 'action:insert', group: t('palette.groupAction'), label: t('workspace.insert'), run: () => openInsert() })
    if (nativeOperations) for (const action of [...scriptModes, ...databaseTools]) {
      list.push({ id: action, group: t('tools.title'), label: operationItem(action).label, run: () => void openOperation(action, target) })
    }
  }
  list.push({ id: 'action:connection', group: t('palette.groupAction'), label: t('connections.new'), hint: `${modifierLabel}N`, run: () => openConnectionDialog() })
  list.push({ id: 'theme', group: t('palette.groupAppearance'), label: theme.value === 'dark' ? t('theme.toLight') : t('theme.toDark'), run: () => toggleTheme() })
  for (const code of LOCALES) {
    if (code === locale.value) continue
    list.push({ id: `locale:${code}`, group: t('palette.groupAppearance'), label: t('palette.language', { name: LOCALE_LABELS[code] }), run: () => setLocale(code) })
  }
  return list
})

// The tree loads collections lazily, so warm the unexpanded databases when the palette
// opens. Without this it could only jump to collections the user had already revealed.
async function openPalette() {
  paletteOpen.value = true
  const connectionId = activeConnectionId.value
  if (!connectionId) return
  await Promise.all(activeDatabases.value.filter((item) => item.collections.length === 0 && !item.loading).map(async (item) => {
    item.loading = true
    try {
      item.collections = await backend.listCollections(connectionId, item.name)
    } catch {
      // leave it empty; expanding the node in the tree will surface the error
    } finally {
      item.loading = false
    }
  }))
}

function closeTopmostLayer() {
  if (transferDialog.value || operationDialog.value) return
  if (paletteOpen.value) return void (paletteOpen.value = false)
  if (menu.value) return void (menu.value = null)
  if (deleteTarget.value && !deleteDocumentBusy.value) return void (deleteTarget.value = null)
  if (editorOpen.value && !editorBusy.value) return void (editorOpen.value = false)
  if (connectionDialogOpen.value && !connectionBusy.value) connectionDialogOpen.value = false
}

useShortcuts({
  palette: () => void openPalette(),
  run: () => void runQuery(),
  focusFilter: () => queryBar.value?.focus(),
  newConnection: () => openConnectionDialog(),
  closeTab: () => workspace.target.value && workspace.closeCollection(workspace.target.value),
  toggleInspector: () => workspace.session.value && (workspace.session.value.inspectorOpen = !inspectorOpen.value),
  escape: closeTopmostLayer,
}, () => Boolean(transferDialog.value || operationDialog.value || deleteTarget.value || editorOpen.value || connectionDialogOpen.value))

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  applyTheme(theme.value)
}

function messageOf(error: unknown) { return error instanceof Error ? error.message : String(error) }
</script>

<template>
  <div class="app-shell" :style="{ '--sidebar-width': `${sidebarWidth}px` }">
    <aside class="resource-sidebar" data-testid="explorer">
      <div class="brand-block"><img :src="brandMark" alt="" /><div><h1>BSON Desk</h1><p>MongoDB Workbench</p></div></div>
      <ConnectionPanel :connections="connections" :active-connection-id="activeConnectionId" @add="openConnectionDialog()" @select="selectConnection" @edit="openConnectionDialog" @duplicate="duplicateConnection" @connect="connectConnection" @disconnect="disconnectConnection" @delete="deleteConnection" />
      <ExplorerTree :databases="activeDatabases" :selected-collection="selectedCollectionKey" :context-collection="menu?.kind === 'collection' && menu.connectionId === activeConnectionId ? `${menu.database}.${menu.collection}` : null" :context-database="menu?.kind === 'database' && menu.connectionId === activeConnectionId ? menu.database : null" :search="search" :disabled="activeConnection?.status !== 'connected'" @update:search="search = $event" @toggle-database="toggleDatabase" @expand-database="expandDatabase" @select-collection="selectCollection" @refresh="refreshExplorer" @menu-database="activeConnectionId && (menu = { kind: 'database', connectionId: activeConnectionId, ...$event })" @menu-collection="activeConnectionId && (menu = { kind: 'collection', connectionId: activeConnectionId, ...$event })" />
    </aside>
    <div class="sidebar-splitter" role="separator" aria-orientation="vertical" :aria-label="t('splitter.explorer')" :title="t('splitter.hint')" :data-dragging="resizingSidebar" @mousedown.prevent="startSidebarResize" @dblclick="resetSidebarWidth"></div>

    <main class="workspace-shell" data-testid="document-workspace">
      <template v-if="workspace.target.value">
        <nav class="collection-tabs" :aria-label="t('workspace.openTabs')">
          <div v-for="tab in workspace.tabs.value" :key="`${tab.connectionId}/${tab.database}/${tab.collection}`" class="collection-tab" :class="{ active: isActiveTab(tab), context: menu?.kind === 'tab' && sameTarget(menu.tab, tab) }" @contextmenu.prevent="menu = { kind: 'tab', tab, x: $event.clientX, y: $event.clientY }">
            <button class="tab-select" type="button" :title="`${tab.database}.${tab.collection}`" @click="activateTab(tab)"><span class="tab-label"><b>{{ tab.collection }}</b><small>{{ tab.database }}</small></span></button>
            <button class="tab-close" type="button" :title="t('workspace.closeTab', { name: `${tab.database}.${tab.collection}`, key: modifierLabel })" :aria-label="t('workspace.closeTab', { name: `${tab.database}.${tab.collection}`, key: modifierLabel })" @click="workspace.closeCollection(tab)"><X :size="13" /></button>
          </div>
        </nav>
        <div class="workspace-toolbar">
          <nav class="view-switcher" :aria-label="t('workspace.views')"><button type="button" :class="{ active: activeView === 'documents' }" @click="selectView('documents')"><Rows3 :size="14" />{{ t('workspace.documents') }}</button><button type="button" :class="{ active: activeView === 'indexes' }" @click="selectView('indexes')"><Braces :size="14" />{{ t('workspace.indexes') }}</button><button type="button" :class="{ active: activeView === 'history' }" @click="selectView('history')"><History :size="14" />{{ t('workspace.history') }}</button></nav>
          <div class="workspace-actions"><span class="toolbar-count">{{ t('workspace.documentCount', { count: num(workspace.page.value?.total ?? 0) }) }}</span><button class="icon-text-button" type="button" @click="openInsert"><FilePlus2 :size="15" />{{ t('workspace.insert') }}</button><template v-if="nativeFileTransfers"><button class="icon-button" type="button" :title="t('transfer.import')" :aria-label="t('transfer.import')" @click="openFileTransfer('import')"><FileUp :size="16" /></button><button class="icon-button" type="button" :title="t('transfer.export')" :aria-label="t('transfer.export')" @click="openFileTransfer('export')"><FileDown :size="16" /></button></template><button v-if="nativeOperations" class="icon-button" type="button" aria-haspopup="menu" :aria-expanded="menu?.kind === 'tools'" :title="t('tools.title')" :aria-label="t('tools.title')" @click="openTools"><Wrench :size="16" /></button><button class="icon-button" type="button" :title="t('workspace.refresh', { key: modifierLabel })" :aria-label="t('workspace.refreshLabel')" :disabled="workspace.queryLoading.value" @click="runQuery"><RefreshCw :size="16" /></button><button class="icon-button" type="button" :title="inspectorOpen ? t('workspace.collapseInspector', { key: modifierLabel }) : t('workspace.openInspector', { key: modifierLabel })" :aria-label="inspectorOpen ? t('inspector.collapse') : t('workspace.openInspector', { key: modifierLabel })" @click="workspace.session.value!.inspectorOpen = !inspectorOpen"><PanelRightClose v-if="inspectorOpen" :size="17" /><PanelRightOpen v-else :size="17" /></button></div>
        </div>

        <div v-if="activeView === 'documents'" class="document-workbench" :class="{ 'inspector-visible': inspectorOpen }" :style="{ '--inspector-width': `${inspectorWidth}px` }">
          <section class="document-workspace-main">
            <QueryBar ref="queryBar" :model-value="queryModel" :loading="workspace.queryLoading.value" :error="workspace.queryError.value" @update:model-value="updateQuery" @run="runQuery" />
            <DocumentGrid :documents="workspace.page.value?.documents ?? []" :columns="workspace.session.value?.columns ?? []" :column-widths="workspace.session.value?.columnWidths ?? {}" :sort="queryModel.sort" :total="workspace.page.value?.total ?? 0" :skip="workspace.page.value?.skip ?? queryModel.skip" :limit="workspace.page.value?.limit ?? queryModel.limit" :selected-identity="workspace.session.value?.selectedIdentity ?? null" :loading="workspace.queryLoading.value" @select="selectDocument" @open="openDocument" @commit-cell="commitCell" @page="pageTo" @sort="workspace.toggleSort" @resize="workspace.setColumnWidth" @menu="menu = { kind: 'grid', ...$event }" />
          </section>
          <div v-if="inspectorOpen" class="workbench-splitter" role="separator" aria-orientation="vertical" :aria-label="t('splitter.inspector')" :title="t('splitter.hint')" :data-dragging="resizingInspector" @mousedown.prevent="startInspectorResize" @dblclick="resetInspectorWidth"></div>
          <DocumentInspector :document="workspace.selectedDocument.value" :mode="workspace.session.value?.inspectorMode ?? 'tree'" :loading="workspace.inspectorLoading.value" :error="workspace.inspectorError.value" :open="inspectorOpen" @update:mode="workspace.session.value!.inspectorMode = $event" @close="workspace.session.value!.inspectorOpen = false" @retry="workspace.session.value?.selectedIdentity && selectDocument(workspace.session.value.selectedIdentity)" @edit="openEdit" @duplicate="openDuplicateDocument" @delete="openDeleteDocument" />
        </div>
        <IndexList v-else-if="activeView === 'indexes'" :indexes="indexes" :loading="indexesLoading" :error="indexesError" @refresh="loadIndexes" />
        <QueryHistory v-else :entries="historyEntries" :selected-id="selectedHistoryId" :loading="historyLoading" :error="historyError" @select="selectedHistoryId = $event" @restore="restoreHistory($event, false)" @rerun="restoreHistory($event, true)" @clear="clearHistory" />
      </template>
      <section v-else class="workspace-empty"><img :src="brandMark" alt="" /><h2>{{ t('workspace.emptyTitle') }}</h2><p>{{ t('workspace.emptyBody') }}</p></section>
      <footer class="status-bar"><span :title="statusText">{{ statusText }}</span><span>{{ activeConnection?.status === 'connected' ? activeConnection.name : t('status.notConnected') }}</span><span>{{ workspace.target.value ? workspaceTitle : t('status.noCollection') }}</span><select class="locale-picker" :value="locale" :title="t('locale.label')" :aria-label="t('locale.label')" @change="setLocale(($event.target as HTMLSelectElement).value as Locale)"><option v-for="code in LOCALES" :key="code" :value="code">{{ LOCALE_LABELS[code] }}</option></select><button class="theme-toggle" type="button" :title="theme === 'dark' ? t('theme.toLight') : t('theme.toDark')" :aria-label="theme === 'dark' ? t('theme.toLight') : t('theme.toDark')" @click="toggleTheme"><Sun v-if="theme === 'dark'" :size="13" /><Moon v-else :size="13" /></button></footer>
    </main>

    <ConnectionDialog :open="connectionDialogOpen" :profile="connectionProfile" :busy="connectionBusy" :testing="connectionTesting" :test-succeeded="connectionTestSucceeded" :error="connectionError" @close="connectionDialogOpen = false" @test="testConnection" @save="saveConnection($event, false)" @save-connect="saveConnection($event, true)" />
    <DocumentEditorDialog :open="editorOpen" :mode="editorMode" :identity="editorIdentity" :document="editorDocument" :busy="editorBusy" :error="editorError" @close="editorOpen = false" @save="saveDocument" />
    <FileTransferDialog v-if="transferDialog" v-bind="transferDialog" :connection-name="connections.find((item) => item.id === transferDialog?.target.connectionId)?.name ?? ''" @close="transferDialog = null" @imported="refreshImport" />
    <ScriptFileDialog v-if="scriptDialog" v-bind="scriptDialog" :connection-name="connections.find((item) => item.id === scriptDialog?.target.connectionId)?.name ?? ''" @close="operationDialog = null" @changed="refreshImport" />
    <DatabaseToolsDialog v-else-if="toolsDialog" v-bind="toolsDialog" :connection-name="connections.find((item) => item.id === toolsDialog?.target.connectionId)?.name ?? ''" @close="operationDialog = null" @changed="refreshImport" />
    <CommandPalette :open="paletteOpen" :commands="commands" @run="$event.run()" @close="paletteOpen = false" />
    <ToastStack :toasts="toasts" @dismiss="dismiss" />
    <ContextMenu v-if="menu" :x="menu.x" :y="menu.y" :items="menuItems" @select="runMenu" @close="menu = null" />
    <ConfirmDeleteDialog :open="Boolean(deleteTarget)" :database="deleteTarget?.collection.database ?? ''" :collection="deleteTarget?.collection.collection ?? ''" :identity="deleteTarget?.identity ?? ''" :busy="deleteDocumentBusy" :error="deleteDocumentError" @cancel="deleteTarget = null" @confirm="confirmDeleteDocument" />
  </div>
</template>
