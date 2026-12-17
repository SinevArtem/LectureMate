import assert from 'node:assert/strict'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { isLocalServerUrl, isValidProjectDir, resolveProjectDir } from '../dist/local-server.js'
import { normalizeProjectPath } from '../dist/settings.js'
import { loadEnvFiles, parseDotEnv } from '../scripts/load-env.mjs'

test('isLocalServerUrl распознаёт локальные и удалённые адреса', () => {
  assert.equal(isLocalServerUrl('http://localhost:8080'), true)
  assert.equal(isLocalServerUrl('http://127.0.0.1:8080'), true)
  assert.equal(isLocalServerUrl('http://[::1]:8080'), true)
  assert.equal(isLocalServerUrl('https://lecturemate.example.ts.net'), false)
  assert.equal(isLocalServerUrl('http://192.168.1.20:8080'), false)
  assert.equal(isLocalServerUrl('not-a-url'), false)
})

test('папка проекта проверяется по наличию compose.yaml', () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'lecturemate-project-'))
  const project = path.join(root, 'LectureMate')
  const empty = path.join(root, 'empty')
  fs.mkdirSync(project)
  fs.mkdirSync(empty)
  fs.writeFileSync(path.join(project, 'compose.yaml'), 'services: {}\n')

  try {
    assert.equal(isValidProjectDir(project), true)
    assert.equal(isValidProjectDir(empty), false)
    assert.equal(resolveProjectDir([empty, null, project]), path.resolve(project))
    assert.equal(normalizeProjectPath(project), path.resolve(project))
    assert.throws(() => normalizeProjectPath(empty), /compose\.yaml/)
  } finally {
    fs.rmSync(root, { recursive: true, force: true })
  }
})

test('parseDotEnv читает кавычки, export и комментарии, не затирая окружение', () => {
  const parsed = parseDotEnv(`
# comment
export VITE_TLDRAW_LICENSE_KEY="tldraw-key-123"
POSTGRES_PASSWORD=super-secret # trailing comment
SINGLE='hello world'
`)
  assert.equal(parsed.VITE_TLDRAW_LICENSE_KEY, 'tldraw-key-123')
  assert.equal(parsed.POSTGRES_PASSWORD, 'super-secret')
  assert.equal(parsed.SINGLE, 'hello world')

  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lecturemate-env-'))
  const file = path.join(dir, '.env')
  fs.writeFileSync(file, 'VITE_TLDRAW_LICENSE_KEY=from-file\nEXTRA_KEY=added\n')
  try {
    const env = { VITE_TLDRAW_LICENSE_KEY: 'from-shell' }
    loadEnvFiles([file], env)
    assert.equal(env.VITE_TLDRAW_LICENSE_KEY, 'from-shell')
    assert.equal(env.EXTRA_KEY, 'added')
  } finally {
    fs.rmSync(dir, { recursive: true, force: true })
  }
})
