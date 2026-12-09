import { describe, expect, it } from 'vitest'
import { coerceLike, inlineEditable } from './extjson'

describe('coerceLike', () => {
  it('keeps a string field a string even when it looks numeric', () => {
    expect(coerceLike('Atlas', '123')).toEqual({ ok: true, value: '123' })
    expect(coerceLike('Atlas', 'true')).toEqual({ ok: true, value: 'true' })
  })

  it('keeps a number field numeric and rejects anything else', () => {
    expect.soft(coerceLike(98, ' 42 ')).toEqual({ ok: true, value: 42 })
    expect.soft(coerceLike(98, '-3.5')).toEqual({ ok: true, value: -3.5 })
    expect.soft(coerceLike(98, 'abc')).toEqual({ ok: false, expected: 'number' })
    expect.soft(coerceLike(98, '')).toEqual({ ok: false, expected: 'number' })
  })

  it('accepts only true or false for a boolean field', () => {
    expect.soft(coerceLike(true, 'FALSE')).toEqual({ ok: true, value: false })
    expect.soft(coerceLike(false, 'true')).toEqual({ ok: true, value: true })
    expect.soft(coerceLike(true, 'yes')).toEqual({ ok: false, expected: 'boolean' })
  })

  it('lets a null field become any scalar', () => {
    expect.soft(coerceLike(null, '')).toEqual({ ok: true, value: null })
    expect.soft(coerceLike(null, 'null')).toEqual({ ok: true, value: null })
    expect.soft(coerceLike(null, '7')).toEqual({ ok: true, value: 7 })
    expect.soft(coerceLike(null, 'true')).toEqual({ ok: true, value: true })
    expect.soft(coerceLike(null, 'hello')).toEqual({ ok: true, value: 'hello' })
  })

  it('marks objects and arrays as not inline editable', () => {
    expect.soft(inlineEditable('a')).toBe(true)
    expect.soft(inlineEditable(0)).toBe(true)
    expect.soft(inlineEditable(false)).toBe(true)
    expect.soft(inlineEditable(null)).toBe(true)
    expect.soft(inlineEditable({ team: 'Data' })).toBe(false)
    expect.soft(inlineEditable([1, 2])).toBe(false)
  })
})
