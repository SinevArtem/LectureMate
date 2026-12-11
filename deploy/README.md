# Запуск LectureMate и публичный доступ

Все команды выполняются в терминале **WSL (Ubuntu)** из папки проекта:

```sh
cd ~/LectureMate/LectureMate
```

## 1. Запуск сайта на ноутбуке

Сайт на `localhost:8080` плюс доступ с телефона в той же Wi-Fi сети (`http://<IP-ноутбука>:8080`):

```sh
LECTUREMATE_BIND=0.0.0.0 LECTUREMATE_SECURE_COOKIES=0 docker compose up -d
```

Только локальный доступ на ноутбуке (`127.0.0.1:8080`, куки входа требуют HTTPS/localhost):

```sh
docker compose up -d
```

Проверка:

```sh
docker compose ps
curl http://localhost:8080/api/health   # {"backend":"go","catalog":"ready"}
docker compose logs -f backend          # логи API, выход — Ctrl+C
bash deploy/status.sh                   # наглядная загрузка CPU, памяти, диска и контейнеров
```

Живой мониторинг нагрузки с обновлением каждые 2 секунды (выход — Ctrl+C):

```sh
watch -n 2 bash deploy/status.sh
```

Пересборка после изменений кода или ключа tldraw:

```sh
docker compose up -d --build
```

Остановка сайта (аккаунты и прогресс в PostgreSQL сохраняются):

```sh
docker compose down
```

> **Не используйте `docker compose down -v`** — ключ `-v` стирает базу со всеми аккаунтами и решениями.

> **Если `ollama-model` падает с ошибкой `TLS handshake timeout`:** сервис сначала проверяет локальный кэш и пропускает скачивание, если модель уже есть в томе `ollama-models`. Такая ошибка возможна только при самой первой установке, когда реестр `registry.ollama.ai` недоступен из вашей сети, — скачайте модель один раз через VPN/прокси, после чего запуск будет работать без обращения к реестру.

## 2. Постоянная ссылка (Tailscale Funnel)

Адрес вида `https://lecturemate.<ваша-сеть>.ts.net` **не меняется**

**Запуск публичного доступа:**

```sh
bash deploy/tailscale-funnel.sh
```

Скрипт сам запустит `tailscaled` (если ещё не запущен), подключит узел `lecturemate` и включит Funnel на порт 8080, затем покажет публичный адрес.

**Выключение публичного доступа** (сайт на ноутбуке продолжит работать):

```sh
~/.local/bin/tailscale --socket="$HOME/.local/state/tailscale/tailscaled.sock" funnel --https=443 off
```

**Полная остановка Tailscale:**

```sh
~/.local/bin/tailscale --socket="$HOME/.local/state/tailscale/tailscaled.sock" down
```

### Первичная установка Tailscale на новой машине (один раз)

```sh
mkdir -p ~/.local/opt/tailscale ~/.local/state/tailscale ~/.local/bin
curl -fsSL https://pkgs.tailscale.com/stable/tailscale_latest_amd64.tgz | tar -xz -C ~/.local/opt/tailscale --strip-components=1
ln -sf ~/.local/opt/tailscale/tailscale ~/.local/bin/tailscale
ln -sf ~/.local/opt/tailscale/tailscaled ~/.local/bin/tailscaled
bash deploy/tailscale-funnel.sh
```

При первом запуске откройте ссылку `https://login.tailscale.com/a/…` из вывода и войдите через Google/GitHub/Microsoft. Если появится сообщение `Funnel is not enabled on your tailnet`, откройте ссылку `https://login.tailscale.com/f/funnel?node=…` из вывода, подтвердите включение и повторите `bash deploy/tailscale-funnel.sh`.
