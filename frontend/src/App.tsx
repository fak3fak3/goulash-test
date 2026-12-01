import { useEffect, useState } from 'react'
import { useUnit } from 'effector-react'
import { flexRender, getCoreRowModel, getFilteredRowModel, getSortedRowModel, useReactTable } from '@tanstack/react-table'
import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { $error, $offers, $pending, $suppliers, opened } from './catalog'
import type { Supplier } from './catalog'
import Lists from './SavedLists'
import { emptySelection, useSupplierFilters } from './supplierFilters'
import { emptyProductSelection, filterOffers } from './productFilters'
import './App.css'

type OfferRow = ReturnType<typeof $offers.getState>[number] & { supplier: string }
const priceTerms: Record<string, string> = { from: 'Стартовая цена', exw: 'Со склада поставщика', retail: 'Розничная цена' }
const rub = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 })

const supplierColumns: ColumnDef<Supplier>[] = [
  { accessorKey: 'name', header: 'Поставщик', cell: ({ row }) => <strong>{row.original.name}</strong> },
  { accessorKey: 'inn', header: 'ИНН' },
  { accessorKey: 'delivery_terms', header: 'Доставка', cell: ({ row }) => row.original.delivery_terms || 'Уточнить' },
  { accessorKey: 'email', header: 'Контакт', cell: ({ row }) => row.original.email ? <a href={`mailto:${row.original.email}`}>{row.original.email}</a> : row.original.phone || '—' },
  { id: 'source', header: 'Источник', cell: ({ row }) => <Source href={row.original.source_url} /> },
]

const offerColumns: ColumnDef<OfferRow>[] = [
  { accessorKey: 'name', header: 'Позиция', cell: ({ row }) => <strong>{row.original.name}</strong> },
  { accessorKey: 'supplier', header: 'Поставщик' },
  { accessorKey: 'pack_kg', header: 'Фасовка', cell: ({ row }) => `${row.original.pack_kg} кг` },
  { accessorKey: 'price_rub_per_kg', header: 'Цена за кг', cell: ({ row }) => {
    const { price_kind, price_rub_per_kg } = row.original
    return <Badge variant="secondary">{price_rub_per_kg == null ? 'По запросу' : `${price_kind === 'from' ? 'от ' : ''}${rub.format(price_rub_per_kg)} ₽`}</Badge>
  } },
  { accessorKey: 'terms', header: 'Условия', cell: ({ row }) => row.original.terms || (priceTerms[row.original.price_kind] ?? 'Уточнить') },
  { id: 'source', header: 'Источник', cell: ({ row }) => <Source href={row.original.source_url} /> },
]

function Source({ href }: { href: string }) {
  return <a className="source" href={href} target="_blank" rel="noreferrer">Открыть ↗</a>
}

function CatalogTable<T>({ rows, columns, query }: { rows: T[]; columns: ColumnDef<T>[]; query: string }) {
  const table = useReactTable({
    data: rows, columns,
    state: { globalFilter: query },
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getSortedRowModel: getSortedRowModel(),
  })
  return <div className="table-frame"><Table>
    <TableHeader>{table.getHeaderGroups().map(group => <TableRow key={group.id}>{group.headers.map(header => {
      const sort = header.column.getIsSorted()
      return <TableHead key={header.id} aria-sort={sort === 'asc' ? 'ascending' : sort === 'desc' ? 'descending' : 'none'}>
        {header.column.getCanSort() ? <button className="sort" type="button" onClick={header.column.getToggleSortingHandler()}>
          {flexRender(header.column.columnDef.header, header.getContext())} <span aria-hidden="true">{sort === 'asc' ? '↑' : sort === 'desc' ? '↓' : '↕'}</span>
        </button> : flexRender(header.column.columnDef.header, header.getContext())}
      </TableHead>
    })}</TableRow>)}</TableHeader>
    <TableBody>{table.getRowModel().rows.length ? table.getRowModel().rows.map(row =>
      <TableRow key={row.id}>{row.getVisibleCells().map(cell =>
        <TableCell key={cell.id}>{flexRender(cell.column.columnDef.cell, cell.getContext())}</TableCell>,
      )}</TableRow>,
    ) : <TableRow><TableCell colSpan={columns.length}>Ничего не найдено</TableCell></TableRow>}</TableBody>
  </Table></div>
}

export default function App() {
  const { suppliers, offers, pending, error, load } = useUnit({ suppliers: $suppliers, offers: $offers, pending: $pending, error: $error, load: opened })
  const [tab, setTab] = useState<'suppliers' | 'products' | 'lists'>('suppliers')
  const [query, setQuery] = useState('')
  useEffect(() => { load() }, [load])
  const names = new Map(suppliers.map(supplier => [supplier.inn, supplier.name]))
  const rows = offers.map(offer => ({ ...offer, supplier: names.get(offer.supplier_inn) || offer.supplier_inn }))
  const [productSelection, setProductSelection] = useState(emptyProductSelection)
  const productResults = filterOffers(rows, query, productSelection)
  const supplierOptions = productResults.suppliers.some(option => option.inn === productSelection.supplier) || !productSelection.supplier
    ? productResults.suppliers
    : [...productResults.suppliers, { inn: productSelection.supplier, name: names.get(productSelection.supplier) ?? productSelection.supplier }]
  const packOptions = !productSelection.pack || productResults.packs.includes(productSelection.pack)
    ? productResults.packs
    : [...productResults.packs, productSelection.pack]
  const isSuppliers = tab === 'suppliers'
  const [selection, setSelection] = useState(emptySelection)
  const filters = useSupplierFilters(isSuppliers, query, selection, setSelection)
  const visibleSelection = filters.result?.selected ?? selection
  const filteredSuppliers = filters.result?.suppliers ?? []
  const pagePending = isSuppliers ? filters.pending : pending
  const pageError = isSuppliers ? filters.error : error
  const deliveries: Record<string, string> = { confirmed: 'Условия опубликованы', on_request: 'По запросу', unverified: 'Не подтверждена' }
  const isLists = tab === 'lists'

  return <div className="workspace">
    <aside><div className="brand"><span>G</span> Goulash</div>
      <nav aria-label="Каталог">
        <button aria-current={isSuppliers ? 'page' : undefined} onClick={() => { setTab('suppliers'); setQuery('') }}>Поставщики</button>
        <button aria-current={tab === 'products' ? 'page' : undefined} onClick={() => { setTab('products'); setQuery('') }}>Товары</button>
      <button aria-current={isLists ? 'page' : undefined} onClick={() => setTab('lists')}>Мои списки</button>
      </nav>
    </aside>
    <main>{isLists ? <Lists /> : <>
      <header><h1>{isSuppliers ? 'Поставщики' : 'Товары'}</h1>
        {!pagePending && !pageError && <span className="count">{isSuppliers ? `Найдено поставщиков: ${filteredSuppliers.length}` : `Предложений: ${productResults.rows.length}`}</span>}
      </header>
      <div className="toolbar"><Input type="search" aria-label="Поиск по каталогу" placeholder={isSuppliers ? 'Название или ИНН' : 'Товар или поставщик'} value={query} onChange={event => setQuery(event.target.value)} /></div>
      {isSuppliers && filters.result && <div className="supplier-filters" aria-label="Фильтры поставщиков">
        <label>Товар<select value={visibleSelection.product} onChange={event => setSelection({ ...visibleSelection, product: event.target.value })}>
          <option value="">Все товары</option>
          {[...new Set([...filters.result.facets.product, visibleSelection.product].filter(Boolean))].map(product => <option key={product} value={product}>{product}</option>)}
        </select></label>
        <label>Фасовка<select value={visibleSelection.pack_kg} onChange={event => setSelection({ ...visibleSelection, pack_kg: Number(event.target.value) })}>
          <option value={0}>Любая</option>
          {[...new Set([...filters.result.facets.pack_kg, visibleSelection.pack_kg].filter(Boolean))].map(pack => <option key={pack} value={pack}>{pack} кг</option>)}
        </select></label>
        <label>Доставка<select value={visibleSelection.delivery} onChange={event => setSelection({ ...visibleSelection, delivery: event.target.value })}>
          <option value="">Любая</option>
          {[...new Set([...filters.result.facets.delivery, visibleSelection.delivery].filter(Boolean))].map(status => <option key={status} value={status}>{deliveries[status] ?? status}</option>)}
        </select></label>
        <Button variant="outline" onClick={() => setSelection(emptySelection)}>Сбросить фильтры</Button>
      </div>}
      {!isSuppliers && !pagePending && !pageError && <div className="supplier-filters" aria-label="Фильтры товаров">
        <label>Поставщик<select value={productSelection.supplier} onChange={event => setProductSelection({ ...productSelection, supplier: event.target.value })}>
          <option value="">Все поставщики</option>
          {supplierOptions.map(option => <option key={option.inn} value={option.inn}>{option.name}</option>)}
        </select></label>
        <label>Фасовка<select value={productSelection.pack} onChange={event => setProductSelection({ ...productSelection, pack: Number(event.target.value) })}>
          <option value={0}>Любая</option>
          {packOptions.map(pack => <option key={pack} value={pack}>{pack} кг</option>)}
        </select></label>
        <Button variant="outline" onClick={() => setProductSelection(emptyProductSelection)}>Сбросить фильтры</Button>
      </div>}
      {pagePending ? <p role="status">Загружаем каталог…</p> : pageError ? <div role="alert" className="problem"><p>Не удалось загрузить каталог.</p><Button onClick={() => isSuppliers ? filters.retry() : load()}>Повторить</Button></div> :
        isSuppliers ? <CatalogTable key="suppliers" rows={filteredSuppliers} columns={supplierColumns} query="" /> :
          <CatalogTable key="products" rows={productResults.rows} columns={offerColumns} query="" />}
    </>}</main>
  </div>
}
