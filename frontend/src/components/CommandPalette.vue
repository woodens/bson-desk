<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { CornerDownLeft, Search } from 'lucide-vue-next'
import { fuzzyFilter } from '../lib/fuzzy'
import { t } from '../lib/i18n'
import type { Command } from '../lib/types'

const props = defineProps<{ open: boolean; commands: Command[] }>()
const emit = defineEmits<{ close: []; run: [command: Command] }>()

const query = ref('')
const highlighted = ref(0)
const input = ref<HTMLInputElement | null>(null)

const matches = computed(() => fuzzyFilter(query.value, props.commands, (command) => `${command.group} ${command.label}`))

const grouped = computed(() => {
  const groups: { group: string; commands: Command[] }[] = []
  for (const command of matches.value) {
    const last = groups[groups.length - 1]
    if (last?.group === command.group) last.commands.push(command)
    else groups.push({ group: command.group, commands: [command] })
  }
  return groups
})

watch(() => props.open, async (open) => {
  if (!open) return
  query.value = ''
  highlighted.value = 0
  await nextTick()
  input.value?.focus()
})

watch(query, () => { highlighted.value = 0 })

function move(delta: number) {
  const count = matches.value.length
  if (count === 0) return
  highlighted.value = (highlighted.value + delta + count) % count
  nextTick(() => document.querySelector('.command-row.highlighted')?.scrollIntoView({ block: 'nearest' }))
}

function choose(command: Command | undefined) {
  if (!command) return
  emit('run', command)
  emit('close')
}

function indexOf(command: Command) {
  return matches.value.indexOf(command)
}
</script>

<template>
  <div v-if="open" class="palette-layer" @mousedown.self="emit('close')">
    <div class="command-palette" role="dialog" aria-modal="true" :aria-label="t('palette.title')">
      <label class="palette-search">
        <Search :size="16" />
        <input ref="input" v-model="query" spellcheck="false" :placeholder="t('palette.placeholder')" :aria-label="t('palette.placeholder')" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="choose(matches[highlighted])" />
      </label>
      <div v-if="matches.length === 0" class="palette-empty">{{ t('palette.empty') }}</div>
      <div v-else class="palette-results">
        <section v-for="section in grouped" :key="section.group">
          <p class="palette-group">{{ section.group }}</p>
          <button v-for="command in section.commands" :key="command.id" class="command-row" :class="{ highlighted: indexOf(command) === highlighted }" type="button" @mousemove="highlighted = indexOf(command)" @click="choose(command)">
            <span class="command-label">{{ command.label }}</span>
            <kbd v-if="command.hint">{{ command.hint }}</kbd>
            <CornerDownLeft v-else-if="indexOf(command) === highlighted" :size="13" />
          </button>
        </section>
      </div>
    </div>
  </div>
</template>
