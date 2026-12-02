import { useEffect, useState } from 'react'
import { fetchFriendRequests, fetchFriends, type FriendEntry } from '../data/profile'

const pollInterval = 10_000

type Friendships = {
  entries?: FriendEntry[] | null
  hasIncoming: boolean
  error?: string
}

export function useFriendships(includeList: boolean) {
  const [snapshot, setSnapshot] = useState<Friendships>({ hasIncoming: false })
  const [version, setVersion] = useState(0)

  function refresh() {
    setVersion((previous) => previous + 1)
  }

  function reset() {
    setSnapshot({ hasIncoming: false })
    refresh()
  }

  useEffect(() => {
    let active: AbortController | undefined
    let signedOut = false

    async function check() {
      if (active || document.hidden) return
      const request = new AbortController()
      active = request
      try {
        const entries = includeList ? await fetchFriends('', request.signal) : undefined
        const hasIncoming = entries === undefined
          ? await fetchFriendRequests(request.signal)
          : entries?.some((entry) => entry.relationship === 'incoming') ?? null
        if (request.signal.aborted) return
        signedOut = hasIncoming === null
        const indicator = hasIncoming ?? false
        setSnapshot((previous) => entries === undefined && previous.entries === undefined &&
          previous.hasIncoming === indicator && !previous.error ? previous : { entries, hasIncoming: indicator })
      } catch (reason) {
        if (!request.signal.aborted) {
          const error = reason instanceof Error ? reason.message : 'Не удалось загрузить список друзей.'
          setSnapshot((previous) => ({ ...previous, error }))
        }
      } finally {
        active = undefined
      }
    }

    void check()
    const timer = window.setInterval(() => { if (!signedOut) void check() }, pollInterval)
    window.addEventListener('focus', check)
    document.addEventListener('visibilitychange', check)
    return () => {
      active?.abort()
      window.clearInterval(timer)
      window.removeEventListener('focus', check)
      document.removeEventListener('visibilitychange', check)
    }
  }, [includeList, version])

  return { ...snapshot, refresh, reset }
}
