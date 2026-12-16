import { app, BrowserWindow, dialog, ipcMain, Menu, shell } from 'electron'
import type { MenuItemConstructorOptions, MessageBoxOptions } from 'electron'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { checkServerHealth, startAppServer } from './server.js'
import type { AppServer } from './server.js'
import { DEFAULT_SERVER_URL, loadSettings, normalizeServerUrl, saveSettings } from './settings.js'
import type { DesktopSettings } from './settings.js'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const rendererDir = path.join(__dirname, '..', 'renderer-dist')
const iconPath = path.join(__dirname, '..', 'assets', 'icon.png')
const preloadPath = path.join(__dirname, 'preload.cjs')
const settingsPagePath = path.join(__dirname, 'settings.html')
const settingsFilePath = path.join(app.getPath('userData'), 'settings.json')

let settings: DesktopSettings = loadSettings(settingsFilePath)
let localServer: AppServer | null = null
let mainWindow: BrowserWindow | null = null
let settingsWindow: BrowserWindow | null = null
let startupPromptShown = false

function windowIcon() {
  return fs.existsSync(iconPath) ? iconPath : undefined
}

function showDialog(options: MessageBoxOptions) {
  return mainWindow && !mainWindow.isDestroyed()
    ? dialog.showMessageBox(mainWindow, options)
    : dialog.showMessageBox(options)
}

function reloadMainWindow() {
  if (mainWindow && !mainWindow.isDestroyed()) {
    mainWindow.webContents.reload()
  }
}

function openSettingsWindow() {
  if (settingsWindow && !settingsWindow.isDestroyed()) {
    settingsWindow.focus()
    return
  }
  settingsWindow = new BrowserWindow({
    width: 580,
    height: 620,
    resizable: false,
    minimizable: false,
    maximizable: false,
    fullscreenable: false,
    parent: mainWindow ?? undefined,
    modal: Boolean(mainWindow),
    title: 'Настройки сервера — LectureMate',
    backgroundColor: '#0b1220',
    icon: windowIcon(),
    autoHideMenuBar: true,
    webPreferences: {
      preload: preloadPath,
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  })
  settingsWindow.on('closed', () => {
    settingsWindow = null
  })
  void settingsWindow.loadFile(settingsPagePath)
}

async function verifyConnection(interactive = true) {
  const result = await checkServerHealth(settings.serverUrl, 5000)
  if (!interactive) return result
  if (result.ok) {
    await showDialog({
      type: 'info',
      title: 'Соединение установлено',
      message: 'Сервер LectureMate доступен',
      detail: `Адрес: ${settings.serverUrl}\nBackend: ${result.backend}\nКаталог: ${result.catalog === 'ready' ? 'готов' : result.catalog}`,
      buttons: ['Обновить приложение', 'Закрыть'],
      defaultId: 0,
      cancelId: 1,
    }).then(({ response }) => {
      if (response === 0) reloadMainWindow()
    })
  } else {
    const { response } = await showDialog({
      type: 'warning',
      title: 'Сервер недоступен',
      message: 'Не удалось подключиться к серверу LectureMate',
      detail: `Адрес: ${settings.serverUrl}\n\n${result.error}`,
      buttons: ['Настроить сервер', 'Повторить', 'Закрыть'],
      defaultId: 0,
      cancelId: 2,
    })
    if (response === 0) openSettingsWindow()
    if (response === 1) await verifyConnection(true)
  }
  return result
}

async function checkOnStartup() {
  if (startupPromptShown) return
  startupPromptShown = true
  const result = await checkServerHealth(settings.serverUrl, 4000)
  if (result.ok || !mainWindow || mainWindow.isDestroyed()) return
  const { response } = await dialog.showMessageBox(mainWindow, {
    type: 'warning',
    title: 'Нет подключения к серверу',
    message: 'LectureMate не может подключиться к серверу',
    detail: `Адрес: ${settings.serverUrl}\n\n${result.error}\n\nЗапустите локальный сервер командой docker compose up -d или укажите адрес удалённого сервера (например, Tailscale Funnel).`,
    buttons: ['Настроить сервер', 'Повторить проверку', 'Продолжить'],
    defaultId: 0,
    cancelId: 2,
  })
  if (response === 0) {
    openSettingsWindow()
  } else if (response === 1) {
    startupPromptShown = false
    reloadMainWindow()
    await checkOnStartup()
  }
}

function buildMenu() {
  const template: MenuItemConstructorOptions[] = [
    {
      label: 'LectureMate',
      submenu: [
        {
          label: 'О программе',
          click: () => {
            void showDialog({
              type: 'info',
              title: 'О программе',
              message: `LectureMate ${app.getVersion()}`,
              detail: `Десктопная версия тренажёра по математике для подготовки к ОГЭ.\n\nСервер: ${settings.serverUrl}\nElectron ${process.versions.electron} · Chromium ${process.versions.chrome}`,
              buttons: ['OK'],
            })
          },
        },
        { type: 'separator' },
        { label: 'Выход', role: 'quit', accelerator: 'CmdOrCtrl+Q' },
      ],
    },
    {
      label: 'Правка',
      submenu: [
        { label: 'Отменить', role: 'undo' },
        { label: 'Повторить', role: 'redo' },
        { type: 'separator' },
        { label: 'Вырезать', role: 'cut' },
        { label: 'Копировать', role: 'copy' },
        { label: 'Вставить', role: 'paste' },
        { label: 'Выделить всё', role: 'selectAll' },
      ],
    },
    {
      label: 'Вид',
      submenu: [
        { label: 'Перезагрузить', role: 'reload', accelerator: 'CmdOrCtrl+R' },
        { label: 'Принудительно перезагрузить', role: 'forceReload' },
        { type: 'separator' },
        { label: 'Масштаб по умолчанию', role: 'resetZoom' },
        { label: 'Увеличить масштаб', role: 'zoomIn' },
        { label: 'Уменьшить масштаб', role: 'zoomOut' },
        { type: 'separator' },
        { label: 'Полный экран', role: 'togglefullscreen', accelerator: 'F11' },
        { label: 'Инструменты разработчика', role: 'toggleDevTools', accelerator: 'F12' },
      ],
    },
    {
      label: 'Сервер',
      submenu: [
        {
          label: 'Настройки подключения…',
          accelerator: 'CmdOrCtrl+,',
          click: openSettingsWindow,
        },
        {
          label: 'Проверить соединение',
          click: () => void verifyConnection(true),
        },
        { type: 'separator' },
        {
          label: 'Открыть веб-версию в браузере',
          click: () => void shell.openExternal(settings.serverUrl),
        },
      ],
    },
  ]
  Menu.setApplicationMenu(Menu.buildFromTemplate(template))
}

function createMainWindow() {
  mainWindow = new BrowserWindow({
    width: 1360,
    height: 860,
    minWidth: 1024,
    minHeight: 680,
    title: 'LectureMate',
    backgroundColor: '#0b1220',
    icon: windowIcon(),
    show: false,
    webPreferences: {
      preload: preloadPath,
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  })

  mainWindow.once('ready-to-show', () => mainWindow?.show())
  mainWindow.on('closed', () => {
    mainWindow = null
  })

  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    void shell.openExternal(url)
    return { action: 'deny' }
  })
  mainWindow.webContents.on('will-navigate', (event, url) => {
    if (!localServer || !url.startsWith(localServer.url)) {
      event.preventDefault()
      void shell.openExternal(url)
    }
  })
  mainWindow.webContents.once('did-finish-load', () => {
    void checkOnStartup()
  })

  void mainWindow.loadURL(localServer!.url)
}

function registerIpc() {
  ipcMain.handle('settings:get', () => ({
    serverUrl: settings.serverUrl,
    defaultServerUrl: DEFAULT_SERVER_URL,
    version: app.getVersion(),
  }))

  ipcMain.handle('settings:save', (_event, rawUrl: unknown) => {
    if (typeof rawUrl !== 'string') return { ok: false, error: 'Некорректный адрес сервера.' }
    try {
      const serverUrl = normalizeServerUrl(rawUrl)
      settings = { serverUrl }
      saveSettings(settingsFilePath, settings)
      startupPromptShown = true
      reloadMainWindow()
      return { ok: true, serverUrl }
    } catch (error) {
      return { ok: false, error: error instanceof Error ? error.message : 'Не удалось сохранить настройки.' }
    }
  })

  ipcMain.handle('server:check', async (_event, rawUrl?: unknown) => {
    if (rawUrl === undefined) return checkServerHealth(settings.serverUrl)
    if (typeof rawUrl !== 'string') return { ok: false, error: 'Некорректный адрес сервера.' }
    try {
      return await checkServerHealth(normalizeServerUrl(rawUrl))
    } catch (error) {
      return { ok: false, error: error instanceof Error ? error.message : 'Некорректный адрес сервера.' }
    }
  })

  ipcMain.handle('settings:close', (event) => {
    BrowserWindow.fromWebContents(event.sender)?.close()
  })
}

if (!app.requestSingleInstanceLock()) {
  app.quit()
} else {
  app.on('second-instance', () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore()
      mainWindow.focus()
    }
  })

  void app.whenReady().then(async () => {
    registerIpc()
    localServer = await startAppServer({
      staticDir: rendererDir,
      getTargetUrl: () => settings.serverUrl,
    })
    buildMenu()
    createMainWindow()

    app.on('activate', () => {
      if (BrowserWindow.getAllWindows().length === 0) createMainWindow()
    })
  })
}

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') app.quit()
})

app.on('before-quit', () => {
  void localServer?.close()
})
