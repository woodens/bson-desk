<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { Check, Eye, EyeOff, LoaderCircle, PlugZap, Save, X } from 'lucide-vue-next'
import { t } from '../lib/i18n'
import type { SaveConnectionInput, SavedConnection } from '../lib/types'

const props = defineProps<{ open: boolean; profile: SavedConnection | null; busy: boolean; error: string; testing: boolean; testSucceeded: boolean }>()
const emit = defineEmits<{ close: []; test: [input: SaveConnectionInput]; save: [input: SaveConnectionInput]; saveConnect: [input: SaveConnectionInput] }>()
const form = reactive({ name: '', uri: 'mongodb://127.0.0.1:27017', username: '', password: '', authenticationDatabase: '', clearPassword: false, showPassword: false })
const isEditing = computed(() => Boolean(props.profile))

watch(() => [props.open, props.profile] as const, () => {
  if (!props.open) return
  form.name = props.profile?.name ?? ''
  form.uri = props.profile?.uri ?? 'mongodb://127.0.0.1:27017'
  form.username = props.profile?.username ?? ''
  form.password = ''
  form.authenticationDatabase = props.profile?.authenticationDatabase ?? ''
  form.clearPassword = false
  form.showPassword = false
}, { immediate: true })

function input(): SaveConnectionInput {
  return { id: props.profile?.id, name: form.name.trim(), uri: form.uri.trim(), username: form.username.trim() || undefined, password: form.password || undefined, authenticationDatabase: form.authenticationDatabase.trim() || undefined, clearPassword: form.clearPassword || undefined }
}
</script>

<template>
  <div v-if="open" class="modal-backdrop" @mousedown.self="!busy && emit('close')">
    <form class="connection-dialog" role="dialog" aria-modal="true" aria-labelledby="connection-title" @submit.prevent="emit('saveConnect', input())">
      <header><div><p class="eyebrow">{{ t('dialog.connectionEyebrow') }}</p><h2 id="connection-title">{{ isEditing ? t('dialog.editConnection') : t('dialog.newConnection') }}</h2></div><button class="icon-button" type="button" :aria-label="t('common.close')" :title="t('common.close')" :disabled="busy" @click="emit('close')"><X :size="18" /></button></header>
      <label><span>{{ t('dialog.name') }}</span><input v-model="form.name" name="name" required :placeholder="t('dialog.namePlaceholder')" /></label>
      <label><span>{{ t('dialog.uri') }}</span><input v-model="form.uri" class="mono-input" name="uri" required spellcheck="false" /></label>
      <div class="connection-auth-grid">
        <label><span>{{ t('dialog.username') }}</span><input v-model="form.username" name="username" autocomplete="username" /></label>
        <label><span>{{ t('dialog.password') }}</span><div class="password-input"><input v-model="form.password" name="password" :type="form.showPassword ? 'text' : 'password'" autocomplete="new-password" :placeholder="isEditing && profile?.hasPassword ? t('dialog.keepPassword') : ''" :disabled="form.clearPassword" /><button type="button" :title="form.showPassword ? t('dialog.hidePassword') : t('dialog.showPassword')" :aria-label="form.showPassword ? t('dialog.hidePassword') : t('dialog.showPassword')" @click="form.showPassword = !form.showPassword"><EyeOff v-if="form.showPassword" :size="15" /><Eye v-else :size="15" /></button></div></label>
        <label class="authentication-database"><span>{{ t('dialog.authDatabase') }}</span><input v-model="form.authenticationDatabase" name="authenticationDatabase" placeholder="admin" /></label>
      </div>
      <label v-if="isEditing && profile?.hasPassword" class="checkbox-row"><input v-model="form.clearPassword" type="checkbox" /><span>{{ t('dialog.removePassword') }}</span></label>
      <p v-if="isEditing && profile?.hasPassword && !form.clearPassword" class="dialog-help">{{ t('dialog.passwordHelp') }}</p>
      <p v-if="error" class="dialog-error" role="alert">{{ error }}</p>
      <p v-if="testSucceeded" class="dialog-success"><Check :size="15" />{{ t('dialog.testSucceeded') }}</p>
      <footer>
        <button type="button" :disabled="busy || testing" @click="emit('test', input())"><LoaderCircle v-if="testing" class="spin" :size="15" /><PlugZap v-else :size="15" />{{ testing ? t('dialog.testing') : t('dialog.test') }}</button>
        <button type="button" :disabled="busy || testing" @click="emit('save', input())"><Save :size="15" />{{ t('common.save') }}</button>
        <button class="primary-button" type="submit" :disabled="busy || testing"><LoaderCircle v-if="busy" class="spin" :size="15" /><PlugZap v-else :size="15" />{{ busy ? t('dialog.connecting') : t('dialog.saveAndConnect') }}</button>
      </footer>
    </form>
  </div>
</template>
