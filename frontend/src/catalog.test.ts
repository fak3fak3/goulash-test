import { allSettled, fork } from 'effector'
import { expect, test } from 'vitest'
import { $offers, $suppliers, loadProducts, loadSuppliers, opened } from './catalog'

test('opening the catalog loads both resources and exposes its offers', async () => {
  const suppliers = [{ inn: '123', name: 'Мельница', source_url: 'https://example.com' }]
  const offer = { id: 'flour', supplier_inn: '123', price_kind: 'from', price_rub_per_kg: 28, source_url: 'https://example.com', observed_at: '2026-12-01T00:00:00Z' }
  const scope = fork({ handlers: [[loadSuppliers, async () => suppliers], [loadProducts, async () => [{ id: 'p', name: 'Мука', pack_kg: 50, offers: [offer] }]]] })
  await allSettled(opened, { scope })
  expect(scope.getState($suppliers)).toEqual(suppliers)
  expect(scope.getState($offers)[0]).toMatchObject({ name: 'Мука', pack_kg: 50, ...offer })
})
