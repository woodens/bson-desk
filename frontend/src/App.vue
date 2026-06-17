<script setup lang="ts">
import { computed, ref } from 'vue';
import brandMark from './assets/brand-mark.svg';

type ConnectionStatus = 'connected' | 'idle';
type TabId = 'documents' | 'query' | 'indexes' | 'history';

interface Connection {
  id: string;
  name: string;
  meta: string;
  status: ConnectionStatus;
}

interface CollectionItem {
  id: string;
  database: string;
  name: string;
  documents: string[];
  indexes: string[];
  history: string[];
}

const connections: Connection[] = [
  { id: 'local', name: 'Local MongoDB', meta: 'localhost', status: 'connected' },
  { id: 'atlas', name: 'Atlas Demo', meta: 'srv', status: 'idle' },
];

const collections: CollectionItem[] = [
  {
    id: 'sample_mflix.movies',
    database: 'sample_mflix',
    name: 'movies',
    documents: [
      `{
  "_id": ObjectId("573a1390f29313caabcd42e8"),
  "title": "Back to the Future",
  "year": 1985,
  "genres": ["Adventure", "Comedy", "Sci-Fi"]
}`,
      `{
  "_id": ObjectId("573a1394f29313caabcde9ef"),
  "title": "Spirited Away",
  "year": 2001,
  "genres": ["Animation", "Family"]
}`,
    ],
    indexes: ['_id_', 'title_text', 'year_1'],
    history: ['find({ year: { $gte: 2000 } })', 'sort({ year: -1 })'],
  },
  {
    id: 'sample_mflix.comments',
    database: 'sample_mflix',
    name: 'comments',
    documents: [
      `{
  "_id": ObjectId("5a9427648b0beebeb69579cc"),
  "movie_id": ObjectId("573a1390f29313caabcd42e8"),
  "name": "Ned Stark",
  "text": "A clean sample comment for local review."
}`,
    ],
    indexes: ['_id_', 'movie_id_1', 'email_1'],
    history: ['find({ movie_id: ObjectId(...) })'],
  },
  {
    id: 'sample_mflix.users',
    database: 'sample_mflix',
    name: 'users',
    documents: [
      `{
  "_id": ObjectId("59b99db4cfa9a34dcd7885b6"),
  "name": "Demo User",
  "email": "demo@example.com"
}`,
    ],
    indexes: ['_id_', 'email_1'],
    history: ['find({ email: /demo/ })'],
  },
  {
    id: 'admin.system.version',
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

const activeConnectionId = ref(connections[0].id);
const activeCollectionId = ref(collections[0].id);
const activeTab = ref<TabId>('documents');
const searchTerm = ref('');
const queryText = ref('{ "year": { "$gte": 2000 } }');
const statusMessage = ref('Local MongoDB connected. 2 documents loaded.');

const activeConnection = computed(() => {
  return connections.find((connection) => connection.id === activeConnectionId.value) ?? connections[0];
});

const activeCollection = computed(() => {
  return collections.find((collection) => collection.id === activeCollectionId.value) ?? collections[0];
});

const collectionGroups = computed(() => {
  const normalizedSearch = searchTerm.value.trim().toLowerCase();
  const groups = new Map<string, CollectionItem[]>();

  for (const collection of collections) {
    const searchableName = `${collection.database}.${collection.name}`.toLowerCase();

    if (normalizedSearch.length > 0 && !searchableName.includes(normalizedSearch)) {
      continue;
    }

    const databaseCollections = groups.get(collection.database) ?? [];
    databaseCollections.push(collection);
    groups.set(collection.database, databaseCollections);
  }

  return Array.from(groups, ([database, items]) => ({ database, items }));
});

const workspaceTitle = computed(() => {
  return `${activeCollection.value.database}.${activeCollection.value.name}`;
});

function setStatus(message: string) {
  statusMessage.value = message;
}

function selectConnection(connectionId: string) {
  activeConnectionId.value = connectionId;
  const connection = connections.find((item) => item.id === connectionId) ?? connections[0];
  setStatus(`${connection.name} selected.`);
}

function selectCollection(collectionId: string) {
  activeCollectionId.value = collectionId;
  activeTab.value = 'documents';
  const collection = collections.find((item) => item.id === collectionId) ?? collections[0];
  setStatus(`${collection.database}.${collection.name} loaded.`);
}

function selectTab(tabId: TabId) {
  activeTab.value = tabId;
  const tab = tabs.find((item) => item.id === tabId) ?? tabs[0];
  setStatus(`${tab.label} view selected.`);
}

function refreshCollections() {
  setStatus(`Collections refreshed for ${activeConnection.value.name}.`);
}

function addConnection() {
  setStatus('Connection dialog placeholder opened.');
}

function openInsert() {
  setStatus(`Insert draft opened for ${activeCollection.value.name}.`);
}

function exportDocuments() {
  setStatus(`${activeCollection.value.documents.length} documents queued for export.`);
}

function openDeletePreview() {
  setStatus(`Delete preview required for ${activeCollection.value.name}.`);
}

function runQuery() {
  activeTab.value = 'documents';
  setStatus(`Query ran against ${workspaceTitle.value}.`);
}
</script>

<template>
  <main class="app-shell" aria-label="BSON Desk Studio Utility workspace">
    <aside class="connection-rail" aria-label="Connection groups">
      <div class="brand-block">
        <img class="brand-mark brand-logo" :src="brandMark" alt="" aria-hidden="true" />
        <div>
          <h1>BSON Desk</h1>
          <p>Studio Utility</p>
        </div>
      </div>

      <section class="rail-section">
        <div class="section-heading">
          <span>Connections</span>
          <button class="icon-button" type="button" title="Add connection" aria-label="Add connection" @click="addConnection">
            +
          </button>
        </div>
        <button
          v-for="connection in connections"
          :key="connection.id"
          class="connection-item"
          :class="{ active: activeConnectionId === connection.id }"
          type="button"
          :aria-pressed="activeConnectionId === connection.id"
          @click="selectConnection(connection.id)"
        >
          <span class="status-dot" :class="connection.status" aria-hidden="true"></span>
          <span class="connection-name">{{ connection.name }}</span>
          <span class="connection-meta">{{ connection.meta }}</span>
        </button>
      </section>
    </aside>

    <aside class="connection-tree" aria-label="Database and collection tree">
      <div class="tree-toolbar">
        <input v-model="searchTerm" aria-label="Search collections" placeholder="Search collections" />
        <button class="icon-button" type="button" title="Refresh" aria-label="Refresh collections" @click="refreshCollections">
          R
        </button>
      </div>

      <div v-for="group in collectionGroups" :key="group.database" class="tree-group">
        <div class="tree-database">{{ group.database }}</div>
        <button
          v-for="collection in group.items"
          :key="collection.id"
          class="tree-collection"
          :class="{ selected: activeCollectionId === collection.id }"
          type="button"
          :aria-pressed="activeCollectionId === collection.id"
          @click="selectCollection(collection.id)"
        >
          {{ collection.name }}
        </button>
      </div>
    </aside>

    <section class="workspace" aria-label="Collection workspace">
      <header class="workspace-header">
        <div>
          <p class="eyebrow">{{ workspaceTitle }}</p>
          <h2>{{ activeCollection.name }}</h2>
        </div>
        <div class="header-actions">
          <button type="button" @click="openInsert">Insert</button>
          <button type="button" @click="exportDocuments">Export</button>
          <button class="danger" type="button" @click="openDeletePreview">Delete</button>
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
          <code>{{ queryText }}</code>
          <button type="button" @click="runQuery">Run</button>
        </section>

        <section v-if="activeTab === 'documents'" class="document-grid" aria-label="Documents">
          <article
            v-for="(document, index) in activeCollection.documents"
            :key="document"
            class="document-row"
            :class="{ selected: index === 0 }"
          >
            <span class="row-index">{{ index + 1 }}</span>
            <pre>{{ document }}</pre>
          </article>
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

      <footer class="status-bar" role="status" aria-live="polite">
        <span>{{ statusMessage }}</span>
        <span>{{ activeCollection.documents.length }} documents</span>
        <span>Limit 100</span>
        <span>{{ activeConnection.status === 'connected' ? 'Connected' : 'Idle' }}</span>
      </footer>
    </section>
  </main>
</template>
