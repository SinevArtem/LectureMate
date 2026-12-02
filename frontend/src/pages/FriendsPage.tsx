import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowLeft, ChevronRight, Search } from 'lucide-react'
import { Avatar } from '../components/profile/Avatar'
import { fetchFriends, friendAction, type FriendEntry } from '../data/profile'

type Action = Parameters<typeof friendAction>[1]
const loginPrefix = /^[\p{L}\p{N}_-]{2,30}$/u
const searchDelay = 250

const groups = [
  { relationship: 'incoming', title: 'Входящие заявки' },
  { relationship: 'friend', title: 'Мои друзья' },
  { relationship: 'outgoing', title: 'Отправленные заявки' },
] as const

const actions = {
  none: [{ action: 'request', label: 'Добавить в друзья' }],
  incoming: [{ action: 'accept', label: 'Принять' }, { action: 'delete', label: 'Отклонить' }],
  outgoing: [{ action: 'delete', label: 'Отменить заявку' }],
  friend: [{ action: 'delete', label: 'Удалить из друзей' }],
} satisfies Record<FriendEntry['relationship'], { action: Action; label: string }[]>

export function FriendsPage({ entries, loadError, refresh }: {
  entries?: FriendEntry[] | null
  loadError?: string
  refresh: () => void
}) {
  const [input, setInput] = useState('')
  const [version, setVersion] = useState(0)
  const [loaded, setLoaded] = useState<{ key: string; matches?: FriendEntry[]; error?: string }>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const query = input.trim()
  const key = query + ':' + version
  const searching = loginPrefix.test(query) && !!entries
  const result = loaded?.key === key ? loaded : undefined
  const relationships = new Map(entries?.map((entry) => [entry.username, entry]))

  useEffect(() => {
    if (!searching) return
    const request = new AbortController()
    const timer = window.setTimeout(() => {
      fetchFriends(query, request.signal).then(
        (matches) => {
          if (!request.signal.aborted) setLoaded({ key, matches: matches ?? [] })
        },
        (error: Error) => {
          if (!request.signal.aborted) setLoaded({ key, error: error.message })
        },
      )
    }, searchDelay)
    return () => {
      window.clearTimeout(timer)
      request.abort()
    }
  }, [key, query, searching])

  function reloadSearch() {
    setVersion((previous) => previous + 1)
  }

  async function change(student: FriendEntry, action: Action) {
    setError('')
    setBusy(true)
    try {
      await friendAction(student.username, action)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось обновить список друзей.')
    } finally {
      refresh()
      reloadSearch()
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto max-w-3xl px-4 py-10 sm:px-6">
      <Link to="/profile" className="control-feedback inline-flex items-center gap-2 rounded text-sm text-accent hover:text-accent-2">
        <ArrowLeft className="h-4 w-4" /> Профиль
      </Link>
      <h1 className="mt-4 text-2xl font-semibold">Друзья</h1>
      {loadError && (
        <div className="mt-4 text-sm">
          <p role="alert" className="text-rose-300">{loadError}</p>
          <button type="button" className="control-feedback mt-2 rounded text-accent hover:text-accent-2" onClick={refresh}>Попробовать ещё раз</button>
        </div>
      )}
      {entries === undefined && !loadError && <p role="status" className="mt-4 text-sm text-muted">Загружаем друзей…</p>}
      {entries === null && <Link to="/profile" className="control-feedback mt-4 inline-block rounded text-accent hover:text-accent-2">Войдите, чтобы добавить друзей</Link>}
      {entries && (
        <>
          <div className="mt-5">
            <label htmlFor="friend-search" className="text-sm font-medium">Поиск по логину</label>
            <div className="relative mt-2">
              <Search aria-hidden="true" className="pointer-events-none absolute start-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
              <input id="friend-search" type="search" autoComplete="off" maxLength={60}
                value={input} onChange={(event) => setInput(event.target.value)} placeholder="Начните вводить логин"
                aria-controls={searching ? 'friend-search-results' : undefined}
                className="w-full rounded-lg border border-border bg-surface py-2 ps-9 pe-3 text-sm outline-none transition-colors hover:border-muted/60 focus:border-accent/60" />
            </div>
            {query && !searching && <p className="mt-2 text-xs text-muted">Введите от 2 до 30 символов логина.</p>}
            {searching && (
              <div id="friend-search-results" aria-busy={!result}>
                {!result ? <p role="status" className="mt-2 text-sm text-muted">Ищем учеников…</p> : result.error ? (
                  <div className="mt-2 text-sm">
                    <p role="alert" className="text-rose-300">{result.error}</p>
                    <button type="button" className="control-feedback rounded text-accent hover:text-accent-2" onClick={reloadSearch}>Повторить поиск</button>
                  </div>
                ) : result.matches?.length ? (
                  <>
                    <p role="status" className="sr-only">Найдено учеников {result.matches.length}</p>
                    <StudentList entries={result.matches.map((entry) => relationships.get(entry.username) ?? { ...entry, relationship: 'none' })}
                      busy={busy} onChange={change} suggestions />
                  </>
                ) : (
                  <p role="status" className="mt-2 text-sm text-muted">Совпадений нет.</p>
                )}
              </div>
            )}
          </div>
          {error && <p role="alert" className="mt-3 text-sm text-rose-300">{error}</p>}
          {groups.map(({ relationship, title }) => {
            const group = entries.filter((entry) => entry.relationship === relationship)
            if (!group.length && relationship !== 'friend') return null
            return (
              <section key={relationship} className="mt-6">
                <h2 className="text-lg font-semibold">{title}</h2>
                {group.length
                  ? <StudentList entries={group} busy={busy} onChange={change} />
                  : <p className="mt-2 text-sm text-muted">Друзей пока нет.</p>}
              </section>
            )
          })}
        </>
      )}
    </div>
  )
}

function StudentList({ entries, busy, onChange, suggestions = false }: {
  entries: FriendEntry[]
  busy: boolean
  onChange: (entry: FriendEntry, action: Action) => void
  suggestions?: boolean
}) {
  return (
    <ul aria-label={suggestions ? 'Подсказки по логину' : undefined}
      className={`mt-3 divide-y divide-border rounded-xl border border-border bg-surface ${suggestions ? 'max-h-80 overflow-y-auto' : ''}`}>
      {entries.map((entry) => (
        <li key={entry.username} className="flex flex-wrap items-center justify-between gap-3 px-3 py-2.5">
          {entry.relationship === 'friend' ? (
            <Link to={'/profile/' + encodeURIComponent(entry.username)}
              className="control-feedback group -my-1 -ms-1 flex min-w-0 flex-1 items-center gap-2 rounded-lg px-1 py-1 text-sm font-medium hover:bg-surface-2">
              <Avatar student={entry} />
              <span className="min-w-0">
                <span className="block break-all">{entry.username}</span>
                <span className="flex items-center gap-0.5 text-xs text-accent group-hover:text-accent-2">
                  Открыть профиль <ChevronRight className="h-3 w-3" aria-hidden="true" />
                </span>
              </span>
            </Link>
          ) : (
            <div className="flex min-w-0 items-center gap-2 text-sm font-medium">
              <Avatar student={entry} /><span className="break-all">{entry.username}</span>
            </div>
          )}
          <div className="flex flex-wrap gap-2">
            {actions[entry.relationship].map(({ action, label }) => (
              <button key={action} type="button" disabled={busy} onClick={() => onChange(entry, action)}
                aria-label={label + ' — ' + entry.username}
                className={`control-feedback rounded-lg border px-2.5 py-1.5 text-xs disabled:opacity-50 ${action === 'delete'
                  ? 'border-border text-muted enabled:hover:border-muted/70 enabled:hover:bg-surface-2 enabled:hover:text-text'
                  : 'border-accent/40 text-accent enabled:hover:border-accent enabled:hover:bg-accent/15 enabled:hover:text-accent-2'}`}>
                {label}
              </button>
            ))}
          </div>
        </li>
      ))}
    </ul>
  )
}
