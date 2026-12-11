import { Pause, Play, RotateCcw, Timer, ArrowRight } from 'lucide-react'
import { cn } from '../../lib/utils'

interface PracticeSessionBarProps {
  timeLabel: string
  isRunning: boolean
  completedCount: number
  solved: boolean
  onToggle: () => void
  onReset: () => void
  onNext: () => void
  variant?: 'horizontal' | 'vertical'
}

export function PracticeSessionBar({
  timeLabel,
  isRunning,
  completedCount,
  solved,
  onToggle,
  onReset,
  onNext,
  variant = 'horizontal',
}: PracticeSessionBarProps) {
  const progress = Math.min(completedCount, 3)
  const goalDone = progress >= 3

  if (variant === 'vertical') {
    return (
      <aside className="flex h-full flex-col gap-3 rounded-2xl border border-accent/25 bg-gradient-to-b from-accent/10 via-surface to-surface p-3"
        aria-label="Фокус-сессия">
        <div className="flex items-center gap-2">
          <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-accent/15">
            <Timer className="h-4 w-4 text-accent" />
          </div>
          <div className="min-w-0">
            <div className="text-sm font-medium text-text">Фокус-сессия</div>
            <div className="text-[10px] uppercase tracking-wide text-muted">10 минут</div>
          </div>
        </div>

        <div className="text-center font-mono text-2xl font-semibold tabular-nums text-text">{timeLabel}</div>

        <div className="flex items-center justify-center gap-1.5" aria-label={`Решено задач: ${progress} из 3`}>
          {[0, 1, 2].map((step) => (
            <span
              key={step}
              className={cn('h-1.5 w-6 rounded-full transition', step < progress ? 'bg-accent' : 'bg-surface-2')}
            />
          ))}
          <span className="ml-1 text-xs text-muted">{progress}/3</span>
        </div>

        <p className={cn('text-center text-[11px] leading-snug', goalDone ? 'text-emerald-300' : 'text-muted')}
          title="Три задачи подряд — без спешки и готовых ответов">
          {goalDone ? 'Цель выполнена — продолжай в своём темпе' : 'Три задачи подряд — в своём темпе'}
        </p>

        <div className="mt-auto flex flex-col gap-1.5">
          <button
            onClick={onToggle}
            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-accent px-3 py-2 text-xs font-semibold text-bg transition hover:bg-accent-2"
          >
            {isRunning ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            {isRunning ? 'Пауза' : 'Старт'}
          </button>
          <div className="flex gap-1.5">
            <button
              onClick={onReset}
              title="Сбросить сессию"
              className="flex flex-1 items-center justify-center rounded-lg border border-border bg-surface-2 p-2 text-muted transition hover:text-text"
            >
              <RotateCcw className="h-3.5 w-3.5" />
            </button>
            {solved && (
              <button
                onClick={onNext}
                className="inline-flex flex-[2] items-center justify-center gap-1 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-2 py-2 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20"
              >
                Далее <ArrowRight className="h-3.5 w-3.5" />
              </button>
            )}
          </div>
        </div>
      </aside>
    )
  }

  return (
    <div className="flex flex-col gap-3 rounded-2xl border border-accent/25 bg-gradient-to-r from-accent/10 via-surface to-surface p-3 sm:flex-row sm:items-center">
      <div className="flex min-w-0 items-center gap-2.5">
        <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-accent/15">
          <Timer className="h-4 w-4 text-accent" />
        </div>
        <div className="min-w-0">
          <div className="flex items-center gap-2 text-sm font-medium text-text">
            Фокус-сессия
            <span className="rounded-full bg-accent/15 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-accent">
              10 минут
            </span>
          </div>
          <div className={`mt-0.5 text-xs ${goalDone ? 'text-emerald-300' : 'text-muted'}`}>
            {goalDone
              ? 'Цель выполнена — можно продолжить в своём темпе'
              : 'Три задачи подряд — без спешки и готовых ответов'}
          </div>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2.5 sm:ml-auto sm:gap-3">
        <div className="flex items-center gap-1.5" aria-label={`Решено задач: ${progress} из 3`}>
          {[0, 1, 2].map((step) => (
            <span
              key={step}
              className={`h-1.5 w-7 rounded-full transition ${step < progress ? 'bg-accent' : 'bg-surface-2'}`}
            />
          ))}
          <span className="ml-1 text-xs text-muted">{progress}/3</span>
        </div>

        <span className="min-w-[48px] text-right font-mono text-sm font-semibold tabular-nums text-text">
          {timeLabel}
        </span>

        <button
          onClick={onToggle}
          className="inline-flex items-center gap-1.5 rounded-lg bg-accent px-3 py-1.5 text-xs font-semibold text-bg transition hover:bg-accent-2"
        >
          {isRunning ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
          {isRunning ? 'Пауза' : 'Старт'}
        </button>
        <button
          onClick={onReset}
          title="Сбросить сессию"
          className="rounded-lg border border-border bg-surface-2 p-1.5 text-muted transition hover:text-text"
        >
          <RotateCcw className="h-3.5 w-3.5" />
        </button>
        {solved && <button
          onClick={onNext}
          className="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1.5 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20"
        >
          Следующая задача <ArrowRight className="h-3.5 w-3.5" />
        </button>}
      </div>
    </div>
  )
}
