import fs from 'node:fs'
import http from 'node:http'
import https from 'node:https'
import path from 'node:path'
import { pipeline } from 'node:stream/promises'
import type { AddressInfo } from 'node:net'

const HOP_BY_HOP_HEADERS = new Set([
  'connection',
  'keep-alive',
  'proxy-authenticate',
  'proxy-authorization',
  'te',
  'trailer',
  'transfer-encoding',
  'upgrade',
])

const MIME_TYPES: Record<string, string> = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.map': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.gif': 'image/gif',
  '.ico': 'image/x-icon',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.otf': 'font/otf',
  '.wasm': 'application/wasm',
  '.txt': 'text/plain; charset=utf-8',
  '.webm': 'video/webm',
  '.mp3': 'audio/mpeg',
}

const APP_CSP = [
  "default-src 'self'",
  "script-src 'self'",
  "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
  "img-src 'self' data: blob: https:",
  "font-src 'self' data: https://fonts.gstatic.com",
  "connect-src 'self' data:",
  "worker-src 'self' blob:",
  "frame-ancestors 'none'",
  "base-uri 'self'",
  "form-action 'self'",
].join('; ')

export type HealthResult =
  | { ok: true; status: number; backend?: string; catalog?: string }
  | { ok: false; status?: number; error: string }

export type AppServerOptions = {
  staticDir: string
  getTargetUrl: () => string
  port?: number
  proxyTimeoutMs?: number
  logError?: (message: string) => void
}

export type AppServer = {
  url: string
  port: number
  close: () => Promise<void>
}

function filteredHeaders(headers: http.IncomingHttpHeaders): http.OutgoingHttpHeaders {
  const blocked = new Set(HOP_BY_HOP_HEADERS)
  const connection = headers.connection
  if (typeof connection === 'string') {
    for (const token of connection.split(',')) blocked.add(token.trim().toLowerCase())
  }
  const result: http.OutgoingHttpHeaders = {}
  for (const [key, value] of Object.entries(headers)) {
    if (value === undefined || blocked.has(key.toLowerCase())) continue
    result[key] = value
  }
  return result
}

export function describeNetworkError(error: unknown): string {
  const code = (error as NodeJS.ErrnoException)?.code
  switch (code) {
    case 'ECONNREFUSED':
      return 'Сервер не отвечает: соединение отклонено. Проверьте, что сервер LectureMate запущен.'
    case 'ENOTFOUND':
    case 'EAI_AGAIN':
      return 'Не удалось найти сервер по указанному адресу. Проверьте домен или IP.'
    case 'ETIMEDOUT':
    case 'UND_ERR_CONNECT_TIMEOUT':
      return 'Превышено время ожидания ответа сервера.'
    case 'CERT_HAS_EXPIRED':
    case 'UNABLE_TO_VERIFY_LEAF_SIGNATURE':
    case 'DEPTH_ZERO_SELF_SIGNED_CERT':
      return 'Ошибка SSL-сертификата сервера.'
    default:
      return error instanceof Error ? error.message : 'Не удалось подключиться к серверу.'
  }
}

export function checkServerHealth(serverUrl: string, timeoutMs = 5000): Promise<HealthResult> {
  return new Promise((resolve) => {
    let target: URL
    try {
      target = new URL(serverUrl)
    } catch {
      resolve({ ok: false, error: 'Некорректный адрес сервера.' })
      return
    }

    const basePath = target.pathname.replace(/\/+$/, '')
    const client = target.protocol === 'https:' ? https : http
    const request = client.request(
      {
        protocol: target.protocol,
        hostname: target.hostname,
        port: target.port || (target.protocol === 'https:' ? 443 : 80),
        path: `${basePath}/api/health`,
        method: 'GET',
        timeout: timeoutMs,
        headers: { Accept: 'application/json' },
      },
      (response) => {
        const chunks: Buffer[] = []
        let size = 0
        response.on('data', (chunk: Buffer) => {
          size += chunk.length
          if (size <= 65536) chunks.push(chunk)
        })
        response.on('end', () => {
          const status = response.statusCode ?? 0
          let body: Record<string, unknown> | null = null
          try {
            body = JSON.parse(Buffer.concat(chunks).toString('utf8'))
          } catch {
            body = null
          }
          if (status === 200 && body?.backend) {
            resolve({ ok: true, status, backend: String(body.backend), catalog: String(body.catalog ?? '') })
            return
          }
          const message = typeof body?.error === 'string' ? body.error : `Сервер вернул HTTP ${status}.`
          resolve({ ok: false, status, error: message })
        })
      },
    )
    request.on('timeout', () => request.destroy(Object.assign(new Error('Timeout'), { code: 'ETIMEDOUT' })))
    request.on('error', (error) => resolve({ ok: false, error: describeNetworkError(error) }))
    request.end()
  })
}

function sendJson(res: http.ServerResponse, status: number, payload: unknown) {
  if (res.headersSent) {
    res.destroy()
    return
  }
  const body = JSON.stringify(payload)
  res.writeHead(status, {
    'Content-Type': 'application/json; charset=utf-8',
    'Cache-Control': 'no-store',
    'Content-Length': Buffer.byteLength(body),
  })
  res.end(body)
}

function serveStatic(req: http.IncomingMessage, res: http.ServerResponse, staticDir: string, pathname: string) {
  if (req.method !== 'GET' && req.method !== 'HEAD') {
    sendJson(res, 405, { error: 'Метод не поддерживается.' })
    return
  }

  let decoded: string
  try {
    decoded = decodeURIComponent(pathname)
  } catch {
    sendJson(res, 400, { error: 'Некорректный путь.' })
    return
  }
  if (decoded.includes('\0')) {
    sendJson(res, 400, { error: 'Некорректный путь.' })
    return
  }

  const root = path.resolve(staticDir)
  const indexFile = path.join(root, 'index.html')
  const candidate = path.resolve(root, `.${decoded}`)
  const insideRoot = candidate === root || candidate.startsWith(root + path.sep)

  let filePath = insideRoot ? candidate : ''
  if (filePath && fs.existsSync(filePath) && fs.statSync(filePath).isDirectory()) {
    filePath = path.join(filePath, 'index.html')
  }
  if (!filePath || !fs.existsSync(filePath) || !fs.statSync(filePath).isFile()) {
    if (path.extname(decoded) !== '' && decoded !== '/') {
      sendJson(res, 404, { error: 'Файл не найден.' })
      return
    }
    filePath = indexFile
  }

  if (!fs.existsSync(filePath)) {
    res.writeHead(503, { 'Content-Type': 'text/plain; charset=utf-8', 'Cache-Control': 'no-store' })
    res.end('Интерфейс не собран. Выполните npm run build:renderer в папке desktop.')
    return
  }

  const ext = path.extname(filePath).toLowerCase()
  const isAsset = filePath.startsWith(path.join(root, 'assets') + path.sep)
  res.writeHead(200, {
    'Content-Type': MIME_TYPES[ext] ?? 'application/octet-stream',
    'Content-Length': fs.statSync(filePath).size,
    'Cache-Control': isAsset ? 'public, max-age=31536000, immutable' : 'no-cache',
    'X-Content-Type-Options': 'nosniff',
    ...(ext === '.html' ? { 'Content-Security-Policy': APP_CSP } : {}),
  })
  if (req.method === 'HEAD') {
    res.end()
    return
  }
  fs.createReadStream(filePath).pipe(res)
}

export function startAppServer(options: AppServerOptions): Promise<AppServer> {
  const timeoutMs = options.proxyTimeoutMs ?? 200_000
  const logError = options.logError ?? ((message: string) => console.error(message))

  const server = http.createServer((req, res) => {
    const parsed = new URL(req.url ?? '/', 'http://127.0.0.1')
    if (parsed.pathname === '/api' || parsed.pathname.startsWith('/api/')) {
      let target: URL
      try {
        target = new URL(options.getTargetUrl())
      } catch {
        sendJson(res, 503, { error: 'Адрес сервера LectureMate не настроен.' })
        return
      }

      const basePath = target.pathname.replace(/\/+$/, '')
      const client = target.protocol === 'https:' ? https : http
      const headers = filteredHeaders(req.headers)
      headers.host = target.host
      headers['x-forwarded-host'] = req.headers.host ?? '127.0.0.1'

      const upstream = client.request(
        {
          protocol: target.protocol,
          hostname: target.hostname,
          port: target.port || (target.protocol === 'https:' ? 443 : 80),
          path: `${basePath}${parsed.pathname}${parsed.search}`,
          method: req.method,
          headers,
          timeout: timeoutMs,
        },
        (upstreamRes) => {
          res.writeHead(upstreamRes.statusCode ?? 502, filteredHeaders(upstreamRes.headers))
          if (req.method === 'HEAD') {
            upstreamRes.resume()
            res.end()
            return
          }
          pipeline(upstreamRes, res).catch(() => {})
        },
      )

      upstream.on('timeout', () => {
        upstream.destroy(Object.assign(new Error('Превышено время ожидания ответа сервера.'), { code: 'ETIMEDOUT' }))
      })
      upstream.on('error', (error) => {
        logError(`[desktop proxy] ${req.method} ${parsed.pathname}: ${describeNetworkError(error)}`)
        sendJson(res, 503, { error: `Сервер LectureMate недоступен. ${describeNetworkError(error)}` })
      })
      res.on('close', () => {
        if (!res.writableFinished) upstream.destroy()
      })

      pipeline(req, upstream).catch(() => upstream.destroy())
      return
    }

    serveStatic(req, res, options.staticDir, parsed.pathname)
  })

  return new Promise((resolve, reject) => {
    server.once('error', reject)
    server.listen(options.port ?? 0, '127.0.0.1', () => {
      const address = server.address() as AddressInfo
      resolve({
        url: `http://127.0.0.1:${address.port}`,
        port: address.port,
        close: () =>
          new Promise<void>((done) => {
            server.closeAllConnections()
            server.close(() => done())
          }),
      })
    })
  })
}
