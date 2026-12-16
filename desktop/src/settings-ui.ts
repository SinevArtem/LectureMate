import type { HealthResult } from './server.js'
import type { SaveResult, SettingsInfo } from './preload.cjs'

const desktopApi = (window as unknown as {
  lecturemateDesktop: {
    getSettings: () => Promise<SettingsInfo>
    saveServerUrl: (serverUrl: string) => Promise<SaveResult>
    checkServer: (serverUrl?: string) => Promise<HealthResult>
    closeSettings: () => Promise<void>
  }
}).lecturemateDesktop

const input = document.querySelector<HTMLInputElement>('#server-url')!
const statusBox = document.querySelector<HTMLDivElement>('#status')!
const checkButton = document.querySelector<HTMLButtonElement>('#check-btn')!
const saveButton = document.querySelector<HTMLButtonElement>('#save-btn')!
const cancelButton = document.querySelector<HTMLButtonElement>('#cancel-btn')!
const versionLabel = document.querySelector<HTMLSpanElement>('#version')!

function setBusy(busy: boolean) {
  checkButton.disabled = busy
  saveButton.disabled = busy
}

function showStatus(kind: 'ok' | 'error' | 'pending', text: string) {
  statusBox.className = `status visible ${kind}`
  statusBox.textContent = text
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

cancelButton.addEventListener('click', () => void desktopApi.closeSettings())
input.addEventListener('keydown', (event) => {
  if (event.key === 'Enter') void runCheck()
})

void desktopApi.getSettings().then((info) => {
  input.value = info.serverUrl
  versionLabel.textContent = `v${info.version}`
  void runCheck()
})
