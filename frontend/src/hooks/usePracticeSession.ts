import { useCallback, useEffect, useMemo, useState } from 'react'

const STORAGE_KEY = 'lecturemate-verified-practice-session'
const SESSION_LENGTH = 10 * 60

interface SavedSession {
  secondsLeft: number
  solvedTasks: string[]
}

function readSavedSession(): SavedSession {
  if (typeof window === 'undefined') {
    return { secondsLeft: SESSION_LENGTH, solvedTasks: [] }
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
      solvedTasks: Array.isArray(saved.solvedTasks) ? saved.solvedTasks.filter((id) => typeof id === 'string') : [],
    }
  } catch {
    return { secondsLeft: SESSION_LENGTH, solvedTasks: [] }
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
    setSession({ secondsLeft: SESSION_LENGTH, solvedTasks: [] })
  }, [])

  const completeTask = useCallback((taskId: string) => {
    setSession((current) => current.solvedTasks.includes(taskId) ? current : ({
      ...current,
      solvedTasks: [...current.solvedTasks, taskId],
    }))
  }, [])

  const timeLabel = useMemo(() => {
    const minutes = Math.floor(session.secondsLeft / 60)
    const seconds = session.secondsLeft % 60
    return `${minutes}:${seconds.toString().padStart(2, '0')}`
  }, [session.secondsLeft])

  return {
    completedCount: session.solvedTasks.length,
    isRunning,
    timeLabel,
    toggleRunning,
    reset,
    completeTask,
  }
}
