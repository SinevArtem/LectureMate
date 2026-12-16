import assert from 'node:assert/strict'
import fs from 'node:fs'
import http from 'node:http'
import os from 'node:os'
import path from 'node:path'
import { after, before, test } from 'node:test'
import { checkServerHealth, startAppServer } from '../dist/server.js'
import { loadSettings, normalizeServerUrl, saveSettings } from '../dist/settings.js'

let staticDir
let upstream
let upstreamUrl
let lastUpstreamRequest
let appServer
let targetUrl

before(async () => {
  staticDir = fs.mkdtempSync(path.join(os.tmpdir(), 'lecturemate-static-'))
  fs.mkdirSync(path.join(staticDir, 'assets'))
  fs.writeFileSync(path.join(staticDir, 'index.html'), '<!doctype html><html><body>LectureMate SPA</body></html>')
  fs.writeFileSync(path.join(staticDir, 'assets', 'app-123.js'), 'console.log("ok")')

  upstream = http.createServer(async (req, res) => {
    const chunks = []
    for await (const chunk of req) chunks.push(chunk)
    const body = Buffer.concat(chunks)
    lastUpstreamRequest = {
      method: req.method,
      url: req.url,
      headers: req.headers,
      body,
    }

    if (req.url === '/api/health') {
      res.writeHead(200, { 'Content-Type': 'application/json; charset=utf-8' })
      res.end(JSON.stringify({ backend: 'go', catalog: 'ready' }))
      return
    }
    if (req.url === '/api/auth/login') {
      res.writeHead(200, {
        'Content-Type': 'application/json; charset=utf-8',
        'Set-Cookie': [
          '__Host-lecturemate_session=abc123; Path=/; Max-Age=1209600; HttpOnly; Secure; SameSite=Lax',
          'other=1; Path=/',
        ],
      })
      res.end(JSON.stringify({ username: 'student' }))
      return
    }
    if (req.url?.startsWith('/api/recognize')) {
      res.writeHead(200, { 'Content-Type': 'application/json; charset=utf-8' })
      res.end(JSON.stringify({ rows: [{ line: 1, latex: 'x = 2', status: 'correct', message: '' }], bytes: body.length }))
      return
    }
    res.writeHead(404, { 'Content-Type': 'application/json; charset=utf-8' })
    res.end(JSON.stringify({ error: 'Маршрут не найден.' }))
  })
  await new Promise((resolve) => upstream.listen(0, '127.0.0.1', resolve))
  upstreamUrl = `http://127.0.0.1:${upstream.address().port}`
  targetUrl = upstreamUrl

  appServer = await startAppServer({
    staticDir,
    getTargetUrl: () => targetUrl,
    logError: () => {},
  })
})

after(async () => {
  await appServer?.close()
  upstream?.closeAllConnections()
  upstream?.close()
  fs.rmSync(staticDir, { recursive: true, force: true })
})

test('normalizeServerUrl валидирует и нормализует адреса', () => {
  assert.equal(normalizeServerUrl('  http://localhost:8080/  '), 'http://localhost:8080')
  assert.equal(normalizeServerUrl('https://lecturemate.example.ts.net///'), 'https://lecturemate.example.ts.net')
  assert.throws(() => normalizeServerUrl('ftp://example.com'))
  assert.throws(() => normalizeServerUrl('not a url'))
  assert.throws(() => normalizeServerUrl(''))
})

test('настройки сохраняются и загружаются, битый файл заменяется значением по умолчанию', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lecturemate-settings-'))
  const file = path.join(dir, 'settings.json')
  assert.equal(loadSettings(file).serverUrl, 'http://localhost:8080')
  saveSettings(file, { serverUrl: 'https://lecturemate.example.ts.net' })
  assert.deepEqual(loadSettings(file), { serverUrl: 'https://lecturemate.example.ts.net' })
  fs.writeFileSync(file, '{broken json')
  assert.equal(loadSettings(file).serverUrl, 'http://localhost:8080')
  fs.rmSync(dir, { recursive: true, force: true })
})

test('раздаёт статику и index.html для маршрутов React Router', async () => {
  const root = await fetch(`${appServer.url}/`)
  assert.equal(root.status, 200)
  assert.match(await root.text(), /LectureMate SPA/)

  const route = await fetch(`${appServer.url}/profile/artem`)
  assert.equal(route.status, 200)
  assert.match(await route.text(), /LectureMate SPA/)

  const asset = await fetch(`${appServer.url}/assets/app-123.js`)
  assert.equal(asset.status, 200)
  assert.match(asset.headers.get('cache-control'), /immutable/)

  const missing = await fetch(`${appServer.url}/assets/missing.js`)
  assert.equal(missing.status, 404)

  const traversal = await fetch(`${appServer.url}/..%2f..%2fpackage.json`)
  assert.notEqual(traversal.status, 200)
})

test('проксирует GET /api/health и проверку здоровья сервера', async () => {
  const health = await checkServerHealth(appServer.url)
  assert.deepEqual(health, { ok: true, status: 200, backend: 'go', catalog: 'ready' })

  const viaBasePath = await checkServerHealth(`${appServer.url}/`)
  assert.equal(viaBasePath.ok, true)
})

test('проксирует вход и сохраняет все Set-Cookie без изменений', async () => {
  const response = await fetch(`${appServer.url}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username: 'student', password: 'super-secret-password' }),
  })
  assert.equal(response.status, 200)
  const cookies = response.headers.getSetCookie()
  assert.equal(cookies.length, 2)
  assert.match(cookies[0], /__Host-lecturemate_session=abc123/)
  assert.match(cookies[0], /HttpOnly/)
  assert.match(cookies[0], /Secure/)
  assert.deepEqual(JSON.parse(lastUpstreamRequest.body.toString()), {
    username: 'student',
    password: 'super-secret-password',
  })
  assert.equal(lastUpstreamRequest.headers['sec-fetch-site'], undefined)
})

test('проксирует бинарный PNG-снимок доски и query-параметры', async () => {
  const png = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0xff, 0x7f])
  const response = await fetch(`${appServer.url}/api/recognize?task=quadratic-1`, {
    method: 'POST',
    headers: { 'Content-Type': 'image/png' },
    body: png,
  })
  assert.equal(response.status, 200)
  const data = await response.json()
  assert.equal(data.bytes, png.length)
  assert.equal(data.rows[0].latex, 'x = 2')
  assert.equal(lastUpstreamRequest.url, '/api/recognize?task=quadratic-1')
  assert.ok(lastUpstreamRequest.body.equals(png))
})

test('возвращает понятную ошибку 503, когда сервер выключен', async () => {
  const previous = targetUrl
  targetUrl = 'http://127.0.0.1:1'
  try {
    const response = await fetch(`${appServer.url}/api/tasks`)
    assert.equal(response.status, 503)
    const data = await response.json()
    assert.match(data.error, /Сервер LectureMate недоступен/)

    const health = await checkServerHealth(targetUrl)
    assert.equal(health.ok, false)
  } finally {
    targetUrl = previous
  }
})
