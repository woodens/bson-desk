import { ref } from 'vue'
import { MESSAGES, type MessageKey } from './messages'

export const LOCALES = ['en', 'zh', 'ja', 'fr'] as const
export type Locale = (typeof LOCALES)[number]

export const LOCALE_LABELS: Record<Locale, string> = {
  en: 'English',
  zh: '简体中文',
  ja: '日本語',
  fr: 'Français',
}

const INTL_TAGS: Record<Locale, string> = { en: 'en-US', zh: 'zh-CN', ja: 'ja-JP', fr: 'fr-FR' }
const STORAGE_KEY = 'bson-desk:locale'

function isLocale(value: unknown): value is Locale {
  return LOCALES.includes(value as Locale)
}

function detect(): Locale {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (isLocale(stored)) return stored
  } catch {
    // storage unavailable; fall through to the system languages
  }
  for (const tag of navigator.languages ?? [navigator.language]) {
    const base = tag.toLowerCase().split('-')[0]
    if (isLocale(base)) return base
  }
  return 'en'
}

export const locale = ref<Locale>(detect())
document.documentElement.lang = locale.value

export function setLocale(next: Locale) {
  locale.value = next
  document.documentElement.lang = next
  try {
    localStorage.setItem(STORAGE_KEY, next)
  } catch {
    // storage unavailable; the choice simply will not survive a restart
  }
}

export function t(key: MessageKey, params: Record<string, string | number> = {}) {
  const entry = MESSAGES[key]
  const message = entry[locale.value] ?? entry.en
  const text = typeof message === 'string' ? message : (Number(params.count) === 1 ? message.one : message.other)
  return text.replace(/\{(\w+)\}/g, (_, name: string) => String(params[name] ?? ''))
}

export function n(value: number) {
  return new Intl.NumberFormat(INTL_TAGS[locale.value]).format(value)
}

export function dateTime(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString(INTL_TAGS[locale.value])
}
