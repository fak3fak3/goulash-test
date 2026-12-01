import { useState } from 'react'
import { useUnit } from 'effector-react'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { $suppliers } from './catalog'
import { $followError, $follows, changeFollow, loadFollows, readFollow } from './follows'

export function FollowButton({ inn }: { inn: string }) {
  const { follows, change, busy } = useUnit({ follows: $follows, change: changeFollow, busy: changeFollow.pending })
  const following = follows.some(item => item.inn === inn)
  return <Button size="sm" variant="outline" aria-pressed={following} disabled={busy}
    onClick={() => { void change({ inn, follow: !following }).catch(() => undefined) }}>
    {following ? 'Отслеживается' : 'Отслеживать'}
  </Button>
}

export function TrackedSuppliers() {
  const { follows, suppliers, error, load, read } = useUnit({
    follows: $follows, suppliers: $suppliers, error: $followError, load: loadFollows, read: readFollow,
  })
  const [selected, setSelected] = useState('')
  const active = follows.find(item => item.inn === selected)
  const name = (inn: string) => suppliers.find(supplier => supplier.inn === inn)?.name ?? inn
  const supplier = suppliers.find(supplier => supplier.inn === selected)
  return <section className="home-section">
    <div className="list-actions"><h2>Отслеживаемые поставщики</h2>
      <Button variant="outline" size="sm" onClick={() => { void load().catch(() => undefined) }}>Обновить</Button></div>
    {error && <p role="alert">Не удалось обновить отслеживание.</p>}
    {!follows.length && <p className="count">Добавьте поставщика из каталога или из сравнения предложений.</p>}
    {follows.map(item => <button className="home-row" key={item.inn} onClick={() => setSelected(item.inn)}>
      <strong>{name(item.inn)}</strong>
      <span>{item.changes.at(-1)?.current.terms || 'Условия поставщика'}</span>
      {!!item.changes.length && <span className="update-badge">{item.changes.length} новых</span>}
    </button>)}
    <Sheet open={!!active} onOpenChange={open => { if (!open) setSelected('') }}>
      <SheetContent className="comparison-sheet">
        <SheetHeader><SheetTitle>{name(selected)}</SheetTitle><SheetDescription>Условия и история поставщика</SheetDescription></SheetHeader>
        {active && <div className="list-panel-body">
          {supplier?.delivery_terms && <p>{supplier.delivery_terms}</p>}
          <FollowButton inn={active.inn} />
          {!active.changes.length && <p>Новых изменений нет.</p>}
          {[...active.changes].reverse().map(({ previous, current }, index) => <article className="update-row" key={`${current.observed_at}:${index}`}>
            <div><strong>Изменились условия доставки</strong>
              <p>Было: {previous.terms || previous.status || '—'}</p><p>Стало: {current.terms || current.status || '—'}</p>
              <a href={current.source_url} target="_blank" rel="noreferrer">Источник ↗</a></div>
          </article>)}
          {!!active.changes.length && <Button variant="outline" onClick={() => {
            const latest = active.changes.at(-1)
            if (latest) void read({ inn: active.inn, seen_at: latest.current.observed_at }).catch(() => undefined)
          }}>Отметить прочитанным</Button>}
        </div>}
      </SheetContent>
    </Sheet>
  </section>
}
