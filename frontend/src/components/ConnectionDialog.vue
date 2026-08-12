<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { Check, Eye, EyeOff, LoaderCircle, PlugZap, Save, X } from 'lucide-vue-next'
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
      <header><div><p class="eyebrow">Connection profile</p><h2 id="connection-title">{{ isEditing ? 'Edit MongoDB connection' : 'New MongoDB connection' }}</h2></div><button class="icon-button" type="button" aria-label="Close" title="Close" :disabled="busy" @click="emit('close')"><X :size="18" /></button></header>
      <label><span>Name</span><input v-model="form.name" name="name" required placeholder="Local development" /></label>
      <label><span>MongoDB URI</span><input v-model="form.uri" class="mono-input" name="uri" required spellcheck="false" /></label>
      <div class="connection-auth-grid">
        <label><span>Username</span><input v-model="form.username" name="username" autocomplete="username" /></label>
        <label><span>Password</span><div class="password-input"><input v-model="form.password" name="password" :type="form.showPassword ? 'text' : 'password'" autocomplete="new-password" :placeholder="isEditing && profile?.hasPassword ? 'Keep current password' : ''" :disabled="form.clearPassword" /><button type="button" :title="form.showPassword ? 'Hide password' : 'Show password'" :aria-label="form.showPassword ? 'Hide password' : 'Show password'" @click="form.showPassword = !form.showPassword"><EyeOff v-if="form.showPassword" :size="15" /><Eye v-else :size="15" /></button></div></label>
        <label class="authentication-database"><span>Authentication database</span><input v-model="form.authenticationDatabase" name="authenticationDatabase" placeholder="admin" /></label>
      </div>
      <label v-if="isEditing && profile?.hasPassword" class="checkbox-row"><input v-model="form.clearPassword" type="checkbox" /><span>Remove saved password</span></label>
      <p v-if="isEditing && profile?.hasPassword && !form.clearPassword" class="dialog-help">Leave password blank to keep the current saved password.</p>
      <p v-if="error" class="dialog-error" role="alert">{{ error }}</p>
      <p v-if="testSucceeded" class="dialog-success"><Check :size="15" />Connection succeeded</p>
      <footer>
        <button type="button" :disabled="busy || testing" @click="emit('test', input())"><LoaderCircle v-if="testing" class="spin" :size="15" /><PlugZap v-else :size="15" />{{ testing ? 'Testing' : 'Test' }}</button>
        <button type="button" :disabled="busy || testing" @click="emit('save', input())"><Save :size="15" />Save</button>
        <button class="primary-button" type="submit" :disabled="busy || testing"><LoaderCircle v-if="busy" class="spin" :size="15" /><PlugZap v-else :size="15" />{{ busy ? 'Connecting' : 'Save and connect' }}</button>
      </footer>
    </form>
  </div>
</template>
