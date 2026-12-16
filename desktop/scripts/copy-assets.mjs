import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const desktopDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
fs.mkdirSync(path.join(desktopDir, 'dist'), { recursive: true })
fs.copyFileSync(path.join(desktopDir, 'src', 'settings.html'), path.join(desktopDir, 'dist', 'settings.html'))
