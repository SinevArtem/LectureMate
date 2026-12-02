import { useEffect, useState } from 'react'
import { BookOpen, Search } from 'lucide-react'
import { TaskListItem } from '../components/library/TaskListItem'
import { difficultyLabel, difficultyOrder, fetchTaskPage, type Task } from '../data/quadratics'

const pageSize = 24

export function LibraryPage() {
  const [query, setQuery] = useState('')
  const [difficulty, setDifficulty] = useState('')
  const [offset, setOffset] = useState(0)
  const [loaded, setLoaded] = useState<{ key: string; tasks: Task[]; hasMore: boolean; error?: string }>()
  const key = JSON.stringify([difficulty, query, offset])
  const page = loaded?.key === key ? loaded : undefined

  useEffect(() => {
    const request = new AbortController()
    fetchTaskPage(difficulty, query, offset, request.signal).then(
      (data) => {
        if (!request.signal.aborted) setLoaded({ key, ...data })
      },
      (error: Error) => {
        if (!request.signal.aborted) setLoaded({ key, tasks: [], hasMore: false, error: error.message })
      },
    )
    return () => request.abort()
  }, [difficulty, key, offset, query])

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
      <header className="flex items-start gap-4">
        <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-accent/15">
          <BookOpen className="h-6 w-6 text-accent" />
        </div>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Квадратные уравнения</h1>
          <p className="mt-1 text-muted">Выберите уравнение и проверьте дискриминант на доске.</p>
        </div>
      </header>

      <div className="mt-6 flex flex-wrap gap-3">
        <label className="relative min-w-52 flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
          <input
            type="search"
            aria-label="Поиск по уравнению"
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setOffset(0)
            }}
            placeholder="Найти уравнение"
            className="w-full rounded-xl border border-border bg-surface py-2 pl-9 pr-3 text-sm text-text outline-none focus:border-accent/60"
          />
        </label>
        <select
          aria-label="Сложность"
          value={difficulty}
          onChange={(event) => {
            setDifficulty(event.target.value)
            setOffset(0)
          }}
          className="rounded-xl border border-border bg-surface px-3 py-2 text-sm text-text"
        >
          <option value="">Любая сложность</option>
          {difficultyOrder.map((level) => <option key={level} value={level}>{difficultyLabel[level]}</option>)}
        </select>
      </div>

      <section className="mt-4 space-y-3">
        {!page && <p role="status" className="text-muted">Загружаем каталог…</p>}
        {page?.error && <p role="alert" className="text-rose-300">{page.error}</p>}
        {page && !page.error && !page.tasks.length && <p className="text-muted">Уравнения не найдены.</p>}
        {page?.tasks.map((task) => <TaskListItem key={task.id} task={task} />)}
      </section>

      {(offset > 0 || page?.hasMore) && (
        <nav aria-label="Страницы каталога" className="mt-4 flex items-center justify-center gap-4 text-sm">
          <button type="button" disabled={offset === 0} onClick={() => setOffset(offset - pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Назад</button>
          <span className="text-muted">Страница {offset / pageSize + 1}</span>
          <button type="button" disabled={!page?.hasMore} onClick={() => setOffset(offset + pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Далее</button>
        </nav>
      )}
    </div>
  )
}
