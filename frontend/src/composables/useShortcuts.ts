import { onBeforeUnmount, onMounted } from 'vue'

export interface ShortcutHandlers {
  palette: () => void
  run: () => void
  focusFilter: () => void
  newConnection: () => void
  closeTab: () => void
  toggleInspector: () => void
  escape: () => void
}

// Every binding below is a command-key chord, so it stays out of the way of typing.
const CHORDS: Record<string, keyof ShortcutHandlers> = {
  k: 'palette',
  enter: 'run',
  r: 'run',
  f: 'focusFilter',
  n: 'newConnection',
  w: 'closeTab',
  i: 'toggleInspector',
}

export function useShortcuts(handlers: ShortcutHandlers, isModalOpen: () => boolean) {
  function onKey(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      handlers.escape()
      return
    }
    if (event.defaultPrevented || isModalOpen() || !(event.metaKey || event.ctrlKey) || event.altKey) return
    const action = CHORDS[event.key.toLowerCase()]
    if (!action) return
    event.preventDefault()
    handlers[action]()
  }

  onMounted(() => window.addEventListener('keydown', onKey))
  onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
}
