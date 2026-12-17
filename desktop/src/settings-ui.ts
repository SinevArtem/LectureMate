import type { HealthResult } from './server.js'
import type { LocalServerStatus, RunEvent } from './local-server.js'
import type { LocalActionResult, SaveResult, SettingsInfo } from './preload.cjs'

const desktopApi = (window as unknown as {
  lecturemateDesktop: {
    getSettings: () => Promise<SettingsInfo>
    saveServerUrl: (serverUrl: string) => Promise<SaveResult>
    checkServer: (serverUrl?: string) => Promise<HealthResult>
    closeSettings: () => Promise<void>
    chooseProjectDir: () => Promise<string | null>
    getLocalServerStatus: () => Promise<LocalServerStatus>
    startLocalServer: () => Promise<LocalActionResult>
    stopLocalServer: () => Promise<LocalActionResult>
    onLocalServerEvent: (listener: (event: RunEvent) => void) => () => void
  }
}).lecturemateDesktop

const input = document.querySelector<HTMLInputElement>('#server-url')!
const statusBox = document.querySelector<HTMLDivElement>('#status')!
const checkButton = document.querySelector<HTMLButtonElement>('#check-btn')!
const saveButton = document.querySelector<HTMLButtonElement>('#save-btn')!
const cancelButton = document.querySelector<HTMLButtonElement>('#cancel-btn')!
const versionLabel = document.querySelector<HTMLSpanElement>('#version')!
const localBadge = document.querySelector<HTMLSpanElement>('#local-badge')!
const localInfo = document.querySelector<HTMLParagraphElement>('#local-info')!
const localStartButton = document.querySelector<HTMLButtonElement>('#local-start-btn')!
const localStopButton = document.querySelector<HTMLButtonElement>('#local-stop-btn')!
const projectButton = document.querySelector<HTMLButtonElement>('#project-btn')!
const localLog = document.querySelector<HTMLPreElement>('#local-log')!

let currentProjectPath: string | null = null
let localBusy = false
let runningLocal = false

function setBusy(busy: boolean) {
  checkButton.disabled = busy
  saveButton.disabled = busy
}

function showStatus(kind: 'ok' | 'error' | 'pending', text: string) {
  statusBox.className = `status visible ${kind}`
  statusBox.textContent = text
}

function appendLog(text: string) {
  localLog.classList.add('visible')
  localLog.textContent = (localLog.textContent + text).slice(-12000)
  localLog.scrollTop = localLog.scrollHeight
}

function renderLocalStatus(status: LocalServerStatus) {
  localBusy = status.busy
  runningLocal = status.stackRunning
  if (!status.isLocal) {
    localBadge.className = 'badge'
    localBadge.textContent = 'Удалённый сервер'
    localInfo.textContent = 'Указан удалённый адрес. Локальный Docker управляется для адреса localhost или 127.0.0.1.'
  } else if (!status.dockerInstalled) {
    localBadge.className = 'badge warn'
    localBadge.textContent = 'Docker не найден'
    localInfo.textContent = 'Установите Docker Desktop для Windows, чтобы запускать сервер локально.'
  } else if (!status.projectDir) {
    localBadge.className = 'badge warn'
    localBadge.textContent = 'Нужна папка проекта'
    localInfo.textContent = 'Укажите папку проекта LectureMate (в ней должен быть compose.yaml).'
  } else if (status.stackRunning) {
    localBadge.className = 'badge ok'
    localBadge.textContent = 'Работает'
    localInfo.textContent = `Стек запущен: ${status.projectDir}`
  } else {
    localBadge.className = 'badge warn'
    localBadge.textContent = status.dockerRunning ? 'Остановлен' : 'Docker выключен'
    localInfo.textContent = status.dockerRunning
      ? `Готов к запуску: ${status.projectDir}`
      : 'Docker Desktop будет запущен автоматически при старте сервера.'
  }
  localStartButton.disabled = localBusy || !status.isLocal || !status.dockerInstalled || !status.projectDir || status.stackRunning
  localStopButton.disabled = localBusy || !status.dockerInstalled || !status.stackRunning
  projectButton.disabled = localBusy
}

async function refreshLocalStatus() {
  try {
    renderLocalStatus(await desktopApi.getLocalServerStatus())
  } catch {
    localBadge.className = 'badge warn'
    localBadge.textContent = 'Недоступно'
  }
}

function renderHealth(result: HealthResult) {
  if (result.ok) {
    const catalog = result.catalog === 'ready' ? 'каталог готов' : `каталог: ${result.catalog}`
    showStatus('ok', `Подключение успешно: ${result.backend} API, ${catalog}.`)
  } else {
    showStatus('error', result.error)
  }
}

document.querySelectorAll<HTMLButtonElement>('.preset').forEach((button) => {
  button.addEventListener('click', () => {
    input.value = button.dataset.url ?? ''
    input.focus()
    void runCheck()
  })
})

async function runCheck() {
  setBusy(true)
  showStatus('pending', 'Проверяем соединение…')
  try {
    renderHealth(await desktopApi.checkServer(input.value))
  } finally {
    setBusy(false)
  }
}

async function runLocalAction(action: () => Promise<LocalActionResult>) {
  localStartButton.disabled = true
  localStopButton.disabled = true
  projectButton.disabled = true
  try {
    const result = await action()
    if (!result.ok) appendLog(`\nОшибка: ${result.error}\n`)
    await refreshLocalStatus()
  } catch (error) {
    appendLog(`\nОшибка: ${error instanceof Error ? error.message : String(error)}\n`)
    await refreshLocalStatus()
  }
}

checkButton.addEventListener('click', () => void runCheck())

saveButton.addEventListener('click', async () => {
  setBusy(true)
  showStatus('pending', 'Сохраняем настройки…')
  try {
    const result = await desktopApi.saveServerUrl(input.value)
    if (!result.ok) {
      showStatus('error', result.error)
      return
    }
    await desktopApi.closeSettings()
  } finally {
    setBusy(false)
  }
})

localStartButton.addEventListener('click', () => {
  if (localBusy || runningLocal) return
  localLog.textContent = ''
  void runLocalAction(() => desktopApi.startLocalServer())
})

localStopButton.addEventListener('click', () => {
  if (localBusy || !runningLocal) return
  void runLocalAction(() => desktopApi.stopLocalServer())
})

projectButton.addEventListener('click', async () => {
  const chosen = await desktopApi.chooseProjectDir()
  if (chosen) {
    currentProjectPath = chosen
    await refreshLocalStatus()
  }
})

desktopApi.onLocalServerEvent((event) => {
  if (event.stream === 'status') appendLog(`\n→ ${event.text}\n`)
  else appendLog(event.text)
})

cancelButton.addEventListener('click', () => void desktopApi.closeSettings())
input.addEventListener('keydown', (event) => {
  if (event.key === 'Enter') void runCheck()
})

void desktopApi.getSettings().then((info) => {
  input.value = info.serverUrl
  currentProjectPath = info.projectPath
  versionLabel.textContent = `v${info.version}`
  void runCheck()
  void refreshLocalStatus()
})
