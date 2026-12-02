import type { Task } from './quadratics'

export type Profile = {
  username: string
  stats: Record<'solved' | 'points' | 'easy' | 'medium' | 'hard', number>
  tasks: (Task & { points: number; solvedAt: string })[]
  hasMore: boolean
}

async function apiError(response: Response) {
  const body = await response.json().catch(() => null)
  return new Error(body?.error ?? 'Сервис профиля недоступен. Попробуйте позже.')
}

export async function fetchProfile(offset: number, signal: AbortSignal): Promise<Profile | null> {
  const response = await fetch('/api/profile?' + new URLSearchParams({ offset: String(offset) }), { signal })
  if (response.status === 401) return null
  if (!response.ok) throw await apiError(response)
  return response.json()
}

export async function accountAction(action: 'login' | 'register' | 'logout', credentials?: { username: string; password: string }) {
  const response = await fetch('/api/auth/' + action, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(credentials ?? {}),
  })
  if (!response.ok) throw await apiError(response)
}
