import { createEffect, createStore } from 'effector'
import { useUnit } from 'effector-react'
import { useEffect } from 'react'
import { CircleAlert, Clock3, Database, RefreshCw, Sparkles } from 'lucide-react'
import { Alert, AlertDescription } from './components/ui/alert'
import { Badge } from './components/ui/badge'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from './components/ui/card'
import { Progress, ProgressLabel, ProgressValue } from './components/ui/progress'
import { Skeleton } from './components/ui/skeleton'

type Progress = {
  ready: boolean
  model: string
  collected: number
  suppliers: number
  processed: number
  pending: number
  last_collected_at: string | null
  last_processed_at: string | null
}

const loadProgress = createEffect(async (signal: AbortSignal): Promise<Progress> => {
  const response = await fetch('/api/parsing/progress', { signal, cache: 'no-store' })
  if (!response.ok) throw new Error('Не удалось получить прогресс')
  return response.json()
})

const $progress = createStore<Progress | null>(null).on(loadProgress.doneData, (_, data) => data)
const $error = createStore(false)
  .on(loadProgress.fail, (previous, { params }) => params.aborted ? previous : true)
  .reset(loadProgress.done)

const date = (value: string | null) => value ? new Date(value).toLocaleString('ru-RU') : '—'

export default function ParsingProgress() {
  const { progress, error, load } = useUnit({ progress: $progress, error: $error, load: loadProgress })

  useEffect(() => {
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout>
    const poll = async () => {
      await load(controller.signal).catch(() => undefined)
      if (!controller.signal.aborted) timer = setTimeout(poll, 5000)
    }
    void poll()
    return () => { controller.abort(); clearTimeout(timer) }
  }, [load])

  const percent = progress?.collected ? Math.round(progress.processed / progress.collected * 100) : 0

  return <section className="mx-auto grid max-w-6xl gap-7">
    <header className="items-center justify-between border-b border-[#dfe4db] pb-5">
      <h1>Прогресс парсинга</h1>
      <Badge variant="outline" className="h-7 gap-1.5 border-[#dfe4db] bg-white px-3 text-[#516454]">
        <RefreshCw aria-hidden="true" /> Обновление каждые 5 с
      </Badge>
    </header>
    {error && <Alert variant="destructive" role="status">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>Не удалось обновить данные. Повторяем запрос.</AlertDescription>
    </Alert>}
    {!progress && !error && <div role="status" aria-label="Загрузка прогресса" className="grid gap-5 lg:grid-cols-2">
      <Skeleton className="h-72 rounded-2xl bg-[#e7ebe3]" />
      <Skeleton className="h-72 rounded-2xl bg-[#e7ebe3]" />
    </div>}
    {progress && !progress.ready && <Alert>
      <CircleAlert aria-hidden="true" />
      <AlertDescription>Таблицы скраппера ещё не созданы.</AlertDescription>
    </Alert>}
    {progress?.ready && <div className="grid min-w-0 gap-5 lg:grid-cols-2">
      <Card className="min-w-0 rounded-2xl shadow-sm ring-[#dfe4db]">
        <CardHeader>
          <div className="mb-2 grid size-11 place-items-center rounded-xl bg-[#e9f1e7] text-[#315d42]">
            <Database className="size-5" aria-hidden="true" />
          </div>
          <CardTitle className="text-xl">Сбор карточек</CardTitle>
          <CardDescription>«О Партнёре» · Владимир</CardDescription>
        </CardHeader>
        <CardContent className="grow">
          <dl className="grid grid-cols-2 gap-3">
            <div className="flex flex-col-reverse gap-1 rounded-xl bg-[#f3f5ef] p-4">
              <dt className="text-sm text-[#526254]">Версий карточек</dt>
              <dd className="text-4xl font-semibold tracking-tight tabular-nums">{progress.collected}</dd>
            </div>
            <div className="flex flex-col-reverse gap-1 rounded-xl bg-[#f3f5ef] p-4">
              <dt className="text-sm text-[#526254]">Поставщиков</dt>
              <dd className="text-4xl font-semibold tracking-tight tabular-nums">{progress.suppliers}</dd>
            </div>
          </dl>
        </CardContent>
        <CardFooter className="flex-wrap gap-x-2 gap-y-1 border-t border-[#e6ebe2] text-xs text-[#526254]">
          <Clock3 className="size-4" aria-hidden="true" /> Последняя карточка · {date(progress.last_collected_at)}
        </CardFooter>
      </Card>
      <Card className="min-w-0 rounded-2xl shadow-sm ring-[#dfe4db]">
        <CardHeader>
          <div className="mb-2 grid size-11 place-items-center rounded-xl bg-[#edf3d8] text-[#4c602a]">
            <Sparkles className="size-5" aria-hidden="true" />
          </div>
          <CardTitle className="text-xl">Обработка Qwen</CardTitle>
          <CardDescription className="wrap-anywhere">{progress.model}</CardDescription>
        </CardHeader>
        <CardContent className="grid grow content-start gap-4">
          <p className="text-4xl font-semibold tracking-tight tabular-nums">
            {progress.processed} <span className="text-xl font-medium text-[#526254]">из {progress.collected}</span>
          </p>
          <Progress value={percent} className="[&_[data-slot=progress-track]]:h-2 [&_[data-slot=progress-track]]:bg-[#edf1e8] [&_[data-slot=progress-indicator]]:bg-[#487653]">
            <ProgressLabel>Обработано</ProgressLabel>
            <ProgressValue />
          </Progress>
          <Badge variant="secondary" className="h-auto whitespace-normal bg-[#f3f5ef] px-2.5 py-1 text-[#526254]">
            Ожидают обработки или повтора · {progress.pending}
          </Badge>
        </CardContent>
        <CardFooter className="flex-wrap gap-x-2 gap-y-1 border-t border-[#e6ebe2] text-xs text-[#526254]">
          <Clock3 className="size-4" aria-hidden="true" /> Последний результат · {date(progress.last_processed_at)}
        </CardFooter>
      </Card>
    </div>}
  </section>
}
