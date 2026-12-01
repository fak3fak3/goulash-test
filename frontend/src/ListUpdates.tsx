import { useEffect, useState } from 'react'
import { useUnit } from 'effector-react'
import { Button } from '@/components/ui/button'
import { $products, $suppliers } from './catalog'
import { compare } from './lists'
import type { SavedList } from './lists'
import { $updates, refreshUpdates } from './updates'

const formatPrice = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 })
const formatDate = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' })

export default function ListUpdates({ list }: { list: SavedList }) {
  const { updates, refresh, open, products, suppliers } = useUnit({
    updates: $updates, refresh: refreshUpdates, open: compare, products: $products, suppliers: $suppliers,
  })
  const key = `goulash:list-updates:v1:${list.id}`
  const [since, setSince] = useState(() => {
    try {
      const saved = localStorage.getItem(key)
      if (saved && Number.isFinite(Date.parse(saved))) return saved
    } catch { /* Updates are still available when browser storage is disabled. */ }
    return new Date(Date.now() - 7 * 86400_000).toISOString()
  })
  const state = updates[list.id]
  useEffect(() => { refresh({ listID: list.id, since }) }, [list, since, refresh])

  function markRead() {
    if (!state?.data.length) return
    const latest = state.data[0].offer.observed_at
    try { localStorage.setItem(key, latest) } catch { /* Continue with the in-memory timestamp. */ }
    setSince(latest)
  }

  return <section className="list-updates" aria-label="Обновления списка">
    <div className="list-actions">
      <h2>Обновления</h2>
      <Button variant="outline" size="sm" disabled={state?.pending} onClick={() => refresh({ listID: list.id, since })}>Обновить</Button>
      {!!state?.data.length && <Button variant="ghost" size="sm" onClick={markRead}>Отметить прочитанным</Button>}
    </div>
    {state?.pending && <p role="status">Загружаем обновления…</p>}
    {state?.error && <p role="alert">Не удалось загрузить обновления.</p>}
    {state && !state.pending && !state.error && !state.data.length && <p className="count">Новых событий нет.</p>}
    {state?.data.map(({ item_id, type, offer, previous_price_rub_per_kg: oldPrice }, index) => {
      const item = list.items?.find(item => item.id === item_id)
      if (!item) return null
      const product = products.find(product => product.id === item.product_id)
      const supplier = suppliers.find(supplier => supplier.inn === offer.supplier_inn)
      const newPrice = offer.price_rub_per_kg
      const headline = type === 'price_changed' && oldPrice != null && newPrice != null
        ? `${formatPrice.format(oldPrice)} → ${formatPrice.format(newPrice)} ₽/кг`
        : 'Новое предложение'
      return <article className="update-row" key={`${item_id}:${offer.supplier_inn}:${offer.id}:${offer.observed_at}:${index}`}>
        <div>
          <strong>{headline}</strong>
          <p>{product?.name ?? item.product_id} · {supplier?.name ?? offer.supplier_inn}</p>
          <span className="count">{formatDate.format(new Date(offer.observed_at))}</span>{' · '}
          <a className="source" href={offer.source_url} target="_blank" rel="noreferrer">Источник ↗</a>
        </div>
        <Button variant="outline" size="sm" onClick={() => open({ listID: list.id, itemID: item_id })}>Сравнить</Button>
      </article>
    })}
  </section>
}
