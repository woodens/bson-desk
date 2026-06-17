import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const appVue = readFileSync(resolve('src/App.vue'), 'utf8');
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
  'brand-mark.svg',
  'brand-logo',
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
