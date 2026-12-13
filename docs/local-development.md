# Локальная разработка

Два сценария: **demo** — быстрый цикл в браузере без Telegram, и **telegram** — полный цикл Mini App (авторизация, `?startapp=`, QR) на локальной машине через туннель, без VPS и домена.

Общее описание проекта, API и правила каталога — в [README](../README.md).

## Быстрый старт

### Демо

Для проверки записи добавьте активность с ID `local-event` в `backend/configs/activities.example.json`.

```bash
cp .env.example .env
docker compose up --build -d
docker compose exec -T backend checkin -demo -id local-event
```

Windows (PowerShell):

```powershell
Copy-Item .env.example .env
docker compose up --build -d
docker compose exec -T backend checkin -demo -id local-event
```

Откройте [http://localhost:8080](http://localhost:8080), запишитесь на добавленную активность, вставьте выданный код в карточку или в поле «Код или ссылка от организатора» и проверьте «Мои записи». Остановка — `docker compose down`, полный сброс — `docker compose down -v`.

### Telegram на локальной машине через Tailscale

Нужны бот из [@BotFather](https://t.me/BotFather) и Tailscale:

```bash
# macOS
brew install --cask tailscale

# Debian/Ubuntu
curl -fsSL https://tailscale.com/install.sh | sh

# Windows (PowerShell)
winget install --id Tailscale.Tailscale
```

Другие платформы — [tailscale.com/download](https://tailscale.com/download).

```bash
# 1. Подготовка окружения
cp .env.example .env
cp backend/configs/activities.example.json backend/configs/activities.json
openssl rand -hex 32   # → CHECKIN_SECRET (без openssl: docker run --rm alpine/openssl rand -hex 32)
```

Windows (PowerShell):

```powershell
Copy-Item .env.example .env
Copy-Item backend/configs/activities.example.json backend/configs/activities.json
docker run --rm alpine/openssl rand -hex 32   # если openssl не установлен
```

Заполните `.env` (полный разбор — в разделе [2.2](#22-окружение)):

```dotenv
APP_MODE=telegram
SITE_ADDRESS=:80
BIND_ADDRESS=127.0.0.1
HTTP_PORT=8080
HTTPS_PORT=8443
TELEGRAM_BOT_TOKEN=<bot-token>
PUBLIC_WEBAPP_URL=https://<your-node>.<your-tailnet>.ts.net/
CHECKIN_SECRET=<32-and-more-characters>
BOT_POLLING=true
CATALOG_SOURCE=./backend/configs/activities.json
```

```bash
# 2. Привязка узла Tailscale (одноразово)
tailscale up --hostname=<your-node>
tailscale dns status   # скопируйте адрес "... reach this device at <your-node>.<your-tailnet>.ts.net" в PUBLIC_WEBAPP_URL

# 3. В админке Tailscale: DNS → HTTPS Certificates → Enable HTTPS (одноразово)

# 4. Запуск приложения
docker compose up --build -d
curl -fsS http://localhost:8080/api/health

# 5. Публикация наружу (порт = HTTP_PORT)
tailscale funnel --bg 8080
tailscale funnel status
curl -fsS https://<your-node>.<your-tailnet>.ts.net/api/health
# Windows (PowerShell): curl.exe -fsS https://<your-node>.<your-tailnet>.ts.net/api/health
```

При первом запуске `funnel` может попросить включить Funnel в админке — перейдите по ссылке из вывода. Затем назначьте этот адрес как **Main Mini App** в BotFather (нужно для `?startapp=` и QR), откройте `/start` и проверьте полный цикл:

```bash
docker compose exec -T backend checkin -id <activity-id> -bot <bot-name> -ttl 15m
```

Закрыть доступ наружу — `tailscale funnel reset`, остановить стек — `docker compose down`. Подробности — в разделах [2.4](#24-туннель) и [2.6](#26-чек-лист-полного-цикла).

## Требования

- Docker (Docker Desktop для macOS и Windows, Docker Engine для Linux) с Compose v2 — основной путь.
- Для полного цикла: бот в [@BotFather](https://t.me/BotFather) и туннель (Tailscale Funnel, Cloudflare Tunnel или ngrok).
- Без Docker (опционально): Go 1.24+ и Node.js 24 LTS или 22.12+.
- Команды даны для bash (Linux и macOS). Windows: в PowerShell `cp` → `Copy-Item`, `VAR=value команда` → `$env:VAR="value"; команда`, `curl` → `curl.exe`, а в скриптах `docker compose exec` добавляйте `-T`.

## Сценарий 1: demo без Telegram

```bash
cp .env.example .env
docker compose up --build -d
docker compose ps
```

В Windows: `Copy-Item .env.example .env`, остальные команды совпадают.

Откройте [http://localhost:8080](http://localhost:8080). Добавьте активность с ID `local-event` в `backend/configs/activities.example.json` перед запуском. В demo-режиме окна записи и чекина всегда открыты.

Полный цикл: запишитесь на добавленную активность, выпустите код и вставьте его в карточку или в поле «Код или ссылка от организатора» (кнопка «Сканировать QR»).

```bash
docker compose exec -T backend checkin -demo -id local-event
```

После подтверждения проверьте «Мои записи» и обновите страницу — отметка должна сохраниться.

Состояние demo хранится в `data/demo-progress.json` внутри тома `app_data`. Точечный сброс, не трогая остальные данные:

```bash
docker compose run --rm --entrypoint sh backend -c "rm -f /app/data/demo-progress.json"
```

Полный сброс всех томов: `docker compose down -v`.

Проверки перед коммитом:

```bash
cd backend && go test ./... && go vet ./...
cd frontend && npm run typecheck && npm run build
```

## Без Docker (опционально)

Терминал 1 — Go API:

```bash
cd backend
APP_MODE=demo go run ./cmd/server
```

Windows (PowerShell):

```powershell
cd backend
$env:APP_MODE = "demo"
go run ./cmd/server
```

Терминал 2 — Vite:

```bash
cd frontend
npm install
npm run dev
```

Откройте [http://localhost:5173](http://localhost:5173). Vite проксирует `/api` на `127.0.0.1:8080`; другой адрес задаётся переменной `API_PROXY_TARGET`. Демо-код выпускается из `backend/`: `go run ./cmd/checkin -demo -id local-event`.

## Сценарий 2: полный цикл в Telegram

### 2.1. Каталог активностей

```bash
cp backend/configs/activities.example.json backend/configs/activities.json
```

Windows: `Copy-Item backend/configs/activities.example.json backend/configs/activities.json`.

Требования проверяются при старте (`activity.NewCatalog`):

- `id` — `^[a-z0-9][a-z0-9-]{0,29}$`: до 30 символов, строчные латинские буквы, цифры и дефис, первый символ — не дефис; ID уникальны.
- `kind` — `event` или `course`.
- `title`, `description`, `location` — непустые.
- `startsAt` — дата и время начала в RFC 3339 с часовым поясом.
- ID опубликованной активности не меняется; для нового потока курса назначается новый ID.

Файл монтируется в контейнер read-only и читается при старте. После правки каталога:

```bash
docker compose up -d --force-recreate backend
```

Для проверки чекина добавьте активность со `startsAt` в ближайшие 15–30 минут: окно чекина открывается за 30 минут до начала и закрывается через 90 минут после начала.

### 2.2. Окружение

```bash
cp .env.example .env
openssl rand -hex 32   # → CHECKIN_SECRET; без openssl: docker run --rm alpine/openssl rand -hex 32
```

Windows (PowerShell):

```powershell
Copy-Item .env.example .env
docker run --rm alpine/openssl rand -hex 32   # если openssl не установлен
```

`.env` для полного цикла:

```dotenv
APP_MODE=telegram
SITE_ADDRESS=:80
BIND_ADDRESS=127.0.0.1
HTTP_PORT=8080
HTTPS_PORT=8443
TELEGRAM_BOT_TOKEN=<bot-token>
PUBLIC_WEBAPP_URL=https://<your-node>.<your-tailnet>.ts.net/
CHECKIN_SECRET=<32-and-more-characters>
MENTORSHIP_URL=https://itatmisis.ru/
BOT_POLLING=true
CATALOG_SOURCE=./backend/configs/activities.json
```

- `PUBLIC_WEBAPP_URL` обязателен и должен начинаться с `https://`, иначе backend завершится ошибкой `telegram mode requires ...`. Он же становится адресом кнопки Mini App.
- `CHECKIN_SECRET` — не короче 32 символов и не демо-ключ.
- `SITE_ADDRESS=:80` — Caddy отдаёт обычный HTTP внутри контейнера, TLS терминирует туннель.
- `BIND_ADDRESS=127.0.0.1` — приложение не доступно из локальной сети.
- `HTTP_PORT` — локальный порт, на который будет смотреть туннель.

### 2.3. Запуск

```bash
docker compose up --build -d
docker compose ps                              # backend должен быть healthy
curl -fsS http://localhost:8080/api/health     # Windows: curl.exe
```

Бот работает через long polling: входящие порты не нужны, схема работает за NAT. На один токен — один экземпляр.

### 2.4. Туннель

Публичный HTTPS-адрес обязателен: Telegram не открывает `localhost`. Выберите один вариант.

| Вариант | URL | Аккаунт | Оговорки |
| --- | --- | --- | --- |
| Tailscale Funnel | стабильный `.ts.net` | да, бесплатный | нужен клиент Tailscale; в админке включаются HTTPS и Funnel |
| Cloudflare quick tunnel | случайный `trycloudflare.com` | нет | новый URL при каждом запуске |
| ngrok static domain | стабильный `ngrok-free.app` | да, бесплатный | interstitial-предупреждение в браузере и WebView |

#### Tailscale Funnel (рекомендуется: адрес не меняется)

Установите клиент:

```bash
# macOS
brew install --cask tailscale

# Debian/Ubuntu
curl -fsSL https://tailscale.com/install.sh | sh

# Windows (PowerShell)
winget install --id Tailscale.Tailscale
```

Другие платформы — [tailscale.com/download](https://tailscale.com/download). Затем:

```bash
tailscale up --hostname=<your-node>
```

В админке Tailscale включите **DNS → HTTPS Certificates → Enable HTTPS**. MagicDNS обычно уже включён.

Полный адрес узла:

```bash
tailscale dns status   # строка "... can reach this device at <your-node>.<your-tailnet>.ts.net"
```

`tailscale status` печатает рядом с IP только короткое имя — это норма. FQDN смотрите в `tailscale dns status`, `tailscale funnel status` или `tailscale status --json` (поле `DNSName`).

Запуск Funnel на локальный порт `HTTP_PORT`:

```bash
tailscale funnel --bg 8080
tailscale funnel status
```

Первый запуск может попросить включить Funnel в админке — перейдите по ссылке из вывода (атрибут `funnel` в Access Controls). Ожидаемый вывод:

```text
https://<your-node>.<your-tailnet>.ts.net/ (Funnel on)
|-- / proxy http://127.0.0.1:8080
```

Проверка: `curl -fsS https://<your-node>.<your-tailnet>.ts.net/api/health`.

Нюансы:

- Переименование узла (`tailscale set --hostname=<new-node>`) меняет URL — обновите `.env` и BotFather.
- Funnel публикует только порты 443, 8443 и 10000; порт 80 наружу не нужен.
- Конфигурация переживает перезагрузку; состояние проверяйте через `tailscale funnel status`.
- Закрыть доступ: `tailscale funnel reset`.

#### Cloudflare quick tunnel (без аккаунта)

Установка:

```bash
# macOS
brew install cloudflared

# Debian/Ubuntu — .deb с https://github.com/cloudflare/cloudflared/releases

# Windows (PowerShell)
winget install --id Cloudflare.cloudflared
```

```bash
cloudflared tunnel --url http://localhost:8080
```

URL вида `https://<random-words>.trycloudflare.com` меняется при каждом запуске. Алгоритм: вписать URL в `PUBLIC_WEBAPP_URL` → `docker compose up -d --force-recreate backend` → при использовании `?startapp=` обновить Main Mini App в BotFather. Подходит для эпизодических проверок; quick-туннели не рассчитаны на постоянную работу.

#### ngrok со статическим доменом

Установка:

```bash
# macOS
brew install ngrok/ngrok/ngrok

# Debian/Ubuntu — .deb с https://ngrok.com/download

# Windows (PowerShell)
winget install --id ngrok.ngrok
```

```bash
ngrok config add-authtoken <ngrok-token>
ngrok http 8080 --url=https://<your-domain>.ngrok-free.app
```

Бесплатный тариф даёт один статический домен. Оговорка: страница-предупреждение (interstitial) в браузере и WebView может мешать загрузке Mini App и части запросов к `/api`. Для полноценного прогона предпочтительнее Tailscale.

#### Cloudflare named tunnel

Стабильный HTTPS на своём домене, но требует домен, переведённый на NS Cloudflare. Для локальной разработки обычно избыточно — достаточно Tailscale.

### 2.5. Настройка бота

- **Main Mini App** в [@BotFather](https://t.me/BotFather) → `PUBLIC_WEBAPP_URL`. Нужен для ссылок `?startapp=` и QR вида `https://t.me/<bot>?startapp=<code>`; при стабильном адресе настраивается один раз.
- `/setmenubutton` — опционально, кнопка меню.
- Команды `/start` и `/app` в личном чате присылают inline-кнопку `web_app` с `PUBLIC_WEBAPP_URL` и работают даже без Main Mini App.

### 2.6. Чек-лист полного цикла

1. С телефона по мобильному интернету откройте `https://<public-url>/api/health` — ответ 200.
2. Откройте бота → `/start` → «Открыть ITAM». Mini App должен загрузиться, «Мои записи» доступны.
3. Запишитесь на активность, которая стартует в ближайшие 15–30 минут.
4. Выпустите код организатора (имя бота без `@`, TTL не больше 30m):

```bash
link="$(docker compose exec -T backend checkin -id <activity-id> -bot <bot-name> -ttl 15m)"
printf '%s\n' "$link"

# только код, без Telegram-ссылки
docker compose exec -T backend checkin -id <activity-id> -ttl 15m
```

Windows (PowerShell):

```powershell
$link = docker compose exec -T backend checkin -id <activity-id> -bot <bot-name> -ttl 15m
$link

# только код
docker compose exec -T backend checkin -id <activity-id> -ttl 15m
```

5. Откройте ссылку в Telegram или отсканируйте QR-код из следующего шага, подтвердите посещение.
6. QR-код для экрана (нужен `qrencode`: `brew install qrencode` для macOS, `sudo apt install qrencode` для Debian/Ubuntu, `choco install qrencode` или `scoop install qrencode` для Windows):

```bash
printf '%s' "$link" | qrencode -s 8 -o itam-checkin.png
```

Windows (PowerShell):

```powershell
qrencode -s 8 -o itam-checkin.png "$link"
```

7. Проверьте «Мои записи»: видны даты записи и чекина. Повторная запись и повторная отметка сохраняют исходные даты.
8. Перезапустите Mini App из Telegram — прогресс сохраняется. Если приложение открыто дольше часа, авторизация истечёт: закройте и откройте его заново.
9. Проверьте окна: запись доступна до 90 минут после начала, чекин открывается за 30 минут до начала и закрывается через 90 минут после него, код действует до истечения TTL (по умолчанию 15m, максимум 30m).

### 2.7. Остановка

```bash
tailscale funnel reset    # или Ctrl+C для cloudflared/ngrok
docker compose down       # данные остаются в томе app_data
docker compose down -v    # полный сброс: удалит app_data, caddy_data, caddy_config
```

## Безопасность

- Туннель открывает приложение в интернет. Оставляйте `APP_MODE=telegram`: в demo прогресс пишется по заголовку `X-Demo-User`, и любой, кто знает URL, может изменить данные.
- `.env` в `.gitignore` — не коммитьте. `TELEGRAM_BOT_TOKEN` и `CHECKIN_SECRET` — секреты; при утечке смените оба (после смены секрета старые коды чекина перестанут действовать).
- Один polling-инстанс на токен. Если токен раньше использовал webhook, снимите его: `https://api.telegram.org/bot<token>/deleteWebhook`.
- После проверок закрывайте туннель: `tailscale funnel reset`.
- Файл прогресса рассчитан на один экземпляр Go-сервера; для бэкапа сохраняйте том `app_data`.

## Troubleshooting

| Симптом | Причина и решение |
| --- | --- |
| Backend перезапускается, в логах `telegram mode requires ...` | `CHECKIN_SECRET` короче 32 символов, пустой токен или `PUBLIC_WEBAPP_URL` не `https://` |
| Публичный адрес отдаёт 502 | Приложение не слушает `HTTP_PORT`: `docker compose ps`, локальный `/api/health`; туннель должен смотреть на тот же порт |
| `Funnel is not enabled on your tailnet` | Перейдите по ссылке из вывода CLI и включите Funnel в Access Controls (`nodeAttrs` с `attr: ["funnel"]`) |
| Ошибка сертификата при запуске Funnel | В админке не включены HTTPS Certificates (DNS → HTTPS Certificates) или MagicDNS |
| В `tailscale status` только IP | Норма: FQDN смотрите в `tailscale dns status` / `funnel status` / `status --json` |
| `invalid initData`, 401 | `PUBLIC_WEBAPP_URL` не совпадает с туннелем, либо Mini App открыт больше часа назад — откройте заново |
| 401 при расхождении часов | `auth_date` из будущего (больше минуты) отклоняется — синхронизируйте время |
| Бот не отвечает | Неверный токен, стоит webhook, `BOT_POLLING=false` или второй экземпляр polling |
| `address already in use` | Порт занят: измените `HTTP_PORT` и цель туннеля |
| Правки каталога не видны | `docker compose up -d --force-recreate backend` |
| В PowerShell `curl` возвращает объект | Используйте `curl.exe` |
| `the input device is not a TTY` в скрипте | Добавьте `-T`: `docker compose exec -T ...` |
| `checkin: Укажите корректный -id ...` | ID не соответствует `^[a-z0-9][a-z0-9-]{0,29}$` или TTL вне диапазона 1s…30m |

## Шпаргалка

В Windows замените `curl` на `curl.exe`.

```bash
# стек
docker compose up --build -d
docker compose ps
docker compose logs -f backend
docker compose up -d --force-recreate backend   # после правки каталога
docker compose down                              # down -v — сброс данных

# коды организатора
docker compose exec -T backend checkin -demo -id local-event
docker compose exec -T backend checkin -id <activity-id> -bot <bot-name> -ttl 15m

# здоровье
curl -fsS http://localhost:8080/api/health
curl -fsS https://<public-url>/api/health

# туннель Tailscale
tailscale dns status
tailscale funnel --bg 8080
tailscale funnel status
tailscale funnel reset
```

## Ссылки

- [README](../README.md) — развёртывание, HTTP API, QR-коды.
- [Telegram Mini Apps](https://core.telegram.org/bots/webapps) и [Bot API](https://core.telegram.org/bots/api).
- [Tailscale Funnel](https://tailscale.com/kb/1223/funnel), [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/), [ngrok](https://ngrok.com/docs).

