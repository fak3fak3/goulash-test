import { expect, test } from 'vitest'
import { sortLists } from './homeLists'

test('unread lists come first without changing existing list order within groups', () => {
  expect(sortLists([{ id: 1 }, { id: 2 }, { id: 3 }], { 2: 1, 3: 3 }).map(item => item.id)).toEqual([2, 3, 1])
})
