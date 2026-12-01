import { createEffect, createStore, sample } from 'effector'

type Terms = { terms: string; status: string; source_url: string; observed_at: string }
type Follow = { inn: string; changes: { previous: Terms; current: Terms }[] }

async function request(path: string, method: string, body?: unknown) {
  const response = await fetch(`/api/follows${path}`, {
    method,
    ...(body ? { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {}),
  })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  return response
}

export const loadFollows = createEffect(async (): Promise<Follow[]> => (await request('', 'GET')).json())
export const changeFollow = createEffect(async ({ inn, follow }: { inn: string; follow: boolean }) => {
  await request(`/${encodeURIComponent(inn)}`, follow ? 'PUT' : 'DELETE')
})
export const readFollow = createEffect(async ({ inn, seen_at }: { inn: string; seen_at: string }) => {
  await request(`/${encodeURIComponent(inn)}/read`, 'PUT', { seen_at })
})
export const $follows = createStore<Follow[]>([]).on(loadFollows.doneData, (_, data) => data)
export const $followError = createStore(false).reset([loadFollows, changeFollow, readFollow])
  .on([loadFollows.fail, changeFollow.fail, readFollow.fail], () => true)
sample({ clock: [changeFollow.done, readFollow.done], fn: () => undefined, target: loadFollows })
