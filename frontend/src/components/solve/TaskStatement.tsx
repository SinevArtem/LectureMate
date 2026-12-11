import type { Task } from '../../data/tasks'
import { Formula } from '../ui/Formula'
import { TaskExpression } from '../ui/TaskExpression'
import { ExerciseFigure } from './ExerciseFigure'
import { cn } from '../../lib/utils'

export type ChoiceInteraction = {
  selected: number | null
  status: 'sending' | 'correct' | 'wrong' | null
  locked: boolean
}

export function TaskStatement({ task, choices, onChoose }: {
  task: Task
  choices?: ChoiceInteraction
  onChoose?: (index: number) => void
}) {
  const { details } = task
  const showEquation = task.equation && task.kind !== 'oge13'
  return (
    <div className="min-w-0 space-y-2 text-sm leading-relaxed sm:text-base">
      <p className="overflow-x-auto py-1">
        {details?.prompt ?? (task.kind === 'quadratic' ? 'Решите уравнение' : 'Вычислите')}
        {showEquation && <> <TaskExpression task={task} /></>}
      </p>
      {details?.figure && <ExerciseFigure figure={details.figure} />}
      {details?.choices && (onChoose ? (
        <div>
          <div className="grid gap-1.5 sm:grid-cols-4" role="group" aria-label="Варианты ответа">
            {details.choices.map((choice, index) => {
              const state = choices?.selected === index ? choices.status : null
              return (
                <button
                  key={index}
                  type="button"
                  onClick={() => onChoose(index)}
                  disabled={choices?.locked || state === 'sending'}
                  className={cn(
                    'control-feedback flex items-start gap-1.5 rounded-lg border px-2.5 py-1.5 text-left text-sm',
                    state === 'correct' && 'border-emerald-500/60 bg-emerald-500/10 text-emerald-200',
                    state === 'wrong' && 'border-rose-500/60 bg-rose-500/10 text-rose-200',
                    state !== 'correct' && state !== 'wrong' && 'border-border bg-bg hover:border-accent/50',
                    choices?.locked && state !== 'correct' && state !== 'wrong' && 'opacity-60',
                  )}
                >
                  <span className="font-semibold text-accent">{index + 1}.</span>
                  <Formula source={choice} />
                </button>
              )
            })}
          </div>
          <p className="mt-1 text-xs text-muted">Нажми на вариант, чтобы ответить, или запиши решение на доске.</p>
        </div>
      ) : (
        <ol className="grid gap-1.5 sm:grid-cols-4" aria-label="Варианты ответа">
          {details.choices.map((choice, index) => (
            <li key={index} className="rounded-lg border border-border bg-bg px-2.5 py-1.5 text-sm">
              <span className="mr-2 font-semibold text-accent">{index + 1}.</span><Formula source={choice} />
            </li>
          ))}
        </ol>
      ))}
    </div>
  )
}
