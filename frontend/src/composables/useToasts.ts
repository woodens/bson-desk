import { ref } from 'vue'
import type { Toast, ToastKind } from '../lib/types'

const DURATION: Record<ToastKind, number> = { info: 3200, success: 3200, error: 7000 }
const LIMIT = 4

export function useToasts() {
  const toasts = ref<Toast[]>([])
  const timers = new Map<number, ReturnType<typeof setTimeout>>()
  let sequence = 0

  function dismiss(id: number) {
    const timer = timers.get(id)
    if (timer) {
      clearTimeout(timer)
      timers.delete(id)
    }
    toasts.value = toasts.value.filter((toast) => toast.id !== id)
  }

  function notify(message: string, kind: ToastKind = 'info') {
    const id = ++sequence
    toasts.value = [...toasts.value, { id, kind, message }]
    while (toasts.value.length > LIMIT) dismiss(toasts.value[0].id)
    timers.set(id, setTimeout(() => dismiss(id), DURATION[kind]))
    return id
  }

  return { toasts, notify, dismiss }
}
