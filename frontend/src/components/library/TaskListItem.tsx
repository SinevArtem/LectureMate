import { Link } from 'react-router-dom'
import { ArrowRight } from 'lucide-react'
import { difficultyLabel, ogeTopicLabel, type Task } from '../../data/tasks'
import { TaskExpression } from '../ui/TaskExpression'
import { Formula } from '../ui/Formula'
import { ExerciseFigure } from '../solve/ExerciseFigure'
import { cn } from '../../lib/utils'

const difficultyStyle = {
  easy: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
  medium: 'bg-accent/15 text-accent border-accent/30',
  hard: 'bg-rose-500/15 text-rose-300 border-rose-500/30',
} as const

// plainPreview strips the light LaTeX markup used in prompts so the library
// card shows readable text for tasks without an equation field.
function plainPreview(prompt: string) {
  const text = prompt
    .replace(/\\frac\{(-?[0-9]+)\}\{([0-9]+)\}/g, '$1/$2')
    .replace(/\\sqrt\{([^}]*)\}/g, '√($1)')
    .replace(/\^\{?2\}?/g, '²')
    .replace(/\\cdot|\\,|\\;/g, '·')
    .replace(/\\[a-zA-Z]+/g, '')
    .replace(/\s+/g, ' ')
    .trim()
  return text.length > 170 ? text.slice(0, 170).trimEnd() + '…' : text
}

export function TaskListItem({ task }: { task: Task }) {
  const { details } = task
  const preview = !task.equation && details?.prompt ? plainPreview(details.prompt) : ''
  return (
    <Link
      to={`/solve?task=${task.id}`}
      className="group block rounded-2xl border border-border bg-surface p-4 transition hover:-translate-y-0.5 hover:border-accent/50"
    >
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2 text-xs">
            <span
              className={cn(
                'rounded-md border px-2 py-0.5 font-medium',
                difficultyStyle[task.difficulty],
              )}
            >
              {difficultyLabel[task.difficulty]}
            </span>
            {task.topic && <span className="text-muted">{ogeTopicLabel[task.topic]}</span>}
          </div>
          <p className="mt-2 overflow-x-auto py-1 text-sm leading-relaxed text-text">
            {task.equation ? <TaskExpression task={task} /> : preview || 'Задача с выбором ответа'}
          </p>
          {details?.figure && (
            <div className="mt-1 [&>svg]:max-w-[250px]">
              <ExerciseFigure figure={details.figure} />
            </div>
          )}
          {details?.choices && (
            <div className="mt-1.5 flex flex-wrap gap-1.5 text-xs text-text">
              {details.choices.map((choice, index) => (
                <span key={index} className="rounded-md border border-border bg-bg px-2 py-0.5">
                  <span className="mr-1 font-semibold text-accent">{index + 1}.</span>
                  <Formula source={choice} />
                </span>
              ))}
            </div>
          )}
        </div>

        <div className="mt-1 flex items-center gap-1 text-sm text-muted transition group-hover:text-accent">
          <span className="hidden sm:inline">Решать</span>
          <ArrowRight className="h-4 w-4 transition group-hover:translate-x-0.5" />
        </div>
      </div>
    </Link>
  )
}
