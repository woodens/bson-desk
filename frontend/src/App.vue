<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import {
  Connect,
  Disconnect,
  FindDocuments,
  ListCollections,
  ListConnections,
  ListDatabases,
  SaveConnection,
} from '../wailsjs/go/main/App';
import type { connection } from '../wailsjs/go/models';
import brandMark from './assets/brand-mark.svg';

type ConnectionStatus = 'connected' | 'connecting' | 'error' | 'idle';
type TabId = 'documents' | 'query' | 'indexes' | 'history';
type ViewMode = 'grid' | 'tree' | 'json';

interface TreeRow {
  depth: number;
  key: string;
  path: string;
  type: string;
  value: string;
}

interface ConnectionItem {
  id: string;
  name: string;
  meta: string;
  status: ConnectionStatus;
}

interface DatabaseItem {
  expanded: boolean;
  loaded: boolean;
  loading: boolean;
  name: string;
}

interface CollectionItem {
  connectionId: string;
  database: string;
  documents: string[];
  history: string[];
  id: string;
  indexes: string[];
  name: string;
}

const previewConnections: ConnectionItem[] = [
  { id: 'local', name: 'Local MongoDB', meta: 'localhost', status: 'connected' },
  { id: 'atlas', name: 'Atlas Demo', meta: 'srv', status: 'idle' },
];

const previewCollections: CollectionItem[] = [
  {
    id: 'local.sample_mflix.movies',
    connectionId: 'local',
    database: 'sample_mflix',
    name: 'movies',
    documents: [
      `{
  "_id": { "$oid": "573a1390f29313caabcd42e8" },
  "title": "Back to the Future",
  "year": 1985,
  "genres": ["Adventure", "Comedy", "Sci-Fi"]
}`,
      `{
  "_id": { "$oid": "573a1394f29313caabcde9ef" },
  "title": "Spirited Away",
  "year": 2001,
  "genres": ["Animation", "Family"]
}`,
    ],
    indexes: ['_id_', 'title_text', 'year_1'],
    history: ['find({ year: { $gte: 2000 } })', 'sort({ year: -1 })'],
  },
  {
    id: 'local.sample_mflix.comments',
    connectionId: 'local',
    database: 'sample_mflix',
    name: 'comments',
    documents: [
      `{
  "_id": { "$oid": "5a9427648b0beebeb69579cc" },
  "movie_id": { "$oid": "573a1390f29313caabcd42e8" },
  "name": "Ned Stark",
  "text": "A clean sample comment for local review."
}`,
    ],
    indexes: ['_id_', 'movie_id_1', 'email_1'],
    history: ['find({ movie_id: ObjectId(...) })'],
  },
  {
    id: 'local.sample_mflix.users',
    connectionId: 'local',
    database: 'sample_mflix',
    name: 'users',
    documents: [
      `{
  "_id": { "$oid": "59b99db4cfa9a34dcd7885b6" },
  "name": "Demo User",
  "email": "demo@example.com"
}`,
    ],
    indexes: ['_id_', 'email_1'],
    history: ['find({ email: /demo/ })'],
  },
  {
    id: 'local.admin.system.version',
    connectionId: 'local',
    database: 'admin',
    name: 'system.version',
    documents: [
      `{
  "_id": "featureCompatibilityVersion",
  "version": "7.0"
}`,
    ],
    indexes: ['_id_'],
    history: ['findOne({ _id: "featureCompatibilityVersion" })'],
  },
];

const tabs: { id: TabId; label: string }[] = [
  { id: 'documents', label: 'Documents' },
  { id: 'query', label: 'Query' },
  { id: 'indexes', label: 'Indexes' },
  { id: 'history', label: 'History' },
];

function hasWailsRuntime() {
  const runtimeWindow = window as Window & { go?: { main?: { App?: unknown } } };
  return Boolean(runtimeWindow.go?.main?.App);
}

const backendMode = hasWailsRuntime() ? 'wails' : 'preview';
const connections = ref<ConnectionItem[]>(backendMode === 'preview' ? previewConnections : []);
const collections = ref<CollectionItem[]>(backendMode === 'preview' ? previewCollections : []);
const databasesByConnection = reactive<Record<string, DatabaseItem[]>>({
  local: [
    { name: 'sample_mflix', expanded: true, loaded: true, loading: false },
    { name: 'admin', expanded: true, loaded: true, loading: false },
  ],
});

const activeConnectionId = ref(connections.value[0]?.id ?? '');
const activeCollectionId = ref(collections.value[0]?.id ?? '');
const activeTab = ref<TabId>('documents');
const viewMode = ref<ViewMode>('grid');
const selectedDocumentIndex = ref(0);
const documentLoading = ref(false);
const documentRequestId = ref(0);
const searchTerm = ref('');
const queryText = ref('{}');
const queryLimit = ref(100);
const statusMessage = ref(
  backendMode === 'preview'
    ? 'Browser preview mode. Run with Wails to use real MongoDB connections.'
    : 'Loading saved connections...',
);
const connectionDialogOpen = ref(false);
const connectionDialogBusy = ref(false);
const connectionDialogError = ref('');
const connectionForm = reactive({ name: '', uri: 'mongodb://localhost:27017' });

const activeConnection = computed(() => {
  return connections.value.find((item) => item.id === activeConnectionId.value) ?? null;
});

const activeCollection = computed(() => {
  return collections.value.find((item) => item.id === activeCollectionId.value) ?? null;
});

const activeDatabases = computed(() => {
  return activeConnectionId.value ? databasesByConnection[activeConnectionId.value] ?? [] : [];
});

const filteredCollections = computed(() => {
  const normalizedSearch = searchTerm.value.trim().toLowerCase();

  return collections.value.filter((item) => {
    if (item.connectionId !== activeConnectionId.value) {
      return false;
    }

    return normalizedSearch.length === 0 || `${item.database}.${item.name}`.toLowerCase().includes(normalizedSearch);
  });
});

const workspaceTitle = computed(() => {
  if (!activeCollection.value) {
    return activeConnection.value?.name ?? 'No active connection';
  }

  return `${activeCollection.value.database}.${activeCollection.value.name}`;
});

const parsedDocuments = computed<Record<string, unknown>[]>(() => {
  if (!activeCollection.value) {
    return [];
  }

  return activeCollection.value.documents.map((rawDocument) => {
    try {
      const parsed = JSON.parse(rawDocument) as unknown;
      if (parsed !== null && typeof parsed === 'object' && !Array.isArray(parsed)) {
        return parsed as Record<string, unknown>;
      }
      return { value: parsed };
    } catch {
      return { value: rawDocument };
    }
  });
});

const gridColumns = computed(() => {
  const columns = new Set<string>();
  for (const document of parsedDocuments.value) {
    Object.keys(document).forEach((key) => columns.add(key));
  }
  return Array.from(columns);
});

const selectedDocument = computed(() => {
  return parsedDocuments.value[selectedDocumentIndex.value] ?? parsedDocuments.value[0] ?? null;
});

const documentTreeRows = computed(() => buildTreeRows(selectedDocument.value));

const formattedSelectedDocument = computed(() => {
  return selectedDocument.value ? JSON.stringify(selectedDocument.value, null, 2) : '';
});

function setStatus(message: string) {
  statusMessage.value = message;
}

function safeError(error: unknown) {
  const message = error instanceof Error ? error.message : String(error);
  return message.replace(/mongodb(?:\+srv)?:\/\/[^\s]+/gi, 'mongodb://<redacted>');
}

function connectionById(connectionId: string) {
  return connections.value.find((item) => item.id === connectionId);
}

function valueType(value: unknown) {
  if (value === null) {
    return 'Null';
  }
  if (Array.isArray(value)) {
    return 'Array';
  }
  if (typeof value === 'object') {
    return 'Object';
  }
  return typeof value;
}

function formatCell(value: unknown) {
  if (value === undefined) {
    return '';
  }
  if (value === null) {
    return 'null';
  }
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  return String(value);
}

function buildTreeRows(value: unknown, path = '', depth = 0): TreeRow[] {
  if (value === null || typeof value !== 'object') {
    return [];
  }

  const entries = Array.isArray(value)
    ? value.map((child, index) => [`[${index}]`, child] as const)
    : Object.entries(value as Record<string, unknown>);

  const rows: TreeRow[] = [];
  for (const [key, child] of entries) {
    const childPath = path ? `${path}.${key}` : key;
    const structured = child !== null && typeof child === 'object';
    rows.push({
      depth,
      key,
      path: childPath,
      type: valueType(child),
      value: structured ? (Array.isArray(child) ? `${child.length} items` : `${Object.keys(child).length} fields`) : formatCell(child),
    });
    if (structured) {
      rows.push(...buildTreeRows(child, childPath, depth + 1));
    }
  }

  return rows;
}

function resetDocumentRequest() {
  documentRequestId.value += 1;
  documentLoading.value = false;
  selectedDocumentIndex.value = 0;
}

function selectConnection(connectionId: string) {
  resetDocumentRequest();
  activeConnectionId.value = connectionId;
  const item = connectionById(connectionId);
  setStatus(item ? `${item.name} selected.` : 'Connection selected.');

  const firstCollection = collections.value.find((collection) => collection.connectionId === connectionId);
  activeCollectionId.value = firstCollection?.id ?? '';
}

async function selectCollection(collectionId: string) {
  activeCollectionId.value = collectionId;
  activeTab.value = 'documents';
  selectedDocumentIndex.value = 0;
  const item = collections.value.find((collection) => collection.id === collectionId);
  setStatus(item ? `${item.database}.${item.name} selected.` : 'Collection selected.');

  if (item && backendMode === 'wails') {
    await loadDocuments(item);
  }
}

function selectTab(tabId: TabId) {
  activeTab.value = tabId;
  const tab = tabs.find((item) => item.id === tabId) ?? tabs[0];
  setStatus(`${tab.label} view selected.`);
}

function openConnectionDialog() {
  connectionDialogError.value = '';
  connectionDialogOpen.value = true;
}

function closeConnectionDialog() {
  if (connectionDialogBusy.value) {
    return;
  }

  connectionDialogOpen.value = false;
  connectionDialogError.value = '';
}

function mapSavedConnection(saved: connection.SavedConnection): ConnectionItem {
  let meta = 'saved';

  try {
    const redacted = new URL(saved.redactedUri.replace('<credentials>', 'credentials'));
    meta = redacted.hostname || 'saved';
  } catch {
    meta = 'saved';
  }

  return { id: saved.id, name: saved.name, meta, status: 'idle' };
}

async function refreshConnections() {
  if (backendMode === 'preview') {
    setStatus('Preview data refreshed. Real connections require the Wails app.');
    return;
  }

  try {
    const savedConnections = await ListConnections();
    const previousStatuses = new Map(connections.value.map((item) => [item.id, item.status]));
    connections.value = savedConnections.map((saved) => ({
      ...mapSavedConnection(saved),
      status: previousStatuses.get(saved.id) ?? 'idle',
    }));

    if (!activeConnectionId.value && connections.value.length > 0) {
      activeConnectionId.value = connections.value[0].id;
    }

    setStatus(
      connections.value.length === 0
        ? 'No saved connections.'
        : `${connections.value.length} saved connection${connections.value.length === 1 ? '' : 's'} loaded.`,
    );
  } catch (error) {
    setStatus(`Could not load connections: ${safeError(error)}`);
  }
}

async function connectConnection(connectionId: string) {
  const item = connectionById(connectionId);
  if (!item || item.status === 'connecting') {
    return;
  }

  activeConnectionId.value = connectionId;

  if (backendMode === 'preview') {
    item.status = 'connected';
    setStatus(`${item.name} connected in browser preview mode.`);
    return;
  }

  item.status = 'connecting';
  setStatus(`Connecting to ${item.name}...`);

  try {
    await Connect(connectionId);
    item.status = 'connected';
    const databaseNames = await ListDatabases(connectionId);
    databasesByConnection[connectionId] = databaseNames.map((name) => ({
      name,
      expanded: false,
      loaded: false,
      loading: false,
    }));
    collections.value = collections.value.filter((collection) => collection.connectionId !== connectionId);
    resetDocumentRequest();
    activeCollectionId.value = '';
    setStatus(`${item.name} connected. ${databaseNames.length} databases loaded.`);
  } catch (error) {
    item.status = 'error';
    setStatus(`Connection failed: ${safeError(error)}`);
  }
}

async function disconnectConnection(connectionId: string) {
  const item = connectionById(connectionId);
  if (!item) {
    return;
  }

  if (backendMode !== 'preview') {
    try {
      await Disconnect(connectionId);
    } catch (error) {
      setStatus(`Disconnect failed: ${safeError(error)}`);
      return;
    }
  }

  item.status = 'idle';
  databasesByConnection[connectionId] = [];
  collections.value = collections.value.filter((collection) => collection.connectionId !== connectionId);
  resetDocumentRequest();
  activeCollectionId.value = '';
  setStatus(`${item.name} disconnected.`);
}

async function toggleDatabase(database: DatabaseItem) {
  database.expanded = !database.expanded;
  if (!database.expanded || database.loaded || database.loading) {
    return;
  }

  if (backendMode === 'preview') {
    database.loaded = true;
    return;
  }

  const connectionId = activeConnectionId.value;
  database.loading = true;

  try {
    const names = await ListCollections(connectionId, database.name);
    collections.value = collections.value.filter(
      (collection) => !(collection.connectionId === connectionId && collection.database === database.name),
    );
    collections.value.push(
      ...names.map((name) => ({
        id: `${connectionId}.${database.name}.${name}`,
        connectionId,
        database: database.name,
        name,
        documents: [],
        indexes: [],
        history: [],
      })),
    );
    database.loaded = true;
    setStatus(`${database.name}: ${names.length} collections loaded.`);
  } catch (error) {
    database.expanded = false;
    setStatus(`Could not load ${database.name}: ${safeError(error)}`);
  } finally {
    database.loading = false;
  }
}

async function refreshCollections() {
  const item = activeConnection.value;
  if (!item) {
    openConnectionDialog();
    return;
  }

  if (backendMode === 'preview') {
    setStatus(`Preview collections refreshed for ${item.name}.`);
    return;
  }

  if (item.status !== 'connected') {
    await connectConnection(item.id);
    return;
  }

  try {
    const databaseNames = await ListDatabases(item.id);
    databasesByConnection[item.id] = databaseNames.map((name) => ({
      name,
      expanded: false,
      loaded: false,
      loading: false,
    }));
    collections.value = collections.value.filter((collection) => collection.connectionId !== item.id);
    resetDocumentRequest();
    activeCollectionId.value = '';
    setStatus(`${item.name} metadata refreshed.`);
  } catch (error) {
    setStatus(`Refresh failed: ${safeError(error)}`);
  }
}

async function saveAndConnect() {
  connectionDialogError.value = '';

  if (backendMode === 'preview') {
    connectionDialogError.value = 'Open the Wails desktop app to create a real connection.';
    return;
  }

  connectionDialogBusy.value = true;

  try {
    const saved = await SaveConnection({
      name: connectionForm.name.trim(),
      uri: connectionForm.uri.trim(),
    });
    const mapped = mapSavedConnection(saved);
    const index = connections.value.findIndex((item) => item.id === mapped.id);
    if (index >= 0) {
      connections.value[index] = mapped;
    } else {
      connections.value.push(mapped);
    }

    connectionDialogOpen.value = false;
    connectionForm.name = '';
    connectionForm.uri = 'mongodb://localhost:27017';
    await connectConnection(saved.id);
  } catch (error) {
    connectionDialogError.value = safeError(error);
  } finally {
    connectionDialogBusy.value = false;
  }
}

function selectView(mode: ViewMode) {
  viewMode.value = mode;
  setStatus(`${mode === 'json' ? 'JSON' : mode[0].toUpperCase() + mode.slice(1)} view selected.`);
}

function selectDocument(index: number) {
  selectedDocumentIndex.value = index;
}

async function loadDocuments(collectionItem = activeCollection.value) {
  if (!collectionItem) {
    return;
  }

  if (backendMode === 'preview') {
    activeTab.value = 'documents';
    setStatus(`Preview query ran against ${workspaceTitle.value}.`);
    return;
  }

  const requestId = documentRequestId.value + 1;
  documentRequestId.value = requestId;
  documentLoading.value = true;
  setStatus(`Querying ${collectionItem.database}.${collectionItem.name}...`);

  try {
    const requestedLimit = Number(queryLimit.value);
    const page = await FindDocuments({
      connectionId: collectionItem.connectionId,
      database: collectionItem.database,
      collection: collectionItem.name,
      filter: queryText.value,
      limit: Number.isFinite(requestedLimit) ? Math.trunc(requestedLimit) : 100,
    });
    collectionItem.documents = page.documents ?? [];
    if (requestId !== documentRequestId.value) {
      return;
    }

    queryLimit.value = page.limit;
    selectedDocumentIndex.value = 0;
    activeTab.value = 'documents';
    setStatus(`${page.count} documents loaded from ${collectionItem.database}.${collectionItem.name}.`);
  } catch (error) {
    if (requestId === documentRequestId.value) {
      setStatus(`Query failed: ${safeError(error)}`);
    }
  } finally {
    if (requestId === documentRequestId.value) {
      documentLoading.value = false;
    }
  }
}

function openInsert() {
  setStatus('Insert is unavailable until document CRUD is enabled.');
}

function exportDocuments() {
  setStatus('Export is unavailable until document queries are enabled.');
}

function openDeletePreview() {
  setStatus('Delete is unavailable until document CRUD is enabled.');
}

async function runQuery() {
  await loadDocuments();
}

onMounted(refreshConnections);
</script>

<template>
  <main class="app-shell" aria-label="BSON Desk MongoDB workspace">
    <aside class="connection-rail" aria-label="Connection groups">
      <div class="brand-block">
        <img class="brand-mark brand-logo" :src="brandMark" alt="" aria-hidden="true" />
        <div>
          <h1>BSON Desk</h1>
          <p>MongoDB Workbench</p>
        </div>
      </div>

      <section class="rail-section">
        <div class="section-heading">
          <span>Connections</span>
          <button class="icon-button" type="button" title="Add connection" aria-label="Add connection" @click="openConnectionDialog">
            +
          </button>
        </div>

        <div v-if="connections.length === 0" class="connection-empty">
          <span>No saved connections</span>
          <button type="button" @click="openConnectionDialog">New connection</button>
        </div>

        <div v-for="item in connections" :key="item.id" class="connection-row">
          <button
            class="connection-item"
            :class="{ active: activeConnectionId === item.id }"
            type="button"
            :aria-pressed="activeConnectionId === item.id"
            @click="selectConnection(item.id)"
          >
            <span class="status-dot" :class="item.status" aria-hidden="true"></span>
            <span class="connection-name">{{ item.name }}</span>
            <span class="connection-meta">{{ item.meta }}</span>
          </button>
          <button
            v-if="item.status === 'connected'"
            class="connection-action"
            type="button"
            :aria-label="`Disconnect ${item.name}`"
            title="Disconnect"
            @click="disconnectConnection(item.id)"
          >
            Disconnect
          </button>
          <button
            v-else
            class="connection-action"
            type="button"
            :disabled="item.status === 'connecting'"
            :aria-label="`Connect ${item.name}`"
            title="Connect"
            @click="connectConnection(item.id)"
          >
            {{ item.status === 'connecting' ? 'Connecting' : 'Connect' }}
          </button>
        </div>
      </section>
    </aside>

    <aside class="connection-tree" aria-label="Database and collection tree">
      <div class="tree-toolbar">
        <input v-model="searchTerm" aria-label="Search collections" placeholder="Search collections" />
        <button class="icon-button" type="button" title="Refresh" aria-label="Refresh collections" @click="refreshCollections">
          R
        </button>
      </div>

      <div v-if="activeDatabases.length === 0" class="tree-empty">
        {{ activeConnection?.status === 'connected' ? 'No databases found' : 'Connect to load databases' }}
      </div>

      <div v-for="database in activeDatabases" :key="database.name" class="tree-group">
        <button class="tree-database" type="button" @click="toggleDatabase(database)">
          <span>{{ database.expanded ? '▾' : '▸' }}</span>
          <span>{{ database.name }}</span>
          <span v-if="database.loading" class="tree-loading">...</span>
        </button>
        <div v-if="database.expanded" class="tree-children">
          <button
            v-for="item in filteredCollections.filter((collection) => collection.database === database.name)"
            :key="item.id"
            class="tree-collection"
            :class="{ selected: activeCollectionId === item.id }"
            type="button"
            :aria-pressed="activeCollectionId === item.id"
            @click="selectCollection(item.id)"
          >
            <span class="tree-collection-name">{{ item.name }}</span>
          </button>
        </div>
      </div>
    </aside>

    <section class="workspace" aria-label="Collection workspace">
      <template v-if="activeCollection">
        <header class="workspace-header">
          <div>
            <p class="eyebrow">{{ workspaceTitle }}</p>
            <h2>{{ activeCollection.name }}</h2>
          </div>
          <div class="header-actions">
            <button type="button" :disabled="backendMode === 'wails'" @click="openInsert">Insert</button>
            <button type="button" :disabled="backendMode === 'wails'" @click="exportDocuments">Export</button>
            <button class="danger" type="button" :disabled="backendMode === 'wails'" @click="openDeletePreview">Delete</button>
          </div>
        </header>

        <nav class="workspace-tabs" aria-label="Workspace tabs">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            :class="{ active: activeTab === tab.id }"
            type="button"
            :aria-pressed="activeTab === tab.id"
            @click="selectTab(tab.id)"
          >
            {{ tab.label }}
          </button>
        </nav>

        <div class="document-stage">
          <section class="query-strip" aria-label="Query controls">
            <input v-model="queryText" aria-label="MongoDB filter" spellcheck="false" />
            <label class="limit-control">
              <span>Limit</span>
              <input v-model.number="queryLimit" type="number" min="1" max="500" />
            </label>
            <button type="button" :disabled="documentLoading" @click="runQuery">
              {{ documentLoading ? 'Running' : 'Run' }}
            </button>
          </section>

          <section v-if="activeTab === 'documents'" class="document-browser" aria-label="Documents">
            <div class="document-toolbar">
              <div class="view-switcher" role="group" aria-label="Document view">
                <button type="button" :class="{ active: viewMode === 'grid' }" @click="selectView('grid')">Grid</button>
                <button type="button" :class="{ active: viewMode === 'tree' }" @click="selectView('tree')">Tree</button>
                <button type="button" :class="{ active: viewMode === 'json' }" @click="selectView('json')">JSON</button>
              </div>
              <span>{{ activeCollection.documents.length }} documents</span>
            </div>

            <div v-if="documentLoading" class="document-empty">Loading documents...</div>
            <div v-else-if="activeCollection.documents.length === 0" class="document-empty">No documents loaded</div>

            <div v-else-if="viewMode === 'grid'" class="data-grid-wrap">
              <table class="data-grid">
                <thead>
                  <tr>
                    <th class="row-number">#</th>
                    <th v-for="column in gridColumns" :key="column">{{ column }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="(document, index) in parsedDocuments"
                    :key="activeCollection.documents[index]"
                    :class="{ selected: selectedDocumentIndex === index }"
                    @click="selectDocument(index)"
                  >
                    <td class="row-number">{{ index + 1 }}</td>
                    <td v-for="column in gridColumns" :key="column" :title="formatCell(document[column])">
                      {{ formatCell(document[column]) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-else-if="viewMode === 'tree'" class="document-tree-view">
              <div class="tree-view-header">
                <span>Field</span>
                <span>Type</span>
                <span>Value</span>
              </div>
              <div v-for="(row, index) in documentTreeRows" :key="`${row.path}-${index}`" class="tree-view-row">
                <span class="tree-view-key" :style="{ paddingLeft: `${12 + row.depth * 18}px` }">
                  <span v-if="row.type === 'Object' || row.type === 'Array'" aria-hidden="true">▾</span>
                  {{ row.key }}
                </span>
                <span class="tree-view-type">{{ row.type }}</span>
                <span class="tree-view-value" :title="row.value">{{ row.value }}</span>
              </div>
            </div>

            <pre v-else class="document-json-view">{{ formattedSelectedDocument }}</pre>
          </section>

          <section v-else-if="activeTab === 'query'" class="tab-panel query-panel" aria-label="Query editor">
            <label for="query-editor">Filter</label>
            <textarea id="query-editor" v-model="queryText" spellcheck="false"></textarea>
          </section>

          <section v-else-if="activeTab === 'indexes'" class="tab-panel" aria-label="Indexes">
            <ul class="data-list">
              <li v-for="indexName in activeCollection.indexes" :key="indexName">{{ indexName }}</li>
            </ul>
          </section>

          <section v-else class="tab-panel" aria-label="History">
            <ul class="data-list">
              <li v-for="entry in activeCollection.history" :key="entry">{{ entry }}</li>
            </ul>
          </section>
        </div>
      </template>

      <div v-else class="workspace-empty">
        <img :src="brandMark" alt="" aria-hidden="true" />
        <h2>{{ activeConnection?.status === 'connected' ? 'Select a collection' : 'Connect to MongoDB' }}</h2>
        <button v-if="!activeConnection" type="button" @click="openConnectionDialog">New connection</button>
        <button
          v-else-if="activeConnection.status !== 'connected'"
          type="button"
          @click="connectConnection(activeConnection.id)"
        >
          Connect
        </button>
      </div>

      <footer class="status-bar" role="status" aria-live="polite">
        <span>{{ statusMessage }}</span>
        <span>{{ backendMode === 'preview' ? 'Preview' : 'Wails' }}</span>
        <span>{{ activeCollection?.documents.length ?? 0 }} documents</span>
        <span>{{ activeConnection?.status ?? 'Idle' }}</span>
      </footer>
    </section>

    <div v-if="connectionDialogOpen" class="modal-backdrop" @click.self="closeConnectionDialog">
      <form class="connection-dialog" aria-labelledby="connection-dialog-title" @submit.prevent="saveAndConnect">
        <header>
          <div>
            <p class="eyebrow">Connection</p>
            <h2 id="connection-dialog-title">New MongoDB connection</h2>
          </div>
          <button class="icon-button" type="button" aria-label="Close connection dialog" @click="closeConnectionDialog">
            ×
          </button>
        </header>

        <label>
          <span>Name</span>
          <input v-model="connectionForm.name" required autocomplete="off" placeholder="Local development" />
        </label>

        <label>
          <span>MongoDB URI</span>
          <input
            v-model="connectionForm.uri"
            required
            autocomplete="off"
            spellcheck="false"
            placeholder="mongodb://localhost:27017"
          />
        </label>

        <p v-if="connectionDialogError" class="dialog-error" role="alert">{{ connectionDialogError }}</p>

        <footer>
          <button type="button" :disabled="connectionDialogBusy" @click="closeConnectionDialog">Cancel</button>
          <button class="primary" type="submit" :disabled="connectionDialogBusy">
            {{ connectionDialogBusy ? 'Connecting...' : 'Save and connect' }}
          </button>
        </footer>
      </form>
    </div>
  </main>
</template>
