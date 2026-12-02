import type { Task } from './quadratics'

export type Student = {
  username: string
  avatarUpdatedAt: string | null
}

export type FriendEntry = Student & {
  relationship: 'none' | 'incoming' | 'outgoing' | 'friend'
}

export type Profile = Student & {
  stats: Record<'solved' | 'points' | 'easy' | 'medium' | 'hard', number>
  tasks: (Task & { points: number; solvedAt: string })[]
  hasMore: boolean
  activity: { start: string; today: string; days: Record<string, number> }
}

async function apiError(response: Response) {
  const body = await response.json().catch(() => null)
  return new Error(body?.error ?? 'Сервис профиля недоступен. Попробуйте позже.')
}

const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'

export async function fetchProfile(offset: number, day: string, username: string, signal: AbortSignal): Promise<Profile | null> {
  const params = new URLSearchParams({ offset: String(offset), timeZone })
  if (day) params.set('day', day)
  const path = username ? '/api/profile/' + encodeURIComponent(username) : '/api/profile'
  const response = await fetch(path + '?' + params, { signal })
  if (response.status === 401) return null
  if (!response.ok) throw await apiError(response)
  return response.json()
}

export async function accountAction(action: 'login' | 'register' | 'logout', credentials?: { username: string; password: string }) {
  await jsonAction('/api/auth/' + action, 'POST', credentials)
}

async function jsonAction(path: string, method: 'POST' | 'DELETE', body = {}) {
  const response = await fetch(path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!response.ok) throw await apiError(response)
}

export async function saveAvatar(file: File | null) {
  if (!file) return jsonAction('/api/profile/avatar', 'DELETE')
  if (file.size > 4 * 1024 * 1024) throw new Error('Аватарка должна занимать не больше 4 МБ.')
  if (file.type !== 'image/png' && file.type !== 'image/jpeg') throw new Error('Выберите изображение JPEG или PNG.')
  const response = await fetch('/api/profile/avatar', {
    method: 'PUT',
    headers: { 'Content-Type': file.type },
    body: file,
  })
  if (!response.ok) throw await apiError(response)
}

export async function fetchFriends(query: string, signal: AbortSignal): Promise<FriendEntry[] | null> {
  const path = query ? '/api/friends/search?' + new URLSearchParams({ q: query }) : '/api/friends'
  const response = await fetch(path, { signal })
  if (response.status === 401) return null
  if (!response.ok) throw await apiError(response)
  return response.json()
}

export async function fetchFriendRequests(signal: AbortSignal): Promise<boolean | null> {
  const response = await fetch('/api/friends/requests', { signal })
  if (response.status === 401) return null
  if (!response.ok) throw await apiError(response)
  const { hasIncoming }: { hasIncoming: boolean } = await response.json()
  return hasIncoming
}

export function friendAction(username: string, action: 'request' | 'accept' | 'delete') {
  const path = '/api/friends/' + encodeURIComponent(username)
  return action === 'delete' ? jsonAction(path, 'DELETE') : jsonAction(path + '/' + action, 'POST')
}
