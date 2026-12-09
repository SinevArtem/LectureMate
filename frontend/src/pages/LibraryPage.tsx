import { useEffect, useState } from 'react'
import { BookOpen, Search } from 'lucide-react'
import { Link, useSearchParams } from 'react-router-dom'
import { TaskListItem } from '../components/library/TaskListItem'
import { difficultyLabel, difficultyOrder, fetchTaskPage, ogeTopicLabel, taskKindLabel, topicsByKind, type OgeTopic, type Task, type TaskKind } from '../data/tasks'

const pageSize = 24
const sections = ['quadratic', 'oge6', 'oge7', 'oge8', 'oge9', 'oge10', 'oge11', 'oge12', 'oge13', 'oge14'] as const
const sectionDescription: Partial<Record<TaskKind, string>> = {
  oge7: 'Числовые неравенства и координатная прямая',
  oge8: 'Числа, вычисления и алгебраические выражения · Степени и корни',
  oge9: 'Линейные и квадратные уравнения',
  oge10: 'Статистика и вероятности',
  oge11: 'Графики функций и соответствие формулам',
  oge12: 'Расчёты по формулам из практики',
  oge13: 'Неравенства и системы неравенств',
  oge14: 'Арифметическая и геометрическая прогрессии',
}

export function LibraryPage() {
  const [params] = useSearchParams()
  const kind = sections.find((section) => section === params.get('section')) ?? 'quadratic'

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
      <header className="flex items-center gap-4">
        <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-accent/15">
          <BookOpen className="h-6 w-6 text-accent" />
        </div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Библиотека задач</h1>
      </header>

      <nav aria-label="Разделы библиотеки" className="mt-6 flex flex-wrap gap-2">
        {sections.map((section) => (
          <Link key={section} to={section === 'quadratic' ? '/library' : '/library?section=' + section} aria-current={section === kind ? 'page' : undefined}
            className={`control-feedback rounded-xl border px-3 py-2 text-sm font-medium ${section === kind
              ? 'border-accent/50 bg-accent/15 text-accent'
              : 'border-border bg-surface text-muted hover:bg-surface-2 hover:text-text'}`}>
            {section === 'quadratic' ? 'Квадратные уравнения' : taskKindLabel[section]}
          </Link>
        ))}
      </nav>

      <CatalogList key={kind} kind={kind} />
    </div>
  )
}

function CatalogList({ kind }: { kind: TaskKind }) {
  const [query, setQuery] = useState('')
  const [difficulty, setDifficulty] = useState('')
  const [topic, setTopic] = useState<OgeTopic | ''>('')
  const [offset, setOffset] = useState(0)
  const [loaded, setLoaded] = useState<{ key: string; tasks: Task[]; hasMore: boolean; error?: string }>()
  const key = JSON.stringify([kind, topic, difficulty, query, offset])
  const page = loaded?.key === key ? loaded : undefined

  useEffect(() => {
    const request = new AbortController()
    fetchTaskPage(kind, topic, difficulty, query, offset, request.signal).then(
      (data) => {
        if (!request.signal.aborted) setLoaded({ key, ...data })
      },
      (error: Error) => {
        if (!request.signal.aborted) setLoaded({ key, tasks: [], hasMore: false, error: error.message })
      },
    )
    return () => request.abort()
  }, [difficulty, key, kind, offset, query, topic])

  const searchLabel = kind === 'quadratic' || kind === 'oge9' ? 'Найти уравнение' : 'Найти задачу'
  const topics = topicsByKind[kind].map((value) => [value, ogeTopicLabel[value]] as const)
  return (
    <>
      {sectionDescription[kind] && <p className="mt-4 text-sm text-muted">{sectionDescription[kind]}</p>}
      {topics.length > 1 && (
        <div className="mt-4 flex flex-wrap gap-2" role="group" aria-label="Темы раздела">
          {([['', 'Все темы'] as const, ...topics]).map(([value, label]) => (
            <button key={value} type="button" aria-pressed={topic === value}
              onClick={() => {
                setTopic(value)
                setOffset(0)
              }}
              className={`control-feedback rounded-lg border px-2.5 py-1.5 text-xs ${topic === value
                ? 'border-muted/70 bg-surface-2 text-text'
                : 'border-border text-muted hover:bg-surface-2 hover:text-text'}`}>
              {label}
            </button>
          ))}
        </div>
      )}

      <div className="mt-4 flex flex-wrap gap-3">
        <label className="relative min-w-52 flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
          <input
            type="search"
            aria-label={searchLabel}
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setOffset(0)
            }}
            placeholder={searchLabel}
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
        {page && !page.error && !page.tasks.length && <p className="text-muted">Задачи не найдены.</p>}
        {page?.tasks.map((task) => <TaskListItem key={task.id} task={task} />)}
      </section>

      {(offset > 0 || page?.hasMore) && (
        <nav aria-label="Страницы каталога" className="mt-4 flex items-center justify-center gap-4 text-sm">
          <button type="button" disabled={offset === 0} onClick={() => setOffset(offset - pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Назад</button>
          <span className="text-muted">Страница {offset / pageSize + 1}</span>
          <button type="button" disabled={!page?.hasMore} onClick={() => setOffset(offset + pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Далее</button>
        </nav>
      )}
    </>
  )
}
