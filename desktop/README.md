# LectureMate Desktop (Windows)

Десктопная версия LectureMate на Electron для Windows 10/11 (x64). Использует **тот же самый React-фронтенд** из папки `../frontend` — код интерфейса не дублируется и не изменяется, поэтому веб-версия продолжает работать как прежде.

## Как это устроено

- При сборке Vite компилирует `../frontend` в `renderer-dist/` (с учётом `VITE_TLDRAW_LICENSE_KEY`, если он задан в окружении или `frontend/.env`).
- Главный процесс Electron поднимает локальный сервер на `127.0.0.1` со случайным свободным портом:
  - раздаёт статику React-приложения с fallback на `index.html` для маршрутов `/library`, `/solve`, `/profile` и т. д.;
  - проксирует все запросы `/api/*` на сервер LectureMate, сохраняя сессионные куки (`HttpOnly`, `Secure`, `__Host-`), загрузку аватарок и PNG-снимков доски, а также длинные таймауты ИИ-распознавания.
- Так как запросы к API идут с локального адреса приложения, не возникает ошибок CORS и блокировки `Sec-Fetch-Site: cross-site` со стороны Go-бэкенда.
- Адрес сервера хранится в `settings.json` в профиле пользователя (`%APPDATA%/LectureMate/settings.json` на Windows).

## Подключение к серверу

Десктопное приложение работает с любым запущенным сервером LectureMate (Go API + PostgreSQL + Ollama):

1. **Локальный сервер через Docker** (по умолчанию `http://localhost:8080`):
   ```sh
   docker compose up -d
   ```
2. **Удалённый сервер через интернет** (Tailscale Funnel или собственный HTTPS-домен):
   откройте в приложении меню **Сервер → Настройки подключения…** (`Ctrl+,`), вставьте адрес вида `https://lecturemate.<ваша-сеть>.ts.net`, нажмите **Проверить** и **Сохранить и перезагрузить**.

Аккаунты, баллы, друзья и прогресс общие с веб-версией. Если сервер при запуске недоступен, приложение предложит открыть настройки подключения.

## Разработка и проверка

Нужны Node.js 20+ и установленные зависимости в `../frontend` (`npm ci`).

```sh
cd desktop
npm ci
npm test          # автотесты локального сервера, прокси и настроек
npm run dev       # сборка фронтенда + запуск окна Electron
```

> **Важно для терминала VS Code:** если Electron завершается с ошибкой `Cannot read properties of undefined (reading 'whenReady')`, в терминале выставлена `ELECTRON_RUN_AS_NODE=1`. Запустите `unset ELECTRON_RUN_AS_NODE` (Linux/macOS) или `$env:ELECTRON_RUN_AS_NODE=""` (PowerShell) перед `npm run dev`.

## Сборка установщика для Windows

На Windows, Linux или macOS:

```sh
cd desktop
npm ci
npm run dist:win
```

Готовые файлы появятся в `desktop/release/`:

- `LectureMate-Setup-<версия>.exe` — установщик NSIS (выбор папки, ярлык на рабочем столе и в меню «Пуск»);
- `LectureMate-Portable-<версия>.exe` — портативная версия, не требующая установки.

Дополнительно:

- `npm run build` — только собрать главный процесс и фронтенд;
- `npm run dist:linux` — собрать AppImage для Linux;
- `npm run icon` — перегенерировать иконки `assets/icon.png` и `build/icon.ico` из `frontend/public/favicon.svg`.
