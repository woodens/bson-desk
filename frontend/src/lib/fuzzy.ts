// Subsequence matching: every character of the query must appear in order. Runs of
// adjacent characters and matches at a word boundary score higher, so typing "mov"
// ranks "movies" above "my_old_vault".
export function fuzzyScore(query: string, text: string): number | null {
  const needle = query.trim().toLowerCase()
  if (!needle) return 0
  const haystack = text.toLowerCase()
  let score = 0
  let cursor = 0
  let previous = -1
  for (const character of needle) {
    const found = haystack.indexOf(character, cursor)
    if (found === -1) return null
    score -= found - cursor
    if (found === previous + 1) score += 8
    if (found === 0 || /[\s._\-/]/.test(haystack[found - 1] ?? '')) score += 6
    previous = found
    cursor = found + 1
  }
  return score - haystack.length * 0.02
}

export function fuzzyFilter<T>(query: string, items: T[], key: (item: T) => string) {
  return items
    .map((item) => ({ item, score: fuzzyScore(query, key(item)) }))
    .filter((entry): entry is { item: T; score: number } => entry.score !== null)
    .sort((a, b) => b.score - a.score)
    .map((entry) => entry.item)
}
