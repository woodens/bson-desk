import { computed, reactive, ref } from 'vue'
import type { Backend, CollectionTarget, DocumentResult, Page, QuerySession, QueryState } from '../lib/types'

const defaultQuery = (): QueryState => ({ filter: '{}', sort: '{}', projection: '{}', skip: 0, limit: 100 })

export function collectionKey(target: CollectionTarget) {
  return `${target.connectionId}\u0000${target.database}\u0000${target.collection}`
}

export function useCollectionWorkspace(backend: Backend) {
  const target = ref<CollectionTarget | null>(null)
  const sessions = reactive(new Map<string, QuerySession>())
  const page = ref<Page | null>(null)
  const queryLoading = ref(false)
  const queryError = ref('')
  const selectedDocument = ref<DocumentResult | null>(null)
  const inspectorLoading = ref(false)
  const inspectorError = ref('')
  let queryRequest = 0
  let inspectorRequest = 0

  const session = computed(() => {
    if (!target.value) return null
    const key = collectionKey(target.value)
    let value = sessions.get(key)
    if (!value) {
      value = { ...defaultQuery(), inspectorMode: 'tree', inspectorOpen: true, selectedIdentity: null }
      sessions.set(key, value)
    }
    return value
  })

  function openCollection(nextTarget: CollectionTarget) {
    target.value = { ...nextTarget }
    page.value = null
    queryError.value = ''
    selectedDocument.value = null
    inspectorError.value = ''
    queryRequest += 1
    inspectorRequest += 1
    void session.value
  }

  async function runQuery(overrides: Partial<QueryState> = {}) {
    if (!target.value || !session.value) return
    Object.assign(session.value, overrides)
    const request = ++queryRequest
    queryLoading.value = true
    queryError.value = ''
    try {
      const result = await backend.findDocuments({ ...target.value, ...session.value })
      if (request !== queryRequest) return
      page.value = result
      session.value.skip = result.skip
      session.value.limit = result.limit
      if (session.value.selectedIdentity && !result.documents.some((row) => row.identity === session.value?.selectedIdentity)) {
        clearSelection()
      }
    } catch (error) {
      if (request === queryRequest) queryError.value = messageOf(error)
    } finally {
      if (request === queryRequest) queryLoading.value = false
    }
  }

  async function selectDocument(identity: string) {
    if (!target.value || !session.value) return
    session.value.selectedIdentity = identity
    session.value.inspectorOpen = true
    const request = ++inspectorRequest
    inspectorLoading.value = true
    inspectorError.value = ''
    try {
      const result = await backend.getDocument(target.value, identity)
      if (request === inspectorRequest) selectedDocument.value = result
    } catch (error) {
      if (request === inspectorRequest) inspectorError.value = messageOf(error)
    } finally {
      if (request === inspectorRequest) inspectorLoading.value = false
    }
  }

  function clearSelection() {
    inspectorRequest += 1
    if (session.value) session.value.selectedIdentity = null
    selectedDocument.value = null
    inspectorError.value = ''
    inspectorLoading.value = false
  }

  function restoreQuery(entry: QueryState) {
    if (!session.value) return
    session.value.filter = entry.filter
    session.value.sort = entry.sort
    session.value.projection = entry.projection
    session.value.skip = entry.skip
    session.value.limit = entry.limit
  }

  return { target, session, page, queryLoading, queryError, selectedDocument, inspectorLoading, inspectorError, openCollection, runQuery, selectDocument, clearSelection, restoreQuery }
}

function messageOf(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}
