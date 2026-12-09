import { describe, expect, it } from 'vitest'
import { fuzzyFilter, fuzzyScore } from './fuzzy'

describe('fuzzyScore', () => {
  it('matches characters in order and rejects the rest', () => {
    expect.soft(fuzzyScore('mov', 'movies')).not.toBeNull()
    expect.soft(fuzzyScore('mvs', 'movies')).not.toBeNull()
    expect.soft(fuzzyScore('xyz', 'movies')).toBeNull()
    expect.soft(fuzzyScore('seivom', 'movies')).toBeNull()
  })

  it('treats an empty query as a match for everything', () => {
    expect(fuzzyScore('  ', 'anything')).toBe(0)
  })

  it('prefers adjacent runs and word boundaries', () => {
    const adjacent = fuzzyScore('mov', 'movies') ?? -Infinity
    const scattered = fuzzyScore('mov', 'my_old_vault') ?? -Infinity
    expect(adjacent).toBeGreaterThan(scattered)
  })

  it('ranks a prefix hit above a mid-word hit', () => {
    const ordered = fuzzyFilter('doc', ['sample.reduce_docs', 'documents', 'undocumented'], (item) => item)
    expect(ordered[0]).toBe('documents')
  })
})
