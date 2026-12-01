import { useEffect, useState } from 'react'
import type { Supplier } from './catalog'

export type Selection = { product: string[]; pack_kg: number[]; delivery: string[] }
export const emptySelection: Selection = { product: [], pack_kg: [], delivery: [] }

type Result = {
  suppliers: Supplier[]
  facets: { product: string[]; pack_kg: number[]; delivery: string[] }
  selected: Selection
}

export function useSupplierFilters(active: boolean, query: string, selected: Selection, setSelected: (selection: Selection) => void) {
  const [result, setResult] = useState<Result>()
  const [pending, setPending] = useState(true)
  const [error, setError] = useState(false)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    if (!active) return
    const controller = new AbortController()
    const params = new URLSearchParams({ q: query, multi: '1' })
    for (const product of selected.product) params.append('product', product)
    for (const status of selected.delivery) params.append('delivery', status)
    for (const pack of selected.pack_kg) params.append('pack_kg', String(pack))
    setPending(true)
    setError(false)
    void fetch(`/api/suppliers/filter?${params}`, { signal: controller.signal })
      .then(async response => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`)
        return await response.json() as Result
      })
      .then(data => {
        if (controller.signal.aborted) return
        setResult(data)
        if (data.selected.pack_kg.length !== selected.pack_kg.length) setSelected(data.selected)
      })
      .catch(() => { if (!controller.signal.aborted) setError(true) })
      .finally(() => { if (!controller.signal.aborted) setPending(false) })
    return () => controller.abort()
  }, [active, query, selected, setSelected, attempt])
  return { result, pending, error, retry: () => setAttempt(value => value + 1) }
}
