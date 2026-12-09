export function readStoredNumber(key: string, fallback: number) {
  try {
    const value = Number(localStorage.getItem(key))
    return Number.isFinite(value) && value > 0 ? value : fallback
  } catch {
    return fallback
  }
}

export function writeStoredNumber(key: string, value: number) {
  try {
    localStorage.setItem(key, String(value))
  } catch {
    // the WebView denied storage; the value simply will not survive a restart
  }
}
