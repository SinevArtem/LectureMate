import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { LogOut, UserRound } from 'lucide-react'
import { Card } from '../components/ui/Card'
import { accountAction, fetchProfile, type Profile } from '../data/profile'
import { difficultyLabel } from '../data/quadratics'

const pageSize = 20
const formatDate = new Intl.DateTimeFormat('ru', { dateStyle: 'medium' })
const statsLabels = {
  solved: 'Решено задач',
  points: 'Баллы',
  easy: 'Лёгких',
  medium: 'Средних',
  hard: 'Сложных',
} as const

export function ProfilePage() {
  const [offset, setOffset] = useState(0)
  const [version, setVersion] = useState(0)
  const [loaded, setLoaded] = useState<{ key: string; profile: Profile | null; error?: string }>()
  const [action, setAction] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)
  const key = offset + ':' + version
  const current = loaded?.key === key ? loaded : undefined
  const profile = current?.profile

  useEffect(() => {
    const request = new AbortController()
    fetchProfile(offset, request.signal).then(
      (profile) => {
        if (!request.signal.aborted) setLoaded({ key, profile })
      },
      (error: Error) => {
        if (!request.signal.aborted) setLoaded({ key, profile: null, error: error.message })
      },
    )
    return () => request.abort()
  }, [key, offset])

  async function submit(event?: FormEvent<HTMLFormElement>) {
    event?.preventDefault()
    if (pending) return
    setPending(true)
    setError('')
    try {
      if (event) await accountAction(action, { username, password })
      else {
        await accountAction('logout')
        setAction('login')
      }
      setPassword('')
      setOffset(0)
      setVersion((previous) => previous + 1)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось выполнить запрос.')
    } finally {
      setPending(false)
    }
  }

  if (!current || current.error) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
        {current?.error ? (
          <>
            <p role="alert" className="text-rose-300">{current.error}</p>
            <button type="button" className="mt-3 text-accent" onClick={() => setVersion(version + 1)}>Попробовать ещё раз</button>
          </>
        ) : <p role="status" className="text-muted">Загружаем профиль…</p>}
      </div>
    )
  }

  if (!profile) {
    const registering = action === 'register'
    return (
      <div className="mx-auto max-w-md px-4 py-10 sm:px-6">
        <Card>
          <div className="mb-5">
            <h1 className="text-2xl font-semibold">{registering ? 'Создать профиль' : 'Вход в профиль'}</h1>
            <p className="mt-2 text-sm text-muted">Решённые задачи и баллы сохраняются в профиле.</p>
          </div>
          <form onSubmit={submit} className="flex flex-col gap-4">
            <label className="flex flex-col gap-1.5 text-sm">
              Логин
              <input required name="username" value={username} autoComplete="username" minLength={3} maxLength={30}
                onChange={(event) => setUsername(event.target.value)}
                className="rounded-lg border border-border bg-bg px-3 py-2 outline-none focus:border-accent/60" />
            </label>
            <label className="flex flex-col gap-1.5 text-sm">
              Пароль
              <input required name="password" type="password" value={password}
                autoComplete={registering ? 'new-password' : 'current-password'} minLength={registering ? 10 : undefined} maxLength={256}
                onChange={(event) => setPassword(event.target.value)}
                className="rounded-lg border border-border bg-bg px-3 py-2 outline-none focus:border-accent/60" />
              {registering && <span className="text-xs text-muted">Не меньше 10 символов.</span>}
            </label>
            {error && <p role="alert" className="text-sm text-rose-300">{error}</p>}
            <button type="submit" disabled={pending} className="rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-bg disabled:opacity-50">
              {registering ? 'Зарегистрироваться' : 'Войти'}
            </button>
            <button type="button" disabled={pending} onClick={() => {
              setAction(registering ? 'login' : 'register')
              setPassword('')
              setError('')
            }} className="self-center text-sm text-accent disabled:opacity-50">
              {registering ? 'Уже есть профиль? Войти' : 'Создать профиль'}
            </button>
          </form>
        </Card>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex min-w-0 items-center gap-3">
          <UserRound className="h-8 w-8 shrink-0 text-accent" />
          <div className="min-w-0">
            <h1 className="text-2xl font-semibold">Профиль</h1>
            <p className="truncate text-sm text-muted">{profile.username}</p>
          </div>
        </div>
        <button type="button" disabled={pending} onClick={() => submit()} className="inline-flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm">
          <LogOut className="h-4 w-4" /> Выйти
        </button>
      </div>
      {error && <p role="alert" className="mt-3 text-sm text-rose-300">{error}</p>}
      <dl className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-5">
        {(Object.keys(statsLabels) as (keyof Profile['stats'])[]).map((stat) => (
          <div key={stat} className="rounded-xl border border-border bg-surface p-3">
            <dt className="text-xs text-muted">{statsLabels[stat]}</dt>
            <dd className="mt-1 text-xl font-semibold">{profile.stats[stat]}</dd>
          </div>
        ))}
      </dl>
      <section className="mt-8">
        <h2 className="text-lg font-semibold">Решённые задачи</h2>
        {!profile.tasks.length && (
          <div className="mt-3 rounded-xl border border-border px-4 py-3 text-sm text-muted">
            Здесь появятся задачи, в которых помощник подтвердил ответ. <Link to="/solve" className="text-accent">Открыть доску</Link>
          </div>
        )}
        {profile.tasks.length > 0 && (
          <ul className="mt-3 divide-y divide-border rounded-xl border border-border bg-surface">
            {profile.tasks.map((task) => (
              <li key={task.id}>
                <Link to={'/solve?task=' + task.id} className="flex items-center justify-between gap-3 px-4 py-3 hover:bg-surface-2">
                  <span>{task.equation}<span className="mt-1 block text-xs text-muted">{difficultyLabel[task.difficulty]} · {formatDate.format(new Date(task.solvedAt))}</span></span>
                  <span className="shrink-0 text-sm font-medium text-accent">+{task.points}</span>
                </Link>
              </li>
            ))}
          </ul>
        )}
        {(offset > 0 || profile.hasMore) && (
          <nav aria-label="Страницы решённых задач" className="mt-4 flex gap-3 text-sm">
            <button type="button" disabled={offset === 0} onClick={() => setOffset(offset - pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Назад</button>
            <button type="button" disabled={!profile.hasMore} onClick={() => setOffset(offset + pageSize)} className="rounded-lg border border-border px-3 py-2 disabled:opacity-40">Далее</button>
          </nav>
        )}
      </section>
    </div>
  )
}
