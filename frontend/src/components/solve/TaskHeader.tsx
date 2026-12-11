import { useCallback, useEffect, useState, type PointerEvent } from 'react'
import {
  RefreshCw,
  TrendingDown,
  TrendingUp,
  Maximize2,
  CircleCheck,
  ChevronDown,
  ChevronUp,
} from 'lucide-react'
import { difficultyLabel, ogeTopicLabel, submitAnswer, taskKindLabel, type Task } from '../../data/tasks'
import { TaskStatement, type ChoiceInteraction } from './TaskStatement'
import { cn } from '../../lib/utils'
import { useFullscreen } from '../../context/FullscreenContext'

interface TaskHeaderProps {
  task: Task
  isSwitching: boolean
  onNext: () => void
  onEasier: () => void
  onHarder: () => void
  onSolved: (taskId: string) => void
}

const difficultyStyle = {
  easy: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
  medium: 'bg-accent/15 text-accent border-accent/30',
  hard: 'bg-rose-500/15 text-rose-300 border-rose-500/30',
} as const

type Attempt = {
  selected: number | null
  status: 'sending' | 'correct' | 'wrong' | null
  points: number
  saved: boolean
  message: string
}

const idleAttempt: Attempt = { selected: null, status: null, points: 0, saved: false, message: '' }
const defaultHeight = 210

// Choice clicking is offered where the answer is a single option number:
// assignments 7 and 13, and single-graph transforms from assignment 11.
function isClickableChoice(task: Task) {
  if (!task.details?.choices?.length) return false
  if (task.kind === 'oge7' || task.kind === 'oge13') return true
  return task.kind === 'oge11' && task.details.figure?.kind === 'graphs' &&
    task.details.figure.graphs.length === 1
}

export function TaskHeader({
  task,
  isSwitching,
  onNext,
  onEasier,
  onHarder,
  onSolved,
}: TaskHeaderProps) {
  const { enter } = useFullscreen()
  const [attempt, setAttempt] = useState<Attempt>(idleAttempt)
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem('lm-task-collapsed') === '1')
  const [height, setHeight] = useState(() => {
    const saved = Number(localStorage.getItem('lm-task-height'))
    return saved >= 100 && saved <= 600 ? saved : defaultHeight
  })
  const clickable = isClickableChoice(task)

  useEffect(() => {
    setAttempt(idleAttempt)
  }, [task.id])

  useEffect(() => {
    localStorage.setItem('lm-task-collapsed', collapsed ? '1' : '0')
  }, [collapsed])
  useEffect(() => {
    localStorage.setItem('lm-task-height', String(height))
  }, [height])

  const startHeightDrag = useCallback((event: PointerEvent<HTMLDivElement>) => {
    event.preventDefault()
    if (collapsed) {
      setCollapsed(false)
    }
    const startY = event.clientY
    const startHeight = collapsed ? defaultHeight : height
    const onMove = (move: globalThis.PointerEvent) => {
      setHeight(Math.min(600, Math.max(100, startHeight + move.clientY - startY)))
    }
    const onUp = () => {
      window.removeEventListener('pointermove', onMove)
      window.removeEventListener('pointerup', onUp)
      document.body.style.cursor = ''
    }
    document.body.style.cursor = 'row-resize'
    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
  }, [collapsed, height])

  async function choose(index: number) {
    if (!clickable || attempt.status === 'sending' || attempt.status === 'correct') return
    setAttempt({ ...idleAttempt, selected: index, status: 'sending' })
    try {
      const result = await submitAnswer(task.id, String(index + 1))
      if (result.correct) {
        const points = result.completion?.points ?? 0
        setAttempt({ selected: index, status: 'correct', points, saved: result.completion?.saved ?? false, message: '' })
        onSolved(task.id)
      } else {
        const message = result.hint ? `${result.message ?? 'Не совсем. Подумай ещё!'} ${result.hint}` :
          result.message ?? 'Не совсем. Подумай ещё!'
        setAttempt({ selected: index, status: 'wrong', points: 0, saved: false, message })
      }
    } catch (error) {
      setAttempt({
        selected: index, status: 'wrong', points: 0, saved: false,
        message: error instanceof Error ? error.message : 'Не удалось проверить ответ.',
      })
    }
  }

  const choiceInteraction: ChoiceInteraction | undefined = clickable ? {
    selected: attempt.selected,
    status: attempt.status,
    locked: attempt.status === 'correct',
  } : undefined

  return (
    <div className="flex flex-col rounded-2xl border border-border bg-surface px-3 pt-2">
      <div className="flex flex-wrap items-center gap-2 text-xs">
        <span className="rounded-md bg-surface-2 px-2 py-1 font-medium text-text">
          {taskKindLabel[task.kind]}
        </span>
        {task.topic && <span className="text-muted">{ogeTopicLabel[task.topic]}</span>}
        <div className="ml-auto flex items-center gap-1.5">
          <span className={cn('rounded-md border px-2 py-1 font-medium', difficultyStyle[task.difficulty])}>
            {difficultyLabel[task.difficulty]}
          </span>
          <button
            type="button"
            onClick={() => setCollapsed(!collapsed)}
            title={collapsed ? 'Показать условие задачи' : 'Скрыть условие задачи'}
            className="control-feedback rounded-lg border border-border bg-surface-2 p-1.5 text-muted hover:text-text"
          >
            {collapsed ? <ChevronDown className="h-3.5 w-3.5" /> : <ChevronUp className="h-3.5 w-3.5" />}
          </button>
        </div>
      </div>

      {!collapsed && (
        <div className="min-h-0 overflow-y-auto pb-1" style={{ maxHeight: height + 'px' }}>
          <TaskStatement task={task} choices={choiceInteraction} onChoose={clickable ? choose : undefined} />
          {attempt.status === 'wrong' && (
            <p role="alert" className="mt-1.5 text-sm text-rose-300">{attempt.message}</p>
          )}
          {attempt.status === 'correct' && (
            <p className="mt-1.5 flex items-center gap-1.5 text-sm font-medium text-emerald-300">
              <CircleCheck className="h-4 w-4" />
              {attempt.points > 0
                ? `Верно! Засчитано +${attempt.points} ${attempt.points === 1 ? 'балл' : 'балла'}`
                : attempt.saved ? 'Верно! Задача уже была засчитана' : 'Верно! Задача решена'}
            </p>
          )}

          <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
            <button
              onClick={onNext}
              disabled={isSwitching}
              className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-xs text-text transition hover:border-accent/50"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              Другая задача
            </button>
            <button
              onClick={onEasier}
              disabled={isSwitching || task.difficulty === 'easy'}
              className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-xs text-text transition hover:border-emerald-500/50"
            >
              <TrendingDown className="h-3.5 w-3.5" />
              Легче
            </button>
            <button
              onClick={onHarder}
              disabled={isSwitching || task.difficulty === 'hard'}
              className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-xs text-text transition hover:border-rose-500/50"
            >
              <TrendingUp className="h-3.5 w-3.5" />
              Сложнее
            </button>
            <button
              onClick={enter}
              title="Развернуть доску на весь экран"
              className="ml-auto inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-xs text-text transition hover:border-accent/50"
            >
              <Maximize2 className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Развернуть</span>
            </button>
          </div>
        </div>
      )}

      <div
        onPointerDown={startHeightDrag}
        onDoubleClick={() => setCollapsed(!collapsed)}
        title={collapsed ? 'Потяните, чтобы показать условие' : 'Потяните, чтобы изменить высоту. Двойной клик — свернуть.'}
        className="hidden h-2.5 cursor-row-resize touch-none items-center justify-center md:flex"
      >
        <span className="h-1 w-12 rounded-full bg-border transition hover:bg-accent/60" />
      </div>
    </div>
  )
}
