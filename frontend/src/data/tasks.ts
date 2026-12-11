export type Difficulty = 'easy' | 'medium' | 'hard'
export type TaskKind = 'quadratic' | 'oge6' | 'oge7' | 'oge8' | 'oge9' | 'oge10' | 'oge11' | 'oge12' | 'oge13' | 'oge14'

export const taskKindLabel: Record<TaskKind, string> = {
  quadratic: 'Квадратное уравнение',
  oge6: 'Задание 6 ОГЭ',
  oge7: 'Задание 7 ОГЭ',
  oge8: 'Задание 8 ОГЭ',
  oge9: 'Задание 9 ОГЭ',
  oge10: 'Задание 10 ОГЭ',
  oge11: 'Задание 11 ОГЭ',
  oge12: 'Задание 12 ОГЭ',
  oge13: 'Задание 13 ОГЭ',
  oge14: 'Задание 14 ОГЭ',
}

export const ogeTopicLabel = {
  common: 'Обыкновенные дроби',
  decimal: 'Десятичные дроби',
  mixed: 'Обыкновенные и десятичные дроби',
  'powers-roots': 'Степени и корни',
  inequalities: 'Неравенства',
  comparison: 'Сравнение чисел',
  'number-line': 'Числа на прямой',
  linear: 'Линейные уравнения',
  quadratic: 'Квадратные уравнения',
  diagrams: 'Диаграммы событий и деревья вероятностей',
  probability: 'Классические вероятности',
  theorems: 'Статистика и теоремы о вероятностях',
  graphs: 'Графики функций',
  transforms: 'Растяжения и сдвиги',
  formulas: 'Расчёты по формулам',
  systems: 'Неравенства, системы неравенств',
  progressions: 'Задачи на прогрессии',
} as const
export type OgeTopic = keyof typeof ogeTopicLabel

export const topicsByKind: Record<TaskKind, OgeTopic[]> = {
  quadratic: [],
  oge6: ['common', 'decimal', 'mixed'],
  oge7: ['inequalities', 'comparison', 'number-line'],
  oge8: ['powers-roots'],
  oge9: ['linear', 'quadratic'],
  oge10: ['diagrams', 'probability', 'theorems'],
  oge11: ['graphs', 'transforms'],
  oge12: ['formulas'],
  oge13: ['systems'],
  oge14: ['progressions'],
}

export type TaskFigure =
  | { kind: 'axis'; ticks: number[]; points: { at: number; label: string }[] }
  | { kind: 'venn' | 'tree'; values: string[] }
  | { kind: 'graphs'; graphs: { label: string; points: { x: number; y: number }[] }[] }

export type Task = {
  id: string
  equation: string
  difficulty: Difficulty
  kind: TaskKind
  topic?: OgeTopic
  details?: { prompt: string; figure?: TaskFigure; choices?: string[]; hint?: string }
}

export const difficultyOrder: Difficulty[] = ['easy', 'medium', 'hard']
export const difficultyLabel: Record<Difficulty, string> = {
  easy: 'Лёгкая',
  medium: 'Средняя',
  hard: 'Сложная',
}

async function get<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(path, { signal })
  const data = await response.json().catch(() => null)
  if (response.status === 404 && (!data || data.error === 'Маршрут не найден.')) {
    throw new Error('Маршрут каталога отсутствует. Проверьте, что запущен актуальный Go-backend.')
  }
  if (!response.ok || !data) {
    throw new Error(data?.error ?? 'Серверный каталог недоступен. Попробуйте позже.')
  }
  return data
}

export async function fetchTask(id: string, signal?: AbortSignal) {
  const { task } = await get<{ task: Task }>('/api/tasks/' + encodeURIComponent(id), signal)
  return task
}

export async function fetchNextTask(current: Task, difficulty?: Difficulty, signal?: AbortSignal) {
  const params = new URLSearchParams({ exclude: current.id, kind: current.kind })
  if (current.topic) params.set('topic', current.topic)
  if (difficulty) params.set('difficulty', difficulty)
  const { task } = await get<{ task: Task }>('/api/tasks/next?' + params, signal)
  return task
}

export function fetchTaskPage(kind: TaskKind, topic: OgeTopic | '', difficulty: string, query: string, offset: number, signal: AbortSignal) {
  const params = new URLSearchParams({ kind, topic, difficulty, q: query.trim(), offset: String(offset) })
  return get<{ tasks: Task[]; hasMore: boolean }>('/api/tasks?' + params, signal)
}

export type AnswerResult = {
  correct: boolean
  message?: string
  hint?: string
  completion?: { saved: boolean; points: number }
}

export async function submitAnswer(taskId: string, value: string) {
  const response = await fetch('/api/answer?' + new URLSearchParams({ task: taskId }), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ value }),
  })
  const data = await response.json().catch(() => null)
  if (!response.ok || !data) {
    throw new Error(data?.error ?? 'Не удалось проверить ответ. Попробуйте позже.')
  }
  return data as AnswerResult
}
