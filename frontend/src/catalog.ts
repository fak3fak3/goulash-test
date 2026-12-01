import { combine, createEffect, createEvent, createStore, sample } from 'effector'

export type Supplier = {
  inn: string
  name: string
  phone?: string
  email?: string
  delivery_status?: string
  delivery_terms?: string
  source_url: string
}
export type Offer = {
  id: string
  supplier_inn: string
  price_kind: string
  price_rub_per_kg?: number
  terms?: string
  source_url: string
  observed_at: string
}
type Product = { id: string; name: string; pack_kg: number; offers: Offer[] }

async function get<T>(path: string): Promise<T> {
  const response = await fetch(`/api/${path}`)
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  return response.json()
}

export const opened = createEvent()
export const loadSuppliers = createEffect(() => get<Supplier[]>('suppliers'))
export const loadProducts = createEffect(() => get<Product[]>('products'))
export const $suppliers = createStore<Supplier[]>([]).on(loadSuppliers.doneData, (_, data) => data)
export const $products = createStore<Product[]>([]).on(loadProducts.doneData, (_, data) => data)
export const $offers = $products.map(data => data.flatMap(product =>
  product.offers.map(offer => ({ ...offer, name: product.name, pack_kg: product.pack_kg })),
))
export const $pending = combine(loadSuppliers.pending, loadProducts.pending, (a, b) => a || b)
export const $error = createStore(false).reset(opened).on([loadSuppliers.fail, loadProducts.fail], () => true)
sample({ clock: opened, target: [loadSuppliers, loadProducts] })
