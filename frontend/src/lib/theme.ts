export type Theme = 'light' | 'dark'

const STORAGE_KEY = 'bson-desk:theme'

export function storedTheme(): Theme | null {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    return value === 'light' || value === 'dark' ? value : null
  } catch {
    return null
  }
}

export function systemTheme(): Theme {
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  try {
    localStorage.setItem(STORAGE_KEY, theme)
  } catch {
    // the WebView denied storage; the choice simply will not survive a restart
  }
}

export function restoreTheme() {
  const stored = storedTheme()
  if (stored) document.documentElement.dataset.theme = stored
}
