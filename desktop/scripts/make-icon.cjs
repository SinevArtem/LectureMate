const { app, BrowserWindow } = require('electron')
const { execFileSync } = require('node:child_process')
const fs = require('node:fs')
const path = require('node:path')

const desktopDir = path.resolve(__dirname, '..')
const faviconPath = path.resolve(desktopDir, '..', 'frontend', 'public', 'favicon.svg')
const assetsDir = path.join(desktopDir, 'assets')
const buildDir = path.join(desktopDir, 'build')
const svg = fs.readFileSync(faviconPath, 'utf8')

const html = `<!doctype html>
<html><head><style>
  html, body { margin: 0; padding: 0; width: 512px; height: 512px; overflow: hidden; background: transparent; }
  .tile {
    width: 512px; height: 512px; border-radius: 112px;
    background: linear-gradient(145deg, #16233c 0%, #0b1220 100%);
    border: 8px solid #22304d;
    box-sizing: border-box;
    display: grid; place-items: center;
  }
  .tile svg { width: 330px; height: 330px; }
</style></head>
<body><div class="tile">${svg}</div></body></html>`

app.whenReady().then(async () => {
  const win = new BrowserWindow({
    width: 512,
    height: 512,
    show: false,
    frame: false,
    transparent: true,
    webPreferences: { offscreen: true },
  })
  await win.loadURL(`data:text/html;charset=utf-8,${encodeURIComponent(html)}`)
  await new Promise((resolve) => setTimeout(resolve, 300))
  const image = await win.webContents.capturePage({ x: 0, y: 0, width: 512, height: 512 })
  fs.mkdirSync(assetsDir, { recursive: true })
  fs.mkdirSync(buildDir, { recursive: true })
  const pngPath = path.join(assetsDir, 'icon.png')
  fs.writeFileSync(pngPath, image.toPNG())
  fs.copyFileSync(pngPath, path.join(buildDir, 'icon.png'))
  try {
    execFileSync('convert', [pngPath, '-define', 'icon:auto-resize=256,128,64,48,32,24,16', path.join(buildDir, 'icon.ico')])
  } catch {
    console.log('ImageMagick не найден: electron-builder создаст icon.ico из icon.png автоматически.')
  }
  win.destroy()
  app.quit()
})
