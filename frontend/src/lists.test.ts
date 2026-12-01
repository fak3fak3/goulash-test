import { allSettled, fork } from 'effector'
import { expect, test } from 'vitest'
import { $comparison, closeComparison, compare, loadComparison } from './lists'

test('selecting a position loads its offers and closing clears the panel', async () => {
  const result = { offers: [], excluded: [], quantity_kg: 200 }
  const scope = fork({ handlers: [[loadComparison, async (selection: Parameters<typeof loadComparison>[0]) => {
    expect(selection).toEqual({ listID: 2, itemID: 7 })
    return result
  }]] })
  await allSettled(compare, { scope, params: { listID: 2, itemID: 7 } })
  expect(scope.getState($comparison).data).toEqual(result)
  await allSettled(closeComparison, { scope })
  expect(scope.getState($comparison).data).toBeNull()
})
