import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useToasts } from './useToasts'

describe('useToasts', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('dismisses each kind on its own schedule', () => {
    const { toasts, notify } = useToasts()
    notify('saved', 'success')
    notify('boom', 'error')
    expect(toasts.value).toHaveLength(2)
    vi.advanceTimersByTime(3300)
    expect(toasts.value.map((toast) => toast.message)).toEqual(['boom'])
    vi.advanceTimersByTime(4000)
    expect(toasts.value).toHaveLength(0)
  })

  it('keeps at most four toasts and drops the oldest', () => {
    const { toasts, notify } = useToasts()
    for (const message of ['a', 'b', 'c', 'd', 'e']) notify(message)
    expect(toasts.value.map((toast) => toast.message)).toEqual(['b', 'c', 'd', 'e'])
  })

  it('cancels the timer when dismissed by hand', () => {
    const { toasts, notify, dismiss } = useToasts()
    const id = notify('copied', 'success')
    dismiss(id)
    expect(toasts.value).toHaveLength(0)
    vi.advanceTimersByTime(5000)
    expect(toasts.value).toHaveLength(0)
  })
})
