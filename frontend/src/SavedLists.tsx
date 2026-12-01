import { useEffect, useState } from 'react'
import { useUnit } from 'effector-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { $products } from './catalog'
import { $comparison, $lists, $listsBusy, $listsError, closeComparison, compare, deleteItem, listsOpened, saveItem, saveList } from './lists'
import ListUpdates from './ListUpdates'
import type { Criteria, Item, SavedList } from './lists'

const defaults: Criteria = { city: 'Москва', allow_pickup: false, allow_unconfirmed: true, require_documents: false }
const reasons: Record<string, string> = {
  quantity_outside_terms: 'Объём вне условий поставщика',
  pickup: 'Подходит при самовывозе',
  delivery_unconfirmed: 'Доставка требует уточнения',
  minimum_unconfirmed: 'Минимальная партия неизвестна',
  documents_unconfirmed: 'Документы нужно уточнить',
}
const money = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 })

function CriteriaFields({ value, change }: { value: Criteria; change: (criteria: Criteria) => void }) {
  return <div className="criteria">
    <label>Город доставки<Input value={value.city} onChange={event => change({ ...value, city: event.target.value })} /></label>
    {([
      ['allow_pickup', 'Допустить самовывоз'],
      ['allow_unconfirmed', 'Показывать предложения, которые нужно уточнить'],
      ['require_documents', 'Требовать документы'],
    ] as const).map(([key, title]) => <label key={key} className="check"><input type="checkbox" checked={value[key]} onChange={event => change({ ...value, [key]: event.target.checked })} />{title}</label>)}
  </div>
}

export default function Lists() {
  const { lists, products, busy, error, load, save, savePosition, remove, open, close, panel } = useUnit({
    lists: $lists, products: $products, busy: $listsBusy, error: $listsError, load: listsOpened,
    save: saveList, savePosition: saveItem, remove: deleteItem, open: compare, close: closeComparison, panel: $comparison,
  })
  const [selectedID, setSelectedID] = useState<number>()
  const [draft, setDraft] = useState<{ id?: number; name: string; criteria: Criteria }>()
  const [position, setPosition] = useState<Omit<Item, 'id'> & { id?: number }>()
  const [submitError, setSubmitError] = useState('')
  useEffect(() => { load(); return () => close() }, [load, close])
  const active = lists.find(list => list.id === selectedID) ?? lists[0]
  const panelItem = lists.find(list => list.id === panel.request?.listID)?.items?.find(item => item.id === panel.request?.itemID)
  const panelProduct = products.find(product => product.id === panelItem?.product_id)
  const selectedProduct = products.find(product => product.id === position?.product_id)

  function edit(list?: SavedList) {
    setSubmitError('')
    setDraft(list ? { id: list.id, name: list.name, criteria: list.criteria } : { name: '', criteria: defaults })
  }

  return <>
    <header><h1>Мои списки</h1><Button onClick={() => edit()}>Новый список</Button></header>
    {error && <p role="alert">Запрос не выполнен. <Button variant="outline" onClick={() => load()}>Повторить загрузку</Button></p>}
    {busy && <p role="status">Обновляем списки…</p>}
    {submitError && <p role="alert">{submitError}</p>}
    {draft && <form className="list-form" onSubmit={async event => {
      event.preventDefault()
      try {
        const { id, ...input } = draft
        const saved = await save({ id, input })
        setSelectedID(saved.id)
        setDraft(undefined)
        setPosition(undefined)
        setSubmitError('')
      } catch {
        setSubmitError('Не удалось сохранить список.')
      }
    }}>
      <label>Название<Input required value={draft.name} onChange={event => setDraft({ ...draft, name: event.target.value })} /></label>
      <CriteriaFields value={draft.criteria} change={criteria => setDraft({ ...draft, criteria })} />
      <div className="list-actions"><Button type="submit" disabled={busy}>Сохранить</Button><Button type="button" variant="outline" onClick={() => setDraft(undefined)}>Отмена</Button></div>
    </form>}
    {!active && !busy && !draft && <p className="list-empty">Создайте список, чтобы сравнить предложения по нужным объёмам и условиям доставки.</p>}
    {active && <section className="list-section" aria-label="Сохранённые позиции">
      <div className="list-actions">
        <label>Список<select value={active.id} onChange={event => { setSelectedID(Number(event.target.value)); setPosition(undefined) }}>
          {lists.map(list => <option key={list.id} value={list.id}>{list.name}</option>)}
        </select></label>
        <Button variant="outline" onClick={() => edit(active)}>Критерии списка</Button>
      </div>
      <p className="count">{active.criteria.city || 'Город не указан'} · {(active.items ?? []).length} поз.</p>
      {(active.items ?? []).map(item => {
        const product = products.find(product => product.id === item.product_id)
        return <div className="list-item" key={item.id}>
          <button className="item-open" onClick={() => open({ listID: active.id, itemID: item.id })}>
            <strong>{product?.name ?? item.product_id}</strong><span>{item.quantity_kg} кг · Сравнить предложения →</span>
          </button>
          <Button variant="outline" onClick={() => setPosition(item)}>Изменить</Button>
          <Button variant="ghost" disabled={busy} onClick={() => { void remove({ listID: active.id, itemID: item.id }).catch(() => undefined) }}>Удалить</Button>
        </div>
      })}
      <Button variant="outline" disabled={!products.length} onClick={() => setPosition({ product_id: products[0].id, quantity_kg: products[0].pack_kg })}>Добавить товар</Button>
      {position && <form className="list-form" onSubmit={async event => {
        event.preventDefault()
        try {
          const { product_id, quantity_kg, criteria } = position
          await savePosition({ listID: active.id, item: { product_id, quantity_kg, criteria } })
          setPosition(undefined)
          setSubmitError('')
        } catch {
          setSubmitError('Не удалось сохранить позицию. Проверьте объём и фасовку.')
        }
      }}>
        <label>Товар<select disabled={position.id !== undefined} value={position.product_id} onChange={event => {
          const product = products.find(product => product.id === event.target.value)
          if (product) setPosition({ ...position, product_id: product.id, quantity_kg: product.pack_kg })
        }}>{products.map(product => <option key={product.id} value={product.id}>{product.name} · {product.pack_kg} кг</option>)}</select></label>
        <label>Объём, кг<Input type="number" required min={selectedProduct?.pack_kg ?? 1} step={selectedProduct?.pack_kg ?? 1} value={position.quantity_kg || ''} onChange={event => setPosition({ ...position, quantity_kg: Number(event.target.value) })} /></label>
        <label className="check"><input type="checkbox" checked={!!position.criteria} onChange={event => setPosition({ ...position, criteria: event.target.checked ? active.criteria : undefined })} />Свои критерии для позиции</label>
        {position.criteria && <CriteriaFields value={position.criteria} change={criteria => setPosition({ ...position, criteria })} />}
        <div className="list-actions"><Button type="submit" disabled={busy}>Сохранить позицию</Button><Button type="button" variant="outline" onClick={() => setPosition(undefined)}>Отмена</Button></div>
      </form>}
    </section>}
    {active && <ListUpdates key={active.id} list={active} />}
    <Sheet open={panel.request !== null} onOpenChange={value => { if (!value) close() }}>
      <SheetContent className="comparison-sheet">
        <SheetHeader><SheetTitle>{panelProduct?.name ?? 'Сравнение предложений'}</SheetTitle>
          <SheetDescription>Потребность {panelItem?.quantity_kg ?? panel.data?.quantity_kg ?? '—'} кг</SheetDescription></SheetHeader>
        {panel.pending && <p role="status">Проверяем предложения…</p>}
        {panel.error && <p role="alert">Не удалось загрузить предложения. <Button onClick={() => { if (panel.request) open(panel.request) }}>Повторить</Button></p>}
        {panel.data && <div className="comparison-body">
          {([['Подходящие предложения', panel.data.offers], ['Исключённые предложения', panel.data.excluded]] as const).map(([title, rows]) =>
            <section key={title}><h3>{title}</h3>
              {rows.length ? <div className="comparison-scroll"><table><thead><tr><th>Поставщик</th><th>Цена за кг</th><th>Условия</th><th>Контакт</th></tr></thead><tbody>
                {rows.map(({ offer, supplier, match }) => <tr key={`${offer.supplier_inn}:${offer.id}`}>
                  <td><strong>{supplier.name || offer.supplier_inn}</strong><br /><a href={offer.source_url} target="_blank" rel="noreferrer">Источник ↗</a></td>
                  <td>{offer.price_rub_per_kg == null ? 'По запросу' : `${offer.price_kind === 'from' ? 'от ' : ''}${money.format(offer.price_rub_per_kg)} ₽`}</td>
                  <td>{match.reasons.map(reason => reasons[reason] ?? reason).join('. ')}{supplier.delivery_terms && <p>{supplier.delivery_terms}</p>}{offer.terms && <p>{offer.terms}</p>}</td>
                  <td>{supplier.email ? <a href={`mailto:${supplier.email}`}>{supplier.email}</a> : supplier.phone ? <a href={`tel:${supplier.phone}`}>{supplier.phone}</a> : '—'}</td>
                </tr>)}
              </tbody></table></div> : <p>Нет предложений</p>}
            </section>,
          )}
        </div>}
      </SheetContent>
    </Sheet>
  </>
}
