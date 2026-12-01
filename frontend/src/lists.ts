import { attach, combine, createEffect, createEvent, createStore, sample } from 'effector'
import type { Offer, Supplier } from './catalog'

export type Criteria = {
  city: string
  allow_pickup: boolean
  allow_unconfirmed: boolean
  require_documents: boolean
}
export type Item = { id: number; product_id: string; quantity_kg: number; criteria?: Criteria }
type ListInput = { name: string; criteria: Criteria }
export type SavedList = ListInput & { id: number; items: Item[] | null }
type Selection = { listID: number; itemID: number }
type Request = Selection & { key: number }
type ComparisonRow = { offer: Offer; supplier: Supplier; match: { status: string; reasons: string[] } }
type Comparison = { offers: ComparisonRow[]; excluded: ComparisonRow[]; quantity_kg: number }

async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const response = await fetch(`/api/${path}`, {
    method,
    ...(body === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }),
  })
  if (!response.ok) throw new Error(await response.text() || `HTTP ${response.status}`)
  return response.status === 204 ? undefined as T : response.json()
}

export const listsOpened = createEvent()
export const loadLists = createEffect(() => request<SavedList[] | null>('lists'))
export const saveList = createEffect(({ id, input }: { id?: number; input: ListInput }) =>
  request<SavedList>(id == null ? 'lists' : `lists/${id}`, id == null ? 'POST' : 'PUT', input))
export const saveItem = createEffect(({ listID, item }: { listID: number; item: Omit<Item, 'id'> }) =>
  request<Item>(`lists/${listID}/items`, 'POST', item))
export const deleteItem = createEffect(({ listID, itemID }: Selection) =>
  request<void>(`lists/${listID}/items/${itemID}`, 'DELETE'))

export const $lists = createStore<SavedList[]>([]).on(loadLists.doneData, (_, data) => data ?? [])
export const $listsBusy = combine(loadLists.pending, saveList.pending, saveItem.pending, deleteItem.pending, (...values) => values.some(Boolean))
export const $listsError = createStore(false)
  .on([loadLists.fail, saveList.fail, saveItem.fail, deleteItem.fail], () => true)
  .reset([loadLists, saveList, saveItem, deleteItem])
sample({ clock: [listsOpened, saveList.done, saveItem.done, deleteItem.done], target: loadLists, fn: () => undefined })

export const compare = createEvent<Selection>()
export const closeComparison = createEvent()
export const loadComparison = createEffect((selection: Selection) =>
  request<Comparison>(`lists/${selection.listID}/items/${selection.itemID}/offers`))
const fetchComparison = attach({ effect: loadComparison, mapParams: ({ listID, itemID }: Request) => ({ listID, itemID }) })
const $sequence = createStore(0).on(compare, value => value + 1)
export const $comparison = createStore<{
  request: Request | null; data: Comparison | null; pending: boolean; error: boolean
}>({ request: null, data: null, pending: false, error: false })
  .on(fetchComparison, (_, request) => ({ request, data: null, pending: true, error: false }))
  .on(fetchComparison.done, (state, { params, result }) => state.request?.key === params.key
    ? { ...state, data: result, pending: false } : state)
  .on(fetchComparison.fail, (state, { params }) => state.request?.key === params.key
    ? { ...state, pending: false, error: true } : state)
  .reset(closeComparison)
sample({ clock: compare, source: $sequence, fn: (key, selection) => ({ ...selection, key }), target: fetchComparison })
