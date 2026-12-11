import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Minimize2 } from 'lucide-react'
import type { Editor } from 'tldraw'
import { Board } from '../components/board/Board'
import { AIPanel } from '../components/ai-panel/AIPanel'
import { TaskHeader } from '../components/solve/TaskHeader'
import { PracticeSessionBar } from '../components/solve/PracticeSessionBar'
import { TaskStatement } from '../components/solve/TaskStatement'
import { ResizablePanel } from '../components/layout/ResizablePanel'
import { usePracticeSession } from '../hooks/usePracticeSession'
import { useFullscreen } from '../context/FullscreenContext'
import { difficultyOrder, fetchNextTask, fetchTask, type Difficulty, type Task } from '../data/tasks'

interface SessionBarProps {
  timeLabel: string
  isRunning: boolean
  completedCount: number
  solved: boolean
  onToggle: () => void
  onReset: () => void
  onNext: () => void
}

function SolveWorkspace({ task, isFullscreen, onSolved, session }: {
  task: Task
  isFullscreen: boolean
  onSolved: (taskId: string) => void
  session: SessionBarProps
}) {
  const [editor, setEditor] = useState<Editor | null>(null)

  if (isFullscreen) {
    return (
      <div className="flex min-h-0 flex-1">
        <div className="min-h-0 flex-1"><Board onMount={setEditor} /></div>
        <div className="hidden"><AIPanel editor={editor} task={task} onSolved={onSolved} /></div>
      </div>
    )
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 md:flex-row md:gap-2">
      <ResizablePanel side="left" storageKey="lm-session-panel" defaultWidth={215} minWidth={185} label="Сессия">
        <PracticeSessionBar variant="vertical" {...session} />
      </ResizablePanel>
      <div className="min-h-[350px] flex-1 md:min-h-0"><Board onMount={setEditor} /></div>
      <ResizablePanel side="right" storageKey="lm-ai-panel" defaultWidth={340} minWidth={270} label="Помощник" mobileClassName="h-[340px]">
        <AIPanel editor={editor} task={task} onSolved={onSolved} />
      </ResizablePanel>
    </div>
  )
}

export function SolvePage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const requestedId = searchParams.get('task') ?? 'q_1_-5_6'
  const { isFullscreen, exit } = useFullscreen()
  const practiceSession = usePracticeSession()
  const { completeTask } = practiceSession
  const [solvedTask, setSolvedTask] = useState('')
  const onSolved = useCallback((id: string) => {
    setSolvedTask(id)
    completeTask(id)
  }, [completeTask])
  const [loaded, setLoaded] = useState<{ id: string; task?: Task; error?: string }>()
  const current = loaded?.id === requestedId ? loaded : undefined
  const task = current?.task
  const [isSwitching, setIsSwitching] = useState(false)
  const [transitionError, setTransitionError] = useState('')
  const navigation = useRef<AbortController | null>(null)

  useEffect(() => {
    if (!isFullscreen) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') exit()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [isFullscreen, exit])

  useEffect(() => {
    const request = new AbortController()
    fetchTask(requestedId, request.signal).then(
      (value) => {
        if (!request.signal.aborted) setLoaded({ id: requestedId, task: value })
      },
      (error: Error) => {
        if (!request.signal.aborted) setLoaded({ id: requestedId, error: error.message })
      },
    )
    return () => {
      request.abort()
      navigation.current?.abort()
      navigation.current = null
    }
  }, [requestedId])

  async function switchTask(difficulty?: Difficulty) {
    if (!task || navigation.current) return
    const request = new AbortController()
    navigation.current = request
    setIsSwitching(true)
    setTransitionError('')
    try {
      const next = await fetchNextTask(task, difficulty, request.signal)
      if (request.signal.aborted) return
      setSolvedTask('')
      setLoaded({ id: next.id, task: next })
      setSearchParams({ task: next.id })
    } catch (error) {
      if (!request.signal.aborted) setTransitionError(error instanceof Error ? error.message : 'Не удалось сменить задачу.')
    } finally {
      if (navigation.current === request) navigation.current = null
      setIsSwitching(false)
    }
  }

  if (!task) {
    return (
      <div className="mx-auto max-w-5xl p-4">
        {current?.error ? (
          <>
            <p role="alert" className="text-rose-300">{current.error}</p>
            <Link to="/library" className="text-accent">Открыть каталог</Link>
          </>
        ) : <p role="status" className="text-muted">Загружаем задачу…</p>}
      </div>
    )
  }

  const level = difficultyOrder.indexOf(task.difficulty)
  return (
    <div className={isFullscreen
      ? 'fixed inset-0 z-50 flex flex-col bg-bg p-2'
      : 'mx-auto flex min-h-[calc(100dvh-56px)] max-w-[1600px] flex-col gap-3 p-3 md:h-[calc(100dvh-56px)]'}>
      {isFullscreen ? (
        <div className="mb-2 flex max-h-[45dvh] flex-none items-start gap-3 overflow-y-auto rounded-xl border border-border bg-surface px-4 py-2">
          <div className="min-w-0 flex-1"><TaskStatement task={task} /></div>
          <button type="button" onClick={exit} title="Свернуть (Esc)" className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 py-1.5 text-sm text-text">
            <Minimize2 className="h-3.5 w-3.5" /> Свернуть
          </button>
        </div>
      ) : (
        <>
          <TaskHeader task={task} isSwitching={isSwitching}
            onNext={() => switchTask()}
            onEasier={() => switchTask(difficultyOrder[level - 1])}
            onHarder={() => switchTask(difficultyOrder[level + 1])}
            onSolved={onSolved} />
          {transitionError && <p role="alert" className="text-rose-300">{transitionError}</p>}
        </>
      )}
      <SolveWorkspace key={task.id} task={task} isFullscreen={isFullscreen} onSolved={onSolved}
        session={{
          timeLabel: practiceSession.timeLabel,
          isRunning: practiceSession.isRunning,
          completedCount: practiceSession.completedCount,
          solved: solvedTask === task.id,
          onToggle: practiceSession.toggleRunning,
          onReset: practiceSession.reset,
          onNext: () => switchTask(),
        }} />
    </div>
  )
}
