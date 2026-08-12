<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Braces, FilePlus2, History, PanelRightClose, PanelRightOpen, RefreshCw, Rows3 } from 'lucide-vue-next'
import brandMark from './assets/brand-mark.svg'
import ConfirmDeleteDialog from './components/ConfirmDeleteDialog.vue'
import ConnectionDialog from './components/ConnectionDialog.vue'
import ConnectionPanel from './components/ConnectionPanel.vue'
import DocumentEditorDialog from './components/DocumentEditorDialog.vue'
import DocumentGrid from './components/DocumentGrid.vue'
import DocumentInspector from './components/DocumentInspector.vue'
import ExplorerTree from './components/ExplorerTree.vue'
import IndexList from './components/IndexList.vue'
import QueryBar from './components/QueryBar.vue'
import QueryHistory from './components/QueryHistory.vue'
import { useCollectionWorkspace } from './composables/useCollectionWorkspace'
import { createBackend } from './lib/backend'
import { prettyExtJSON, withoutTopLevelID } from './lib/extjson'
import type { ConnectionView, DatabaseNode, QueryHistoryEntry, QueryState, SaveConnectionInput, SavedConnection, WorkspaceView } from './lib/types'

const backend = createBackend()
const workspace = useCollectionWorkspace(backend)
const connections = ref<ConnectionView[]>([])
const databasesByConnection = reactive<Record<string, DatabaseNode[]>>({})
const activeConnectionId = ref<string | null>(null)
const search = ref('')
const activeView = ref<WorkspaceView>('documents')
const statusMessage = ref('Ready')
const appError = ref('')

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
const editorBusy = ref(false)
const editorError = ref('')

const deleteDocumentOpen = ref(false)
const deleteDocumentBusy = ref(false)
const deleteDocumentError = ref('')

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
    connections.value = await Promise.all(saved.map(async (item) => ({ ...item, status: oldStatus.get(item.id) ?? (await backend.isConnected(item.id) ? 'connected' : 'idle') })))
    if (activeConnectionId.value && !connections.value.some((item) => item.id === activeConnectionId.value)) activeConnectionId.value = null
    appError.value = ''
  } catch (error) {
    appError.value = messageOf(error)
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
  statusMessage.value = `Connecting to ${connection.name}...`
  try {
    await backend.connect(id)
    connection.status = 'connected'
    activeConnectionId.value = id
    await loadDatabases(id)
    statusMessage.value = `Connected to ${connection.name}`
    return null
  } catch (error) {
    const message = messageOf(error)
    connection.status = 'error'
    statusMessage.value = `Connection failed: ${message}`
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
    if (workspace.target.value?.connectionId === id) workspace.clearSelection()
    statusMessage.value = `Disconnected from ${connection.name}`
  } catch (error) {
    statusMessage.value = `Disconnect failed: ${messageOf(error)}`
  }
}

async function loadDatabases(connectionId: string) {
  try {
    const names = await backend.listDatabases(connectionId)
    const previous = new Map((databasesByConnection[connectionId] ?? []).map((item) => [item.name, item]))
    databasesByConnection[connectionId] = names.map((name) => previous.get(name) ?? { name, expanded: false, loading: false, collections: [] })
  } catch (error) {
    statusMessage.value = `Load databases failed: ${messageOf(error)}`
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
    statusMessage.value = `Load collections failed: ${messageOf(error)}`
  } finally {
    node.loading = false
  }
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
  workspace.openCollection({ connectionId: activeConnectionId.value, database, collection })
  activeView.value = 'documents'
  await runQuery()
}

function updateQuery(value: QueryState) {
  if (workspace.session.value) Object.assign(workspace.session.value, value)
}

async function runQuery() {
  await workspace.runQuery()
  if (!workspace.queryError.value && workspace.page.value) {
    statusMessage.value = `${workspace.page.value.total.toLocaleString()} matching documents in ${workspaceTitle.value}`
  }
}

async function pageTo(skip: number) {
  if (workspace.session.value) workspace.session.value.skip = skip
  await runQuery()
}

async function selectDocument(identity: string) {
  await workspace.selectDocument(identity)
  if (workspace.inspectorError.value) statusMessage.value = workspace.inspectorError.value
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
    activeConnectionId.value = saved.id
    if (connectAfter) {
      const connectError = await connectConnection(saved.id)
      if (connectError) {
        connectionError.value = connectError
        return
      }
    }
    connectionDialogOpen.value = false
    statusMessage.value = `${saved.name} saved${connectAfter ? ' and connected' : ''}`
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
    statusMessage.value = `Duplicate failed: ${messageOf(error)}`
  }
}

async function deleteConnection(profile: SavedConnection) {
  if (!window.confirm(`Delete connection profile "${profile.name}"? MongoDB data will not be changed.`)) return
  try {
    await backend.deleteConnection(profile.id)
    delete databasesByConnection[profile.id]
    if (activeConnectionId.value === profile.id) activeConnectionId.value = null
    await refreshConnections()
    statusMessage.value = `${profile.name} deleted`
  } catch (error) {
    statusMessage.value = `Delete connection failed: ${messageOf(error)}`
  }
}

function openInsert() {
  editorMode.value = 'insert'
  editorDocument.value = '{\n  \n}'
  editorIdentity.value = ''
  editorError.value = ''
  editorOpen.value = true
}

function openEdit() {
  const selected = workspace.selectedDocument.value
  if (!selected) return
  editorMode.value = 'edit'
  editorDocument.value = prettyExtJSON(selected.document)
  editorIdentity.value = selected.identity
  editorError.value = ''
  editorOpen.value = true
}

function openDuplicateDocument() {
  const selected = workspace.selectedDocument.value
  if (!selected) return
  editorMode.value = 'insert'
  editorDocument.value = withoutTopLevelID(selected.document)
  editorIdentity.value = ''
  editorError.value = ''
  editorOpen.value = true
}

async function saveDocument(source: string) {
  if (!workspace.target.value) return
  editorBusy.value = true
  editorError.value = ''
  try {
    let identity = editorIdentity.value
    if (editorMode.value === 'insert') identity = (await backend.insertDocument(workspace.target.value, source)).identity
    else await backend.replaceDocument(workspace.target.value, identity, source)
    editorOpen.value = false
    await runQuery()
    await workspace.selectDocument(identity)
    statusMessage.value = editorMode.value === 'insert' ? 'Document inserted' : 'Document updated'
  } catch (error) {
    editorError.value = messageOf(error)
  } finally {
    editorBusy.value = false
  }
}

async function confirmDeleteDocument(identity: string) {
  if (!workspace.target.value) return
  deleteDocumentBusy.value = true
  deleteDocumentError.value = ''
  try {
    await backend.deleteDocument(workspace.target.value, identity)
    deleteDocumentOpen.value = false
    workspace.clearSelection()
    await runQuery()
    statusMessage.value = 'Document deleted'
  } catch (error) {
    deleteDocumentError.value = messageOf(error)
  } finally {
    deleteDocumentBusy.value = false
  }
}

async function selectView(view: WorkspaceView) {
  activeView.value = view
  if (view === 'indexes') await loadIndexes()
  if (view === 'history') await loadHistory()
}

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
  activeView.value = 'documents'
  if (rerun) await runQuery()
}

async function clearHistory() {
  try { await backend.clearQueryHistory(); historyEntries.value = []; selectedHistoryId.value = null }
  catch (error) { historyError.value = messageOf(error) }
}

function messageOf(error: unknown) { return error instanceof Error ? error.message : String(error) }
</script>

<template>
  <div class="app-shell">
    <aside class="resource-sidebar" data-testid="explorer">
      <div class="brand-block"><img :src="brandMark" alt="" /><div><h1>BSON Desk</h1><p>MongoDB Workbench</p></div></div>
      <ConnectionPanel :connections="connections" :active-connection-id="activeConnectionId" @add="openConnectionDialog()" @select="selectConnection" @edit="openConnectionDialog" @duplicate="duplicateConnection" @connect="connectConnection" @disconnect="disconnectConnection" @delete="deleteConnection" />
      <ExplorerTree :databases="activeDatabases" :selected-collection="selectedCollectionKey" :search="search" :disabled="activeConnection?.status !== 'connected'" @update:search="search = $event" @toggle-database="toggleDatabase" @select-collection="selectCollection" @refresh="refreshExplorer" />
    </aside>

    <main class="workspace-shell" data-testid="document-workspace">
      <template v-if="workspace.target.value">
        <header class="workspace-header">
          <div><p>{{ workspace.target.value.database }}</p><h2>{{ workspace.target.value.collection }}</h2><span>{{ workspace.page.value?.total.toLocaleString() ?? '0' }} matching documents</span></div>
          <div class="workspace-actions"><button class="icon-text-button" type="button" @click="openInsert"><FilePlus2 :size="15" />Insert</button><button class="icon-button" type="button" title="Refresh documents" aria-label="Refresh documents" :disabled="workspace.queryLoading.value" @click="runQuery"><RefreshCw :size="16" /></button><button class="icon-button" type="button" :title="inspectorOpen ? 'Collapse inspector' : 'Open inspector'" :aria-label="inspectorOpen ? 'Collapse inspector' : 'Open inspector'" @click="workspace.session.value!.inspectorOpen = !inspectorOpen"><PanelRightClose v-if="inspectorOpen" :size="17" /><PanelRightOpen v-else :size="17" /></button></div>
        </header>
        <nav class="workspace-tabs" aria-label="Collection views"><button type="button" :class="{ active: activeView === 'documents' }" @click="selectView('documents')"><Rows3 :size="14" />Documents</button><button type="button" :class="{ active: activeView === 'indexes' }" @click="selectView('indexes')"><Braces :size="14" />Indexes</button><button type="button" :class="{ active: activeView === 'history' }" @click="selectView('history')"><History :size="14" />History</button></nav>

        <div v-if="activeView === 'documents'" class="document-workbench" :class="{ 'inspector-visible': inspectorOpen }">
          <section class="document-workspace-main">
            <QueryBar :model-value="queryModel" :loading="workspace.queryLoading.value" :error="workspace.queryError.value" @update:model-value="updateQuery" @run="runQuery" />
            <DocumentGrid :documents="workspace.page.value?.documents ?? []" :total="workspace.page.value?.total ?? 0" :skip="workspace.page.value?.skip ?? queryModel.skip" :limit="workspace.page.value?.limit ?? queryModel.limit" :selected-identity="workspace.session.value?.selectedIdentity ?? null" :loading="workspace.queryLoading.value" @select="selectDocument" @page="pageTo" />
          </section>
          <DocumentInspector :document="workspace.selectedDocument.value" :mode="workspace.session.value?.inspectorMode ?? 'tree'" :loading="workspace.inspectorLoading.value" :error="workspace.inspectorError.value" :open="inspectorOpen" @update:mode="workspace.session.value!.inspectorMode = $event" @close="workspace.session.value!.inspectorOpen = false" @retry="workspace.session.value?.selectedIdentity && selectDocument(workspace.session.value.selectedIdentity)" @edit="openEdit" @duplicate="openDuplicateDocument" @delete="deleteDocumentOpen = true" />
        </div>
        <IndexList v-else-if="activeView === 'indexes'" :indexes="indexes" :loading="indexesLoading" :error="indexesError" @refresh="loadIndexes" />
        <QueryHistory v-else :entries="historyEntries" :selected-id="selectedHistoryId" :loading="historyLoading" :error="historyError" @restore="restoreHistory($event, false)" @rerun="restoreHistory($event, true)" @clear="clearHistory" />
      </template>
      <section v-else class="workspace-empty"><img :src="brandMark" alt="" /><h2>Choose a collection</h2><p>Connect to MongoDB and select a collection from the explorer to browse, query, and edit documents.</p></section>
      <footer class="status-bar"><span :title="statusMessage">{{ appError || statusMessage }}</span><span>{{ activeConnection?.status === 'connected' ? activeConnection.name : 'Not connected' }}</span><span>{{ workspace.target.value ? workspaceTitle : 'No collection' }}</span></footer>
    </main>

    <ConnectionDialog :open="connectionDialogOpen" :profile="connectionProfile" :busy="connectionBusy" :testing="connectionTesting" :test-succeeded="connectionTestSucceeded" :error="connectionError" @close="connectionDialogOpen = false" @test="testConnection" @save="saveConnection($event, false)" @save-connect="saveConnection($event, true)" />
    <DocumentEditorDialog :open="editorOpen" :mode="editorMode" :identity="editorIdentity" :document="editorDocument" :busy="editorBusy" :error="editorError" @close="editorOpen = false" @save="saveDocument" />
    <ConfirmDeleteDialog :open="deleteDocumentOpen" :database="workspace.target.value?.database ?? ''" :collection="workspace.target.value?.collection ?? ''" :identity="workspace.selectedDocument.value?.identity ?? ''" :busy="deleteDocumentBusy" :error="deleteDocumentError" @cancel="deleteDocumentOpen = false" @confirm="confirmDeleteDocument" />
  </div>
</template>
