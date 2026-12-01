import { useEffect, useState } from 'react'
import { NavLink, Outlet } from 'react-router'
import { useUnit } from 'effector-react'
import { flexRender, getCoreRowModel, getFilteredRowModel, getSortedRowModel, useReactTable } from '@tanstack/react-table'
import type { ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { $error, $offers, $pending, $suppliers, opened } from './catalog'
import type { Supplier } from './catalog'
import { emptySelection, useSupplierFilters } from './supplierFilters'
import { emptyProductSelection, filterOffers } from './productFilters'
import { FilterCombobox } from './FilterCombobox'
import { FollowButton } from './SupplierFollow'
import { loadFollows } from './follows'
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
  { id: 'follow', header: 'Отслеживание', cell: ({ row }) => <FollowButton inn={row.original.inn} /> },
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

export function CatalogScreen({ section }: { section: 'suppliers' | 'products' }) {
  const { suppliers, offers, pending, error, load } = useUnit({ suppliers: $suppliers, offers: $offers, pending: $pending, error: $error, load: opened })
  const [query, setQuery] = useState('')
  const names = new Map(suppliers.map(supplier => [supplier.inn, supplier.name]))
  const rows = offers.map(offer => ({ ...offer, supplier: names.get(offer.supplier_inn) || offer.supplier_inn }))
  const [productSelection, setProductSelection] = useState(emptyProductSelection)
  const productResults = filterOffers(rows, query, productSelection)
  const isSuppliers = section === 'suppliers'
  const [selection, setSelection] = useState(emptySelection)
  const filters = useSupplierFilters(isSuppliers, query, selection, setSelection)
  const visibleSelection = selection
  const filteredSuppliers = filters.result?.suppliers ?? []
  const pagePending = isSuppliers ? filters.pending : pending
  const pageError = isSuppliers ? filters.error : error
  const deliveries: Record<string, string> = { confirmed: 'Условия опубликованы', on_request: 'По запросу', unverified: 'Не подтверждена' }

  return <>
      <header><h1>{isSuppliers ? 'Поставщики' : 'Товары'}</h1>
        {!pagePending && !pageError && <span className="count">{isSuppliers ? `Найдено поставщиков: ${filteredSuppliers.length}` : `Предложений: ${productResults.rows.length}`}</span>}
      </header>
      <div className="toolbar"><Input type="search" aria-label="Поиск по каталогу" placeholder={isSuppliers ? 'Название или ИНН' : 'Товар или поставщик'} value={query} onChange={event => setQuery(event.target.value)} /></div>
      {isSuppliers && filters.result && <div className="supplier-filters" aria-label="Фильтры поставщиков">
        <FilterCombobox label="Товар" options={filters.result.facets.product} value={visibleSelection.product} onChange={product => setSelection({ ...visibleSelection, product })} />
        <FilterCombobox label="Фасовка" options={filters.result.facets.pack_kg} value={visibleSelection.pack_kg} format={pack => `${pack} кг`} onChange={pack_kg => setSelection({ ...visibleSelection, pack_kg })} />
        <FilterCombobox label="Доставка" options={filters.result.facets.delivery} value={visibleSelection.delivery} format={status => deliveries[status] ?? status} onChange={delivery => setSelection({ ...visibleSelection, delivery })} />
        <Button variant="outline" onClick={() => setSelection(emptySelection)}>Сбросить фильтры</Button>
      </div>}
      {!isSuppliers && !pagePending && !pageError && <div className="supplier-filters" aria-label="Фильтры товаров">
        <FilterCombobox label="Поставщик" options={productResults.suppliers.map(option => option.inn)} value={productSelection.supplier} format={inn => names.get(inn) ?? inn} onChange={supplier => setProductSelection({ ...productSelection, supplier })} />
        <FilterCombobox label="Фасовка" options={productResults.packs} value={productSelection.pack} format={pack => `${pack} кг`} onChange={pack => setProductSelection({ ...productSelection, pack })} />
        <Button variant="outline" onClick={() => setProductSelection(emptyProductSelection)}>Сбросить фильтры</Button>
      </div>}
      {pagePending ? <p role="status">Загружаем каталог…</p> : pageError ? <div role="alert" className="problem"><p>Не удалось загрузить каталог.</p><Button onClick={() => isSuppliers ? filters.retry() : load()}>Повторить</Button></div> :
        isSuppliers ? <CatalogTable key="suppliers" rows={filteredSuppliers} columns={supplierColumns} query="" /> :
          <CatalogTable key="products" rows={productResults.rows} columns={offerColumns} query="" />}
  </>
}

export default function App() {
  const { load, follows } = useUnit({ load: opened, follows: loadFollows })
  useEffect(() => { load(); void follows().catch(() => undefined) }, [load, follows])

  return <div className="workspace">
    <aside><div className="brand"><span>G</span> Goulash</div>
      <nav aria-label="Каталог">
        <NavLink to="/" end>Главная</NavLink>
        <NavLink to="/suppliers">Поставщики</NavLink>
        <NavLink to="/products">Товары</NavLink>
        <NavLink to="/parsing">Прогресс парсинга</NavLink>
      </nav>
    </aside>
    <main><Outlet /></main>
  </div>
}
