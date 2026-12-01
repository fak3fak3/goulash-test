import { expect, test } from 'vitest'
import { filterOffers } from './productFilters'

test('supplier and packaging facets constrain one another after search', () => {
  const flour25 = { supplier_inn: 'a', supplier: 'А', pack_kg: 25, name: 'Мука' }
  const flour50 = { supplier_inn: 'b', supplier: 'Б', pack_kg: 50, name: 'Мука' }
  const sugar50 = { ...flour25, pack_kg: 50, name: 'Сахар' }
  const rows = [flour25, flour50, sugar50]

  expect(filterOffers(rows, 'мука', { supplier: ['a', 'b'], pack: [25, 50] }).rows).toEqual([flour25, flour50])
  expect(filterOffers(rows, 'мука', { supplier: ['a'], pack: [] }).packs).toEqual([25])
  const result = filterOffers(rows, 'мука', { supplier: [], pack: [50] })
  expect(result.suppliers).toEqual([{ inn: 'b', name: 'Б' }])
  expect(result.rows).toEqual([flour50])
  expect(filterOffers(rows, 'мука', { supplier: ['a'], pack: [50] }).rows).toEqual([])
})
