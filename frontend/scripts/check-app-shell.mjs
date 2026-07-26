import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const appVue = readFileSync(resolve('src/App.vue'), 'utf8');
const style = readFileSync(resolve('src/style.css'), 'utf8');
const brandMarkPath = resolve('src/assets/brand-mark.svg');
const appIconPath = resolve('../build/appicon.png');

const requiredSnippets = [
  'BSON Desk',
  'Connections',
  'Documents',
  'Query',
  'Indexes',
  'History',
  'connection-tree',
  'class="tree-children"',
  'workspace-tabs',
  'document-stage',
  'MongoDB Workbench',
  'activeTab',
  '@click="selectTab(',
  '@click="selectConnection(',
  '@click="selectCollection(',
  '@click="runQuery"',
  '@click="openInsert"',
  '@click="exportDocuments"',
  '@click="openDeletePreview"',
  'role="status"',
  'brand-mark.svg',
  'brand-logo',
  "from '../wailsjs/go/main/App'",
  'ListConnections',
  'SaveConnection',
  'Connect',
  'Disconnect',
  'ListDatabases',
  'ListCollections',
  'FindDocuments',
  'UpdateDocument',
  'connectionForm.username',
  'connectionForm.password',
  'connectionForm.authenticationDatabase',
  'type="password"',
  'sortText',
  'projectionText',
  'querySkip',
  'query-editor-grid',
  'document-update-dialog',
  '@submit.prevent="saveDocumentUpdate"',
  '@click="openDocumentUpdate"',
  "type ViewMode = 'grid' | 'tree' | 'json'",
  'view-switcher',
  'data-grid',
  'document-tree-view',
  'document-json-view',
  'documentRequestId',
  '>Grid<',
  '>Tree<',
  '>JSON<',
  'onMounted',
  'connection-dialog',
  '@submit.prevent="saveAndConnect"',
  'connectConnection',
  'disconnectConnection',
];

const missing = requiredSnippets.filter((snippet) => !appVue.includes(snippet));
const assetErrors = [];

if (!existsSync(brandMarkPath)) {
  assetErrors.push('src/assets/brand-mark.svg');
}

if (!existsSync(appIconPath)) {
  assetErrors.push('../build/appicon.png');
}

if (appVue.includes('>BD</div>')) {
  assetErrors.push('brand mark still uses plain BD text');
}

if (appVue.includes('placeholder opened')) {
  assetErrors.push('connection action still uses placeholder behavior');
}

if (appVue.includes('Document queries are the next backend slice')) {
  assetErrors.push('document query still uses placeholder behavior');
}

if (!/\.connection-dialog input\s*{[^}]*box-sizing:\s*border-box/s.test(style)) {
  assetErrors.push('connection inputs can overflow their dialog');
}

if (missing.length > 0 || assetErrors.length > 0) {
  const messages = [];

  if (missing.length > 0) {
    messages.push(`Missing app shell snippets: ${missing.join(', ')}`);
  }

  if (assetErrors.length > 0) {
    messages.push(`Brand asset errors: ${assetErrors.join(', ')}`);
  }

  console.error(messages.join('\n'));
  process.exit(1);
}

console.log('App shell check passed.');
