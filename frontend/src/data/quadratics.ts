export type Difficulty = 'easy' | 'medium' | 'hard'

export type Task = {
  id: string
  equation: string
  difficulty: Difficulty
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

export async function fetchNextTask(exclude: string, difficulty?: Difficulty, signal?: AbortSignal) {
  const params = new URLSearchParams({ exclude })
  if (difficulty) params.set('difficulty', difficulty)
  const { task } = await get<{ task: Task }>('/api/tasks/next?' + params, signal)
  return task
}

export function fetchTaskPage(difficulty: string, query: string, offset: number, signal: AbortSignal) {
  const params = new URLSearchParams({ difficulty, q: query.trim(), offset: String(offset) })
  return get<{ tasks: Task[]; hasMore: boolean }>('/api/tasks?' + params, signal)
}
