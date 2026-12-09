import { useEffect, useRef, useState } from 'react'
import { Eraser, Loader2, ScanLine, CircleCheck } from 'lucide-react'
import { Link } from 'react-router-dom'
import type { Editor } from 'tldraw'
import type { Task } from '../../data/tasks'
import { useFormulaRecognition } from '../../hooks/useFormulaRecognition'
import { Formula } from '../ui/Formula'

const statusClass = {
  correct: 'text-emerald-300',
  incorrect: 'text-rose-300',
  unchecked: 'text-muted',
  unreadable: 'text-amber-300',
}

function boardInstructions(task: Task) {
  if (task.kind === 'quadratic') return 'Решайте уравнение на доске, записывая действия по строкам. Здесь появятся замечания к шагам.'
  if (task.kind === 'oge7') return 'Запишите сравнения по строкам. В конце укажите номер выбранного варианта.'
  if (task.kind === 'oge9' && task.topic === 'quadratic') return 'Запишите преобразования и корни на доске. Итог для бланка запишите отдельной строкой.'
  if (task.kind === 'oge11') {
    const count = task.details?.figure?.kind === 'graphs' ? task.details.figure.graphs.length : 4
    const countWord = count === 3 ? 'три' : 'четыре'
    const example = count === 3 ? '1 2 3' : '1 2 3 4'
    return `Сопоставьте графики с вариантами. На доске запишите ${countWord} номера вариантов в порядке графиков, например: ${example}.`
  }
  if (task.kind === 'oge13') return 'Решите неравенство. В конце укажите номер выбранного варианта ответа.'
  return 'Записывайте вычисления по строкам. Для бланка запишите итог целым числом или десятичной дробью через запятую.'
}

export function AIPanel({ editor, task, onSolved }: { editor: Editor | null; task: Task; onSolved: (taskId: string) => void }) {
  const { results, isRecognizing, error, completion, autoEnabled, toggleAuto, recognize, checkValue, clear } = useFormulaRecognition(editor, task.id, onSolved)
  const [manualValue, setManualValue] = useState('')
  const log = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight
  }, [results])

  return (
    <aside className="flex h-full w-full flex-col gap-3 rounded-2xl border border-border bg-surface p-3 md:w-[340px]">
      <div className="flex items-center gap-2 px-1">
        <div className="flex h-7 w-7 items-center justify-center rounded-lg bg-accent/15">
          <ScanLine className="h-4 w-4 text-accent" />
        </div>
        <h2 className="text-sm font-medium text-text">Помощник по решению</h2>
      </div>

      <label className="flex shrink-0 items-center gap-2 px-1 text-xs text-muted">
        <input type="checkbox" checked={autoEnabled} onChange={(event) => toggleAuto(event.target.checked)} className="accent-accent" />
        Автопроверка каждые 10 секунд
      </label>

      {completion && (
        <div role="status" className="shrink-0 rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-2.5 text-sm text-emerald-300">
          <div className="flex items-center gap-2 font-medium">
            <CircleCheck className="h-4 w-4" />
            {completion.points > 0
              ? 'Задача засчитана · +' + completion.points + (completion.points === 1 ? ' балл' : ' балла')
              : completion.saved ? 'Задача уже засчитана' : 'Задача решена'}
          </div>
          {!completion.saved && (
            <p className="mt-1 text-xs text-muted">
              <Link to="/profile" target="_blank" rel="noopener" className="text-accent underline">Войди в профиль</Link> и перепроверь доску, чтобы сохранить результат.
            </p>
          )}
        </div>
      )}

      <div ref={log} role="log" aria-label="Распознанные формулы" className="min-h-0 flex-1 space-y-2 overflow-y-auto">
        {results.length === 0 && (
          <p className="rounded-xl border border-dashed border-border bg-surface-2/60 p-3 text-sm text-muted">
            {boardInstructions(task)}
          </p>
        )}
        {results.map(({ id, line, latex, status, message, manual }) => (
          <div key={id} className="rounded-xl border border-border bg-surface-2 p-3">
            <p className="mb-1 text-xs text-muted">{manual ? 'Ручной ввод' : 'Строка ' + line}</p>
            {latex && <div className="overflow-x-auto py-1 text-sm text-text"><Formula source={latex} /></div>}
            <p className={`mt-2 text-sm ${statusClass[status]}`}>{message}</p>
          </div>
        ))}
      </div>

      {error && <p role="alert" className="text-sm text-rose-300">{error}</p>}

      {task.kind === 'quadratic' && <details className="shrink-0 text-sm text-muted">
        <summary className="cursor-pointer">Ввести D вручную</summary>
        <form className="mt-2 flex gap-2" onSubmit={(event) => {
          event.preventDefault()
          if (manualValue.trim()) void checkValue(manualValue)
        }}>
          <input
            type="text"
            aria-label="Значение дискриминанта"
            value={manualValue}
            maxLength={9}
            placeholder="Значение D"
            onChange={(event) => setManualValue(event.target.value)}
            className="min-w-0 flex-1 rounded-lg border border-border bg-surface-2 px-2 py-1 text-text"
          />
          <button type="submit" disabled={isRecognizing || !manualValue.trim()} className="rounded-lg border border-border px-2 py-1 text-text disabled:opacity-50">Проверить</button>
        </form>
      </details>}

      <div className="grid shrink-0 grid-cols-[1fr_auto] gap-2">
        <button
          type="button"
          onClick={() => recognize()}
          disabled={!editor || isRecognizing}
          className="flex items-center justify-center gap-2 rounded-xl bg-accent px-3 py-2.5 text-sm font-semibold text-bg transition enabled:hover:bg-accent-2 disabled:opacity-60"
        >
          {isRecognizing ? <Loader2 className="h-4 w-4 animate-spin" /> : <ScanLine className="h-4 w-4" />}
          {isRecognizing ? 'Распознаю…' : 'Распознать с доски'}
        </button>
        <button
          type="button"
          onClick={clear}
          disabled={isRecognizing || (!results.length && !error)}
          aria-label="Очистить чат"
          title="Очистить чат"
          className="flex items-center justify-center rounded-xl border border-border bg-surface-2 px-3 text-muted transition enabled:hover:text-text disabled:opacity-50"
        >
          <Eraser className="h-4 w-4" />
        </button>
      </div>
    </aside>
  )
}
