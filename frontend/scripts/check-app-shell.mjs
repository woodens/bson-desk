import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const appVue = readFileSync(resolve('src/App.vue'), 'utf8');

const requiredSnippets = [
  'BSON Desk',
  'Connections',
  'Documents',
  'Query',
  'Indexes',
  'History',
  'connection-tree',
  'workspace-tabs',
  'document-stage',
  'Studio Utility',
  'activeTab',
  '@click="selectTab(',
  '@click="selectConnection(',
  '@click="selectCollection(',
  '@click="runQuery"',
  '@click="openInsert"',
  '@click="exportDocuments"',
  '@click="openDeletePreview"',
  'role="status"',
];

const missing = requiredSnippets.filter((snippet) => !appVue.includes(snippet));

if (missing.length > 0) {
  console.error(`Missing app shell snippets: ${missing.join(', ')}`);
  process.exit(1);
}

console.log('App shell check passed.');
