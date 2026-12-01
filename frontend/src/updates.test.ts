import { allSettled, fork } from 'effector'
import { expect, test } from 'vitest'
import { $updates, loadUpdates, refreshUpdates } from './updates'

test('loads updates using the selected list and its last seen timestamp', async () => {
  const params = { listID: 2, since: '2026-12-01T00:00:00Z' }
  const scope = fork({ handlers: [[loadUpdates, async (input: typeof params) => {
    expect(input).toEqual(params)
    return []
  }]] })
  await allSettled(refreshUpdates, { scope, params })
  expect(scope.getState($updates)[2]).toEqual({ data: [], pending: false, error: false })
})
