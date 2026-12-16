const { app, BrowserWindow } = require('electron')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')

const desktopDir = path.resolve(__dirname, '..')
const outDir = process.env.E2E_OUT_DIR || fs.mkdtempSync(path.join(os.tmpdir(), 'lecturemate-e2e-'))
fs.mkdirSync(outDir, { recursive: true })
const apiTarget = process.env.E2E_API_URL || 'http://127.0.0.1:18787'

async function waitFor(win, expression, timeoutMs = 15000) {
  const started = Date.now()
  while (Date.now() - started < timeoutMs) {
    const value = await win.webContents.executeJavaScript(expression).catch(() => false)
    if (value) return value
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  throw new Error(`Timeout waiting for: ${expression}`)
}

app.whenReady().then(async () => {
  const { startAppServer } = await import(path.join(desktopDir, 'dist', 'server.js'))
  const server = await startAppServer({
    staticDir: path.join(desktopDir, 'renderer-dist'),
    getTargetUrl: () => apiTarget,
  })

  const { ipcMain } = require('electron')
  const { loadSettings, saveSettings, normalizeServerUrl } = await import(path.join(desktopDir, 'dist', 'settings.js'))
  const { checkServerHealth } = await import(path.join(desktopDir, 'dist', 'server.js'))
  const settingsFile = path.join(outDir, 'settings.json')
  saveSettings(settingsFile, { serverUrl: apiTarget })
  let current = loadSettings(settingsFile)
  ipcMain.handle('settings:get', () => ({ serverUrl: current.serverUrl, defaultServerUrl: apiTarget, version: '1.0.0' }))
  ipcMain.handle('settings:save', (_e, raw) => {
    current = { serverUrl: normalizeServerUrl(raw) }
    saveSettings(settingsFile, current)
    return { ok: true, serverUrl: current.serverUrl }
  })
  ipcMain.handle('server:check', (_e, raw) => checkServerHealth(raw || current.serverUrl))
  ipcMain.handle('settings:close', (e) => BrowserWindow.fromWebContents(e.sender)?.close())

  const errors = []
  const win = new BrowserWindow({
    width: 1360,
    height: 860,
    show: false,
    webPreferences: {
      preload: path.join(desktopDir, 'dist', 'preload.cjs'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  })
  win.webContents.on('console-message', (_e, level, message) => {
    if (level >= 2) errors.push(message)
  })

  try {
    await win.loadURL(server.url)
    await waitFor(win, `document.body.innerText.includes('ОГЭ') || document.body.innerText.length > 100`)
    await new Promise((resolve) => setTimeout(resolve, 800))
    fs.writeFileSync(path.join(outDir, '01-dashboard.png'), (await win.webContents.capturePage()).toPNG())

    const username = 'desktop_e2e_' + Date.now().toString(36)
    const auth = await win.webContents.executeJavaScript(`(async () => {
      const reg = await fetch('/api/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: ${JSON.stringify(username)}, password: 'e2e-password-12345' }),
      })
      const regBody = await reg.json()
      const prof = await fetch('/api/profile?offset=0&timeZone=Europe%2FMoscow')
      const profBody = prof.status === 200 ? await prof.json() : null
      const cookies = document.cookie
      return { regStatus: reg.status, regBody, profStatus: prof.status, profileUser: profBody?.username, cookies }
    })()`)
    console.log('AUTH_RESULT', JSON.stringify(auth))
    if (auth.regStatus !== 201 || auth.profStatus !== 200 || auth.profileUser !== username) {
      throw new Error('Auth/profile through desktop proxy failed: ' + JSON.stringify(auth))
    }
    if (auth.cookies.includes('lecturemate_session')) {
      throw new Error('HttpOnly cookie leaked to document.cookie')
    }

    await win.loadURL(`${server.url}/library`)
    await waitFor(win, `document.querySelectorAll('a[href^="/solve"]').length > 0`)
    await new Promise((resolve) => setTimeout(resolve, 500))
    fs.writeFileSync(path.join(outDir, '02-library.png'), (await win.webContents.capturePage()).toPNG())

    const firstSolveHref = await win.webContents.executeJavaScript(`document.querySelector('a[href^="/solve"]').getAttribute('href')`)
    await win.loadURL(`${server.url}${firstSolveHref}`)
    await waitFor(win, `!!document.querySelector('.tl-container')`)
    await new Promise((resolve) => setTimeout(resolve, 1200))
    fs.writeFileSync(path.join(outDir, '03-solve-board.png'), (await win.webContents.capturePage()).toPNG())
    const tldrawWarning = await win.webContents.executeJavaScript(`document.body.innerText.includes('License') || document.body.innerText.includes('лиценз')`)
    console.log('BOARD_OK', firstSolveHref, 'tldrawLicenseWarning=', tldrawWarning)

    const settingsWin = new BrowserWindow({
      width: 580,
      height: 620,
      show: false,
      webPreferences: {
        preload: path.join(desktopDir, 'dist', 'preload.cjs'),
        contextIsolation: true,
        nodeIntegration: false,
        sandbox: true,
      },
    })
    await settingsWin.loadFile(path.join(desktopDir, 'dist', 'settings.html'))
    await waitFor(settingsWin, `document.querySelector('#status').classList.contains('ok')`)
    fs.writeFileSync(path.join(outDir, '04-settings.png'), (await settingsWin.webContents.capturePage()).toPNG())
    settingsWin.destroy()

    console.log('CONSOLE_ERRORS', JSON.stringify(errors))
    console.log('SCREENSHOTS_DIR', outDir)
    console.log('E2E_PASS')
  } catch (error) {
    console.error('E2E_FAIL', error)
    process.exitCode = 1
  } finally {
    win.destroy()
    await server.close()
    app.quit()
  }
})
