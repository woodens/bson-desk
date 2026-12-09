import { describe, expect, it } from 'vitest'
import { LOCALES, n, setLocale, t } from './i18n'
import { MESSAGES } from './messages'

function forms(value: unknown): string[] {
  if (typeof value === 'string') return [value]
  const plural = value as { one: string; other: string }
  return [plural.one, plural.other]
}

function placeholders(text: string) {
  return [...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort()
}

describe('i18n', () => {
  it('interpolates parameters and picks the plural form', () => {
    setLocale('en')
    expect.soft(t('toast.connected', { name: 'Local MongoDB' })).toBe('Connected to Local MongoDB')
    expect.soft(t('grid.matching', { count: 1 })).toBe('1 matching document')
    expect.soft(t('grid.matching', { count: 7 })).toBe('7 matching documents')
    setLocale('fr')
    expect.soft(t('grid.matching', { count: 1 })).toBe('1 document correspondant')
    expect.soft(t('grid.matching', { count: 7 })).toBe('7 documents correspondants')
    setLocale('zh')
    expect.soft(t('grid.matching', { count: 7 })).toBe('匹配 7 个文档')
    setLocale('en')
  })

  it('formats numbers for the active locale', () => {
    setLocale('fr')
    expect(n(12345).replace(/ | /g, ' ')).toBe('12 345')
    setLocale('en')
    expect(n(12345)).toBe('12,345')
  })

  it('translates every key into every language', () => {
    const missing: string[] = []
    for (const [key, entry] of Object.entries(MESSAGES)) {
      for (const code of LOCALES) {
        if (forms((entry as Record<string, unknown>)[code]).some((text) => !text?.trim())) missing.push(`${key}/${code}`)
      }
    }
    expect(missing).toEqual([])
  })

  it('keeps the same placeholders in every language', () => {
    const drifted: string[] = []
    for (const [key, entry] of Object.entries(MESSAGES)) {
      const reference = placeholders(forms((entry as Record<string, unknown>).en).join(' '))
      for (const code of LOCALES) {
        const actual = placeholders(forms((entry as Record<string, unknown>)[code]).join(' '))
        if (new Set(actual).size !== new Set(reference).size || [...new Set(actual)].some((name) => !reference.includes(name))) {
          drifted.push(`${key}/${code}: ${actual.join(',')} vs ${reference.join(',')}`)
        }
      }
    }
    expect(drifted).toEqual([])
  })
})
