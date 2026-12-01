import { createEffect, createEvent, createStore, sample } from 'effector'
import type { Offer } from './catalog'

type Update = {
  item_id: number
  type: 'new_offer' | 'price_changed'
  offer: Offer
  previous_price_rub_per_kg?: number
}
type Query = { listID: number; since: string }
type State = { data: Update[]; pending: boolean; error: boolean }

export const refreshUpdates = createEvent<Query>()
export const loadUpdates = createEffect(async ({ listID, since }: Query): Promise<Update[]> => {
  const response = await fetch(`/api/lists/${listID}/updates?${new URLSearchParams({ since })}`)
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  return response.json()
})
export const $updates = createStore<Record<number, State>>({})
  .on(loadUpdates, (state, { listID }) => ({ ...state, [listID]: { data: [], pending: true, error: false } }))
  .on(loadUpdates.done, (state, { params, result }) => ({
    ...state, [params.listID]: { data: result, pending: false, error: false },
  }))
  .on(loadUpdates.fail, (state, { params }) => ({
    ...state, [params.listID]: { data: [], pending: false, error: true },
  }))

sample({ clock: refreshUpdates, target: loadUpdates })
