export type JsonRecord = Record<string, unknown>

export interface TreeRow {
  path: string
  key: string
  depth: number
  type: string
  value: string
}

export function parseExtJSON(source: string): JsonRecord {
  const parsed = JSON.parse(source) as unknown
  return isRecord(parsed) ? parsed : { value: parsed }
}

export function prettyExtJSON(source: string) {
  return JSON.stringify(JSON.parse(source), null, 2)
}

export function formatCell(value: unknown) {
  if (value === null) return 'null'
  if (typeof value === 'string') return value
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

export function valueType(value: unknown): string {
  if (value === null) return 'null'
  if (Array.isArray(value)) return 'array'
  if (isRecord(value)) {
    const key = Object.keys(value)[0]
    if (Object.keys(value).length === 1 && key?.startsWith('$')) return key.slice(1)
    return 'object'
  }
  return typeof value
}

export function buildTreeRows(value: unknown, path = '', depth = 0): TreeRow[] {
  if (!isRecord(value) && !Array.isArray(value)) return []
  const entries = Array.isArray(value) ? value.map((item, index) => [String(index), item] as const) : Object.entries(value)
  const rows: TreeRow[] = []
  for (const [key, child] of entries) {
    const childPath = path ? `${path}.${key}` : key
    rows.push({ path: childPath, key, depth, type: valueType(child), value: formatCell(child) })
    if (isRecord(child) || Array.isArray(child)) rows.push(...buildTreeRows(child, childPath, depth + 1))
  }
  return rows
}

export function withoutTopLevelID(source: string) {
  const parsed = parseExtJSON(source)
  delete parsed._id
  return JSON.stringify(parsed, null, 2)
}

function isRecord(value: unknown): value is JsonRecord {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}
