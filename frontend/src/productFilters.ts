type OfferRow = { supplier_inn: string; supplier: string; name: string; pack_kg: number }
export const emptyProductSelection = { supplier: [] as string[], pack: [] as number[] }

export function filterOffers<T extends OfferRow>(rows: T[], query: string, selection: typeof emptyProductSelection) {
  const term = query.trim().toLocaleLowerCase('ru')
  const searched = rows.filter(row => [row.name, row.supplier, row.supplier_inn]
    .some(value => value.toLocaleLowerCase('ru').includes(term)))
  const matchesSupplier = (row: T) => !selection.supplier.length || selection.supplier.includes(row.supplier_inn)
  const matchesPack = (row: T) => !selection.pack.length || selection.pack.includes(row.pack_kg)
  const packs = [...new Set(searched.filter(matchesSupplier).map(row => row.pack_kg))].sort((a, b) => a - b)
  const suppliers = [...new Map(searched.filter(matchesPack)
    .map(row => [row.supplier_inn, { inn: row.supplier_inn, name: row.supplier }] as const)).values()]
    .sort((a, b) => a.name.localeCompare(b.name, 'ru'))
  return { packs, suppliers, rows: searched.filter(row => matchesSupplier(row) && matchesPack(row)) }
}
