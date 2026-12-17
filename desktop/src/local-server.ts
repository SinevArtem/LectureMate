import { spawn, spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { checkServerHealth } from './server.js'

export type LocalServerStatus = {
  isLocal: boolean
  projectDir: string | null
  dockerInstalled: boolean
  dockerRunning: boolean
  stackRunning: boolean
  busy: boolean
}

export type RunEvent = {
  stream: 'out' | 'err' | 'status'
  text: string
}

export type LocalServerDeps = {
  getServerUrl: () => string
  getProjectDir: () => string | null
  setProjectDir: (dir: string) => void
  onEvent: (event: RunEvent) => void
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

export function isLocalServerUrl(rawUrl: string): boolean {
  try {
    const url = new URL(rawUrl)
    return ['localhost', '127.0.0.1', '[::1]'].includes(url.hostname.toLowerCase())
  } catch {
    return false
  }
}

export function isValidProjectDir(dir: string | null | undefined): dir is string {
  return Boolean(dir && fs.existsSync(path.join(dir, 'compose.yaml')))
}

export function resolveProjectDir(candidates: Array<string | null | undefined>): string | null {
  for (const dir of candidates) {
    if (isValidProjectDir(dir)) return path.resolve(dir)
  }
  return null
}

export function findDockerCli(): string | null {
  const lookup = spawnSync(process.platform === 'win32' ? 'where' : 'which', ['docker'], {
    encoding: 'utf8',
    windowsHide: true,
  })
  if (lookup.status === 0) {
    const first = lookup.stdout.split(/\r?\n/).map((line) => line.trim()).find(Boolean)
    if (first) return first
  }
  const candidates: string[] = []
  if (process.platform === 'win32') {
    const programFiles = process.env['ProgramFiles'] ?? 'C:\\Program Files'
    candidates.push(
      path.join(programFiles, 'Docker', 'Docker', 'resources', 'bin', 'docker.exe'),
      path.join(programFiles, 'Docker', 'Docker', 'resources', 'bin', 'docker.com'),
    )
  } else {
    candidates.push('/usr/local/bin/docker', '/usr/bin/docker', '/bin/docker')
  }
  return candidates.find((candidate) => fs.existsSync(candidate)) ?? null
}

export function findDockerDesktop(): string | null {
  if (process.platform !== 'win32') return null
  const programFiles = process.env['ProgramFiles'] ?? 'C:\\Program Files'
  const exe = path.join(programFiles, 'Docker', 'Docker', 'Docker Desktop.exe')
  return fs.existsSync(exe) ? exe : null
}

export function runCommand(
  file: string,
  args: string[],
  options: { cwd?: string; timeoutMs?: number; onEvent?: (event: RunEvent) => void } = {},
): Promise<{ code: number; output: string }> {
  return new Promise((resolve) => {
    const child = spawn(file, args, {
      cwd: options.cwd,
      windowsHide: true,
      stdio: ['ignore', 'pipe', 'pipe'],
    })
    let output = ''
    const timer = options.timeoutMs
      ? setTimeout(() => {
          try { child.kill() } catch { /* уже завершился */ }
        }, options.timeoutMs)
      : null
    const onData = (stream: 'out' | 'err') => (chunk: Buffer) => {
      const text = chunk.toString('utf8')
      if (output.length < 65536) output += text
      options.onEvent?.({ stream, text })
    }
    child.stdout?.on('data', onData('out'))
    child.stderr?.on('data', onData('err'))
    child.on('error', (error) => {
      if (timer) clearTimeout(timer)
      options.onEvent?.({ stream: 'err', text: error.message })
      resolve({ code: -1, output })
    })
    child.on('close', (code) => {
      if (timer) clearTimeout(timer)
      resolve({ code: code ?? -1, output })
    })
  })
}

export class LocalServerManager {
  private active: Promise<void> | null = null

  constructor(private readonly deps: LocalServerDeps) {}

  get busy() {
    return this.active !== null
  }

  async status(): Promise<LocalServerStatus> {
    const serverUrl = this.deps.getServerUrl()
    const isLocal = isLocalServerUrl(serverUrl)
    const projectDir = this.deps.getProjectDir()
    const docker = findDockerCli()
    let dockerRunning = false
    let stackRunning = false
    if (docker) {
      const info = await runCommand(docker, ['info', '--format', '{{.ServerVersion}}'], { timeoutMs: 5000 })
      dockerRunning = info.code === 0
      if (dockerRunning && projectDir) {
        const ps = await runCommand(docker, ['compose', 'ps', '--status', 'running', '--services'], {
          cwd: projectDir,
          timeoutMs: 8000,
        })
        const services = new Set(ps.output.split(/\r?\n/).map((line) => line.trim()).filter(Boolean))
        stackRunning = services.has('frontend') && services.has('backend') && services.has('database')
      }
    }
    return { isLocal, projectDir, dockerInstalled: Boolean(docker), dockerRunning, stackRunning, busy: this.busy }
  }

  async start(): Promise<void> {
    if (this.active) return this.active
    this.active = this.startInternal().finally(() => {
      this.active = null
    })
    return this.active
  }

  async stop(): Promise<void> {
    if (this.active) return this.active
    this.active = this.stopInternal().finally(() => {
      this.active = null
    })
    return this.active
  }

  private emit(text: string) {
    this.deps.onEvent({ stream: 'status', text })
  }

  private async ensureDockerReady(): Promise<string> {
    const docker = findDockerCli()
    if (!docker) {
      throw new Error('Docker не найден. Установите Docker Desktop для Windows с https://www.docker.com/products/docker-desktop/')
    }
    const info = await runCommand(docker, ['info', '--format', '{{.ServerVersion}}'], { timeoutMs: 6000 })
    if (info.code === 0) return docker

    const desktop = findDockerDesktop()
    if (!desktop) {
      throw new Error('Docker Engine не запущен. Откройте Docker Desktop и повторите попытку.')
    }
    this.emit('Запускаем Docker Desktop…')
    const child = spawn(desktop, [], { detached: true, stdio: 'ignore', windowsHide: false })
    child.unref()
    const deadline = Date.now() + 150_000
    while (Date.now() < deadline) {
      await sleep(4000)
      const probe = await runCommand(docker, ['info', '--format', '{{.ServerVersion}}'], { timeoutMs: 6000 })
      if (probe.code === 0) {
        this.emit('Docker Desktop запущен.')
        return docker
      }
    }
    throw new Error('Docker Desktop запускался слишком долго. Подождите пару минут и повторите.')
  }

  private async startInternal(): Promise<void> {
    const projectDir = this.deps.getProjectDir()
    if (!isValidProjectDir(projectDir)) {
      throw new Error('Папка проекта LectureMate не найдена. Укажите её в настройках подключения (там должен быть compose.yaml).')
    }
    const docker = await this.ensureDockerReady()
    const hasGpuOverlay = fs.existsSync(path.join(projectDir, 'compose.gpu.yaml'))
    const hasNvidia = spawnSync('nvidia-smi', ['-L'], { windowsHide: true }).status === 0
    const useGpu = hasGpuOverlay && hasNvidia

    const composeArgs = (gpu: boolean) => [
      'compose',
      '-f', 'compose.yaml',
      ...(gpu ? ['-f', 'compose.gpu.yaml'] : []),
      'up', '-d', '--build',
    ]

    this.emit(useGpu ? 'Собираем и запускаем LectureMate (GPU-режим)…' : 'Собираем и запускаем LectureMate…')
    let result = await runCommand(docker, composeArgs(useGpu), {
      cwd: projectDir,
      onEvent: this.deps.onEvent,
    })
    if (result.code !== 0 && useGpu && /gpu|nvidia|device driver|wsl/i.test(result.output)) {
      this.emit('GPU-контейнер не запустился — повторяем без GPU (на CPU).')
      result = await runCommand(docker, composeArgs(false), {
        cwd: projectDir,
        onEvent: this.deps.onEvent,
      })
    }
    if (result.code !== 0) {
      const lines = result.output.trim().split(/\r?\n/).filter(Boolean).slice(-8).join('\n')
      throw new Error(`Не удалось запустить стек LectureMate:\n${lines}`)
    }

    this.emit('Ждём готовности API и каталога задач…')
    const serverUrl = this.deps.getServerUrl()
    const deadline = Date.now() + 180_000
    while (Date.now() < deadline) {
      const health = await checkServerHealth(serverUrl, 4000)
      if (health.ok && health.catalog === 'ready') {
        this.emit('Локальный сервер LectureMate готов к работе.')
        return
      }
      await sleep(3000)
    }
    throw new Error('Контейнеры запущены, но API пока не ответил. Посмотрите логи командой: docker compose logs backend')
  }

  private async stopInternal(): Promise<void> {
    const projectDir = this.deps.getProjectDir()
    if (!isValidProjectDir(projectDir)) throw new Error('Папка проекта LectureMate не указана.')
    const docker = findDockerCli()
    if (!docker) throw new Error('Docker не найден.')
    this.emit('Останавливаем контейнеры LectureMate (база и модель сохраняются)…')
    const result = await runCommand(docker, ['compose', 'down'], {
      cwd: projectDir,
      onEvent: this.deps.onEvent,
    })
    if (result.code !== 0) {
      throw new Error('Не удалось остановить контейнеры. Проверьте, что Docker Desktop запущен.')
    }
    this.emit('Локальный сервер остановлен. Данные аккаунтов и прогресса сохранены.')
  }
}
