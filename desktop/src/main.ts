import { app, BrowserWindow, dialog, ipcMain, Menu, nativeImage, shell } from 'electron'
import type { MenuItemConstructorOptions, MessageBoxOptions } from 'electron'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { checkServerHealth, startAppServer } from './server.js'
import type { AppServer } from './server.js'
import { isLocalServerUrl, LocalServerManager, resolveProjectDir } from './local-server.js'
import { DEFAULT_SERVER_URL, loadSettings, normalizeProjectPath, normalizeServerUrl, saveSettings } from './settings.js'
import type { DesktopSettings } from './settings.js'

app.setName('LectureMate')
if (process.platform === 'win32') {
  app.setAppUserModelId('ru.lecturemate.desktop')
}

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const rendererDir = path.join(__dirname, '..', 'renderer-dist')
const icoPath = path.join(__dirname, '..', 'build', 'icon.ico')
const pngPath = path.join(__dirname, '..', 'assets', 'icon.png')
const preloadPath = path.join(__dirname, 'preload.cjs')
const settingsPagePath = path.join(__dirname, 'settings.html')
const settingsFilePath = path.join(app.getPath('userData'), 'settings.json')

let settings: DesktopSettings = loadSettings(settingsFilePath)
let localServer: AppServer | null = null
let mainWindow: BrowserWindow | null = null
let settingsWindow: BrowserWindow | null = null
let startupPromptShown = false

function windowIcon() {
  const preferred = process.platform === 'win32' && fs.existsSync(icoPath) ? icoPath : pngPath
  return fs.existsSync(preferred) ? nativeImage.createFromPath(preferred) : undefined
}

function broadcastLocalEvent(event: { stream: string; text: string }) {
  for (const win of BrowserWindow.getAllWindows()) {
    if (!win.isDestroyed()) win.webContents.send('local-server:event', event)
  }
}

const localServerManager = new LocalServerManager({
  getServerUrl: () => settings.serverUrl,
  getProjectDir: () =>
    resolveProjectDir([
      settings.projectPath,
      process.env.LECTUREMATE_HOME,
      path.resolve(__dirname, '..', '..'),
      path.resolve(process.cwd()),
    ]),
  setProjectDir: (dir) => {
    settings = { ...settings, projectPath: dir }
    saveSettings(settingsFilePath, settings)
  },
  onEvent: broadcastLocalEvent,
})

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
    width: 620,
    height: 760,
    minWidth: 520,
    minHeight: 560,
    resizable: true,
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

async function startLocalServerInteractive() {
  if (!isLocalServerUrl(settings.serverUrl)) {
    const { response } = await showDialog({
      type: 'question',
      title: 'Локальный сервер',
      message: 'Сейчас указан удалённый адрес сервера',
      detail: `Адрес: ${settings.serverUrl}\n\nПереключить приложение на локальный сервер http://localhost:8080 и запустить Docker-стек?`,
      buttons: ['Переключить и запустить', 'Отмена'],
      defaultId: 0,
      cancelId: 1,
    })
    if (response !== 0) return
    settings = { ...settings, serverUrl: DEFAULT_SERVER_URL }
    saveSettings(settingsFilePath, settings)
  }

  openSettingsWindow()
  try {
    await localServerManager.start()
    reloadMainWindow()
    await dialog.showMessageBox(settingsWindow ?? mainWindow!, {
      type: 'info',
      title: 'Сервер запущен',
      message: 'Локальный сервер LectureMate готов к работе',
      detail: `Адрес: ${settings.serverUrl}`,
      buttons: ['OK'],
    })
  } catch (error) {
    await showDialog({
      type: 'error',
      title: 'Ошибка запуска сервера',
      message: 'Не удалось запустить локальный сервер',
      detail: error instanceof Error ? error.message : String(error),
      buttons: ['OK'],
    })
  }
}

async function stopLocalServerInteractive() {
  const { response } = await showDialog({
    type: 'warning',
    title: 'Остановка сервера',
    message: 'Остановить локальный сервер LectureMate?',
    detail: 'Контейнеры будут остановлены. Аккаунты, баллы и модель сохранятся в Docker-томах. Веб-версия на этом компьютере перестанет открываться до следующего запуска.',
    buttons: ['Остановить', 'Отмена'],
    defaultId: 1,
    cancelId: 1,
  })
  if (response !== 0) return
  openSettingsWindow()
  try {
    await localServerManager.stop()
  } catch (error) {
    await showDialog({
      type: 'error',
      title: 'Ошибка остановки',
      message: 'Не удалось остановить локальный сервер',
      detail: error instanceof Error ? error.message : String(error),
      buttons: ['OK'],
    })
  }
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
    const localAvailable = isLocalServerUrl(settings.serverUrl)
    const buttons = localAvailable
      ? ['Запустить локальный сервер', 'Настроить сервер', 'Повторить', 'Закрыть']
      : ['Настроить сервер', 'Повторить', 'Закрыть']
    const { response } = await showDialog({
      type: 'warning',
      title: 'Сервер недоступен',
      message: 'Не удалось подключиться к серверу LectureMate',
      detail: `Адрес: ${settings.serverUrl}\n\n${result.error}`,
      buttons,
      defaultId: 0,
      cancelId: buttons.length - 1,
    })
    const action = buttons[response]
    if (action === 'Запустить локальный сервер') await startLocalServerInteractive()
    if (action === 'Настроить сервер') openSettingsWindow()
    if (action === 'Повторить') await verifyConnection(true)
  }
  return result
}

async function checkOnStartup() {
  if (startupPromptShown) return
  startupPromptShown = true
  const result = await checkServerHealth(settings.serverUrl, 4000)
  if (result.ok || !mainWindow || mainWindow.isDestroyed()) return

  const localAvailable = isLocalServerUrl(settings.serverUrl)
  const buttons = localAvailable
    ? ['Запустить локальный сервер', 'Настроить сервер', 'Продолжить']
    : ['Настроить сервер', 'Повторить проверку', 'Продолжить']
  const { response } = await dialog.showMessageBox(mainWindow, {
    type: 'warning',
    title: 'Нет подключения к серверу',
    message: 'LectureMate не может подключиться к серверу',
    detail: localAvailable
      ? `Адрес: ${settings.serverUrl}\n\n${result.error}\n\nПриложение может само запустить Docker Desktop и контейнеры LectureMate, либо вы можете подключиться к удалённому серверу (Tailscale Funnel).`
      : `Адрес: ${settings.serverUrl}\n\n${result.error}\n\nУкажите адрес удалённого сервера (например, Tailscale Funnel) или повторите проверку.`,
    buttons,
    defaultId: 0,
    cancelId: 2,
  })
  const action = buttons[response]
  if (action === 'Запустить локальный сервер') {
    await startLocalServerInteractive()
  } else if (action === 'Настроить сервер') {
    openSettingsWindow()
  } else if (action === 'Повторить проверку') {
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
          label: 'Запустить локальный сервер…',
          click: () => void startLocalServerInteractive(),
        },
        {
          label: 'Остановить локальный сервер…',
          click: () => void stopLocalServerInteractive(),
        },
        { type: 'separator' },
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

function registerNavigationGuards() {
  app.on('web-contents-created', (_event, contents) => {
    contents.setWindowOpenHandler(({ url }) => {
      if (localServer && url.startsWith(localServer.url)) {
        return {
          action: 'allow',
          overrideBrowserWindowOptions: {
            width: 1100,
            height: 760,
            minWidth: 900,
            minHeight: 640,
            title: 'LectureMate',
            backgroundColor: '#0b1220',
            icon: windowIcon(),
            autoHideMenuBar: true,
            webPreferences: {
              preload: preloadPath,
              contextIsolation: true,
              nodeIntegration: false,
              sandbox: true,
            },
          },
        }
      }
      if (/^https?:\/\//i.test(url)) void shell.openExternal(url)
      return { action: 'deny' }
    })

    contents.on('will-navigate', (event, url) => {
      const isAppRoute = Boolean(localServer && url.startsWith(localServer.url))
      const isOwnFile = contents === settingsWindow?.webContents && url.startsWith('file://')
      if (!isAppRoute && !isOwnFile) {
        event.preventDefault()
        if (/^https?:\/\//i.test(url)) void shell.openExternal(url)
      }
    })
  })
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
  mainWindow.webContents.once('did-finish-load', () => {
    void checkOnStartup()
  })

  void mainWindow.loadURL(localServer!.url)
}

function registerIpc() {
  ipcMain.handle('settings:get', () => ({
    serverUrl: settings.serverUrl,
    defaultServerUrl: DEFAULT_SERVER_URL,
    projectPath: localServerManagerProjectDir(),
    version: app.getVersion(),
  }))

  ipcMain.handle('settings:save', (_event, rawUrl: unknown) => {
    if (typeof rawUrl !== 'string') return { ok: false, error: 'Некорректный адрес сервера.' }
    try {
      const serverUrl = normalizeServerUrl(rawUrl)
      settings = { ...settings, serverUrl }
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

  ipcMain.handle('project:choose', async (event) => {
    const win = BrowserWindow.fromWebContents(event.sender)
    const result = await dialog.showOpenDialog(win ?? mainWindow!, {
      title: 'Выберите папку проекта LectureMate',
      properties: ['openDirectory'],
    })
    const chosen = result.canceled ? undefined : result.filePaths[0]
    if (!chosen) return null
    try {
      const projectPath = normalizeProjectPath(chosen)
      settings = { ...settings, projectPath }
      saveSettings(settingsFilePath, settings)
      return projectPath
    } catch (error) {
      await showDialog({
        type: 'error',
        title: 'Папка проекта',
        message: 'Папка не подходит',
        detail: error instanceof Error ? error.message : String(error),
        buttons: ['OK'],
      })
      return null
    }
  })

  ipcMain.handle('local-server:status', () => localServerManager.status())
  ipcMain.handle('local-server:start', async () => {
    try {
      await localServerManager.start()
      reloadMainWindow()
      return { ok: true }
    } catch (error) {
      return { ok: false, error: error instanceof Error ? error.message : String(error) }
    }
  })
  ipcMain.handle('local-server:stop', async () => {
    try {
      await localServerManager.stop()
      return { ok: true }
    } catch (error) {
      return { ok: false, error: error instanceof Error ? error.message : String(error) }
    }
  })
}

function localServerManagerProjectDir() {
  return resolveProjectDir([
    settings.projectPath,
    process.env.LECTUREMATE_HOME,
    path.resolve(__dirname, '..', '..'),
    path.resolve(process.cwd()),
  ])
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
    registerNavigationGuards()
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
