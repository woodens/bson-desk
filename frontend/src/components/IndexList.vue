<script setup lang="ts">
import { KeyRound, RefreshCw } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { IndexInfo } from '../lib/types'

defineProps<{ indexes: IndexInfo[]; loading: boolean; error: string }>()
const emit = defineEmits<{ refresh: [] }>()
</script>

<template>
  <section class="secondary-view index-view" :aria-label="t('indexes.label')">
    <header><div><p>{{ t('indexes.eyebrow') }}</p><h3>{{ t('indexes.label') }}</h3></div><button class="icon-text-button" type="button" :disabled="loading" @click="emit('refresh')"><RefreshCw :size="14" />{{ t('common.refresh') }}</button></header>
    <p v-if="loading" class="secondary-state">{{ t('indexes.loading') }}</p>
    <div v-else-if="error" class="secondary-state error-state"><p>{{ error }}</p><button type="button" @click="emit('refresh')">{{ t('common.retry') }}</button></div>
    <p v-else-if="indexes.length === 0" class="secondary-state">{{ t('indexes.empty') }}</p>
    <div v-else class="index-table"><div class="index-table-header"><span>{{ t('indexes.name') }}</span><span>{{ t('indexes.keys') }}</span><span>{{ t('indexes.options') }}</span></div><div v-for="index in indexes" :key="index.name" class="index-row"><span class="index-name"><KeyRound :size="14" />{{ index.name }}</span><code>{{ index.keys }}</code><span class="index-options"><b v-if="index.unique">{{ t('indexes.unique') }}</b><b v-if="index.sparse">{{ t('indexes.sparse') }}</b><b v-if="index.expireAfterSeconds !== undefined">{{ t('indexes.ttl', { seconds: index.expireAfterSeconds }) }}</b><em v-if="!index.unique && !index.sparse && index.expireAfterSeconds === undefined">{{ t('indexes.standard') }}</em></span></div></div>
  </section>
</template>
