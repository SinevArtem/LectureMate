import { useCallback, useEffect, useMemo, useState } from 'react'

const STORAGE_KEY = 'lecturemate-practice-session'
const SESSION_LENGTH = 10 * 60

interface SavedSession {
  secondsLeft: number
  completedCount: number
  bestStreak: number
}

function readSavedSession(): SavedSession {
  if (typeof window === 'undefined') {
    return { secondsLeft: SESSION_LENGTH, completedCount: 0, bestStreak: 0 }
  }

  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    if (!raw) throw new Error('empty session')
    const saved = JSON.parse(raw) as Partial<SavedSession>
    return {
      secondsLeft:
        typeof saved.secondsLeft === 'number' && saved.secondsLeft >= 0
          ? saved.secondsLeft
          : SESSION_LENGTH,
      completedCount:
        typeof saved.completedCount === 'number' && saved.completedCount >= 0
          ? saved.completedCount
          : 0,
      bestStreak:
        typeof saved.bestStreak === 'number' && saved.bestStreak >= 0
          ? saved.bestStreak
          : 0,
    }
  } catch {
    return { secondsLeft: SESSION_LENGTH, completedCount: 0, bestStreak: 0 }
  }
}

export function usePracticeSession() {
  const [session, setSession] = useState<SavedSession>(readSavedSession)
  const [isRunning, setIsRunning] = useState(false)

  useEffect(() => {
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(session))
    } catch {
      // Прогресс остаётся в памяти, даже если localStorage недоступен.
    }
  }, [session])

  useEffect(() => {
    if (!isRunning || session.secondsLeft <= 0) {
      if (session.secondsLeft <= 0) setIsRunning(false)
      return
    }

    const timer = window.setInterval(() => {
      setSession((current) => ({
        ...current,
        secondsLeft: Math.max(0, current.secondsLeft - 1),
      }))
    }, 1000)

    return () => window.clearInterval(timer)
  }, [isRunning, session.secondsLeft])

  const toggleRunning = useCallback(() => {
    setIsRunning((running) => !running)
  }, [])

  const reset = useCallback(() => {
    setIsRunning(false)
    setSession({ secondsLeft: SESSION_LENGTH, completedCount: 0, bestStreak: 0 })
  }, [])

  const completeTask = useCallback(() => {
    setSession((current) => ({
      ...current,
      completedCount: current.completedCount + 1,
      bestStreak: Math.max(current.bestStreak, current.completedCount + 1),
    }))
  }, [])

  const timeLabel = useMemo(() => {
    const minutes = Math.floor(session.secondsLeft / 60)
    const seconds = session.secondsLeft % 60
    return `${minutes}:${seconds.toString().padStart(2, '0')}`
  }, [session.secondsLeft])

  return {
    ...session,
    isRunning,
    timeLabel,
    toggleRunning,
    reset,
    completeTask,
  }
}
