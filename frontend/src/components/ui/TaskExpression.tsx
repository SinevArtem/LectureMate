import type { Task } from '../../data/tasks'
import { Formula } from './Formula'

export function TaskExpression({ task }: { task: Task }) {
  if (!task.equation) return task.details?.prompt
  if (task.kind === 'quadratic') return task.equation

  const latex = task.kind === 'oge6'
    ? task.equation.replace(/([0-9]+)\/([0-9]+)/g, '\\frac{$1}{$2}')
    : task.equation
  return <Formula source={latex} />
}
