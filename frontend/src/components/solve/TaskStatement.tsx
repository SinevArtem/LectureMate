import type { Task } from '../../data/tasks'
import { Formula } from '../ui/Formula'
import { TaskExpression } from '../ui/TaskExpression'
import { ExerciseFigure } from './ExerciseFigure'

export function TaskStatement({ task }: { task: Task }) {
  const { details } = task
  const showEquation = task.equation && task.kind !== 'oge13'
  return (
    <div className="min-w-0 space-y-2 text-sm leading-relaxed sm:text-base">
      <p className="overflow-x-auto py-1">
        {details?.prompt ?? (task.kind === 'quadratic' ? 'Решите уравнение' : 'Вычислите')}
        {showEquation && <> <TaskExpression task={task} /></>}
      </p>
      {details?.figure && <ExerciseFigure figure={details.figure} />}
      {details?.choices && (
        <ol className="grid gap-1.5 sm:grid-cols-4" aria-label="Варианты ответа">
          {details.choices.map((choice, index) => (
            <li key={index} className="rounded-lg border border-border bg-bg px-2.5 py-1.5 text-sm">
              <span className="mr-2 font-semibold text-accent">{index + 1}.</span><Formula source={choice} />
            </li>
          ))}
        </ol>
      )}
    </div>
  )
}
