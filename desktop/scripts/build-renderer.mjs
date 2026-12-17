import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

import { loadEnvFiles } from './load-env.mjs'

const desktopDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const rootDir = path.resolve(desktopDir, '..')
const frontendDir = path.resolve(rootDir, 'frontend')
const outDir = path.resolve(desktopDir, 'renderer-dist')
const viteBin = path.resolve(frontendDir, 'node_modules', 'vite', 'bin', 'vite.js')

if (!fs.existsSync(viteBin)) {
  console.error('Не найдены зависимости frontend. Сначала выполните: cd frontend && npm ci')
  process.exit(1)
}

loadEnvFiles([path.join(frontendDir, '.env'), path.join(rootDir, '.env')])

const result = spawnSync(process.execPath, [viteBin, 'build', '--outDir', outDir, '--emptyOutDir'], {
  cwd: frontendDir,
  stdio: 'inherit',
  env: process.env,
})

if (result.error) {
  console.error(result.error)
  process.exit(1)
}
process.exit(result.status ?? 1)
