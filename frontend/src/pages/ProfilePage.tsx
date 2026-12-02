import { useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { LogOut, UsersRound } from 'lucide-react'
import { ActivityCalendar } from '../components/profile/ActivityCalendar'
import { Avatar } from '../components/profile/Avatar'
import { FriendRequestDot } from '../components/profile/FriendRequestDot'
import { Card } from '../components/ui/Card'
import { TaskExpression } from '../components/ui/TaskExpression'
import { accountAction, fetchProfile, saveAvatar, type Profile } from '../data/profile'
import { difficultyLabel, taskKindLabel } from '../data/tasks'

const pageSize = 20
const formatDateTime = new Intl.DateTimeFormat('ru', { dateStyle: 'medium', timeStyle: 'short' })
const formatDay = new Intl.DateTimeFormat('ru', { dateStyle: 'long', timeZone: 'UTC' })
const statsLabels = {
  solved: 'Решено задач',
  points: 'Баллы',
  easy: 'Лёгких',
  medium: 'Средних',
  hard: 'Сложных',
} as const

type ProfileProps = { hasFriendRequests: boolean; onSessionChange: () => void }

export function ProfilePage(props: ProfileProps) {
  const { username: target = '' } = useParams()
  return <ProfileView key={target} target={target} {...props} />
}

function ProfileView({ target, hasFriendRequests, onSessionChange }: ProfileProps & { target: string }) {
  const [offset, setOffset] = useState(0)
  const [day, setDay] = useState('')
  const [version, setVersion] = useState(0)
  const [loaded, setLoaded] = useState<{ key: string; profile: Profile | null; error?: string }>()
  const [action, setAction] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)
  const key = [offset, day, version].join(':')
  const current = loaded?.key === key ? loaded : undefined
  const profile = loaded?.profile
  const ownProfile = !target

  useEffect(() => {
    const request = new AbortController()
    fetchProfile(offset, day, target, request.signal).then(
      (profile) => {
        if (!request.signal.aborted) setLoaded({ key, profile })
      },
      (error: Error) => {
        if (!request.signal.aborted) setLoaded({ key, profile: null, error: error.message })
      },
    )
    return () => request.abort()
  }, [key, offset, day, target])

  function reload() {
    setVersion((previous) => previous + 1)
  }

  function selectDay(date: string) {
    setDay(date)
    setOffset(0)
  }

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
      onSessionChange()
      setPassword('')
      setOffset(0)
      setDay('')
      setLoaded(undefined)
      reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось выполнить запрос.')
    } finally {
      setPending(false)
    }
  }

  if ((!current && !profile) || current?.error) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
        {current?.error ? (
          <>
            <p role="alert" className="text-rose-300">{current.error}</p>
            <button type="button" className="control-feedback mt-3 rounded text-accent hover:text-accent-2" onClick={reload}>Попробовать ещё раз</button>
            {target && <Link to="/friends" className="control-feedback ml-4 rounded text-accent hover:text-accent-2">К списку друзей</Link>}
          </>
        ) : <p role="status" className="text-muted">Загружаем профиль…</p>}
      </div>
    )
  }

  if (!profile) {
    if (target) {
      return (
        <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6">
          <Link to="/profile" className="control-feedback rounded text-accent hover:text-accent-2">Войдите, чтобы открыть профиль друга</Link>
        </div>
      )
    }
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
            <button type="submit" disabled={pending} className="control-feedback rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-bg enabled:hover:bg-accent-2 disabled:opacity-50">
              {registering ? 'Зарегистрироваться' : 'Войти'}
            </button>
            <button type="button" disabled={pending} onClick={() => {
              setAction(registering ? 'login' : 'register')
              setPassword('')
              setError('')
            }} className="control-feedback self-center rounded text-sm text-accent enabled:hover:text-accent-2 enabled:hover:underline disabled:opacity-50">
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
          <Avatar student={profile} size="large" />
          <div className="min-w-0 break-all">
            {!ownProfile && <p className="text-sm text-muted">Профиль друга</p>}
            <h1 className="text-2xl font-semibold">{profile.username}</h1>
            {ownProfile && <AvatarEditor hasAvatar={!!profile.avatarUpdatedAt} onSave={reload} />}
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link to="/friends"
            aria-label={hasFriendRequests ? (ownProfile ? 'Друзья, есть входящие заявки' : 'К списку друзей, есть входящие заявки') : undefined}
            className="control-feedback relative inline-flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm hover:border-muted/70 hover:bg-surface-2">
            <UsersRound className="h-4 w-4" /> {ownProfile ? 'Друзья' : 'К списку друзей'}
            {hasFriendRequests && <FriendRequestDot />}
          </Link>
          {ownProfile && (
            <button type="button" disabled={pending} onClick={() => submit()} className="control-feedback inline-flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm enabled:hover:border-muted/70 enabled:hover:bg-surface-2 disabled:opacity-50">
              <LogOut className="h-4 w-4" /> Выйти
            </button>
          )}
        </div>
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
      <ActivityCalendar activity={profile.activity} selected={day} onSelect={selectDay} />
      <section className="mt-6" aria-busy={!current}>
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-lg font-semibold">
            {day ? 'Решённые задачи за ' + formatDay.format(new Date(day + 'T00:00:00Z')) : 'Решённые задачи'}
          </h2>
          {day && <button type="button" className="control-feedback rounded text-sm text-accent hover:text-accent-2 hover:underline" onClick={() => selectDay('')}>Все задачи</button>}
        </div>
        {!current && <p role="status" className="mt-3 text-sm text-muted">Загружаем список задач…</p>}
        {current && !profile.tasks.length && (
          <div className="mt-3 rounded-xl border border-border px-4 py-3 text-sm text-muted">
            {day ? 'В этот день нет решённых задач.' : 'Решённых задач пока нет.'}
            {ownProfile && !day && <Link to="/solve" className="ml-2 text-accent">Открыть доску</Link>}
          </div>
        )}
        {current && profile.tasks.length > 0 && (
          <ul className="mt-3 divide-y divide-border rounded-xl border border-border bg-surface">
            {profile.tasks.map((task) => (
              <li key={task.id}>
                <Link to={'/solve?task=' + task.id} className="flex items-center justify-between gap-3 px-4 py-3 hover:bg-surface-2">
                  <span>
                    <TaskExpression task={task} />
                    <span className="mt-1 block text-xs text-muted">
                      {task.kind !== 'quadratic' && taskKindLabel[task.kind] + ' · '}{difficultyLabel[task.difficulty]} · <time dateTime={task.solvedAt}>{formatDateTime.format(new Date(task.solvedAt))}</time>
                    </span>
                  </span>
                  <span className="shrink-0 text-sm font-medium text-accent">+{task.points}</span>
                </Link>
              </li>
            ))}
          </ul>
        )}
        {current && (offset > 0 || profile.hasMore) && (
          <nav aria-label="Страницы решённых задач" className="mt-4 flex gap-3 text-sm">
            <button type="button" disabled={offset === 0} onClick={() => setOffset(offset - pageSize)} className="control-feedback rounded-lg border border-border px-3 py-2 enabled:hover:border-muted/70 enabled:hover:bg-surface-2 disabled:opacity-40">Назад</button>
            <button type="button" disabled={!profile.hasMore} onClick={() => setOffset(offset + pageSize)} className="control-feedback rounded-lg border border-border px-3 py-2 enabled:hover:border-muted/70 enabled:hover:bg-surface-2 disabled:opacity-40">Далее</button>
          </nav>
        )}
      </section>
    </div>
  )
}

function AvatarEditor({ hasAvatar, onSave }: { hasAvatar: boolean; onSave: () => void }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function update(file: File | null) {
    setBusy(true)
    setError('')
    try {
      await saveAvatar(file)
      onSave()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить аватарку.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mt-1 break-normal text-sm">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <label className="control-feedback relative rounded text-accent focus-within:ring-2 focus-within:ring-accent not-has-disabled:hover:text-accent-2 not-has-disabled:hover:underline has-disabled:cursor-default has-disabled:opacity-50">
          {busy ? 'Сохраняем…' : hasAvatar ? 'Сменить аватарку' : 'Загрузить аватарку'}
          <input type="file" accept="image/jpeg,image/png" disabled={busy} className="sr-only" onChange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ''
            if (file) void update(file)
          }} />
        </label>
        {hasAvatar && (
          <button type="button" disabled={busy} className="control-feedback rounded text-muted enabled:hover:text-text enabled:hover:underline disabled:opacity-50" onClick={() => update(null)}>Удалить</button>
        )}
      </div>
      {error && <p role="alert" className="mt-1 text-rose-300">{error}</p>}
    </div>
  )
}
