import fs from 'node:fs'
import path from 'node:path'

export const DEFAULT_SERVER_URL = (process.env.LECTUREMATE_SERVER_URL ?? '').trim() || 'http://localhost:8080'

export type DesktopSettings = {
  serverUrl: string
}

export function normalizeServerUrl(raw: string): string {
  const value = raw.trim()
  if (!value) throw new Error('Укажите адрес сервера.')
  let url: URL
  try {
    url = new URL(value)
  } catch {
    throw new Error('Некорректный адрес. Пример: http://localhost:8080 или https://lecturemate.example.ts.net')
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw new Error('Адрес должен начинаться с http:// или https://.')
  }
  if (url.username || url.password) {
    throw new Error('Не указывайте логин и пароль в адресе сервера.')
  }
  if (url.search || url.hash) {
    throw new Error('Адрес сервера не должен содержать параметры запроса или якорь.')
  }
  return `${url.origin}${url.pathname.replace(/\/+$/, '')}`
}

export function loadSettings(filePath: string): DesktopSettings {
  try {
    const raw = JSON.parse(fs.readFileSync(filePath, 'utf8')) as Partial<DesktopSettings>
    if (typeof raw.serverUrl === 'string') {
      return { serverUrl: normalizeServerUrl(raw.serverUrl) }
    }
  } catch {
    // Отсутствующий или повреждённый файл настроек заменяется значениями по умолчанию.
  }
  return { serverUrl: normalizeServerUrl(DEFAULT_SERVER_URL) }
}

export function saveSettings(filePath: string, settings: DesktopSettings): void {
  fs.mkdirSync(path.dirname(filePath), { recursive: true })
  const tempPath = `${filePath}.${process.pid}.tmp`
  fs.writeFileSync(tempPath, `${JSON.stringify(settings, null, 2)}\n`, { mode: 0o600 })
  fs.renameSync(tempPath, filePath)
}
