# itatmisis-bot-extended

Telegram-бот и Mini App для активностей ITAM. Студент находит мероприятие или курс, открывает карточку с датой, местом и описанием, записывается и подтверждает посещение по коду организатора. Запись и чекин видны в карточке и в разделе «Мои записи». С главного экрана доступны менторская программа и другие инициативы ITAM.

## Структура

| Папка | Содержимое |
| --- | --- |
| `frontend/` | React, TypeScript, Tailwind CSS, Vite и контейнер Caddy |
| `backend/cmd/server/` | Точка входа Go API и Telegram-бота |
| `backend/cmd/checkin/` | Команда организатора для выпуска кодов |
| `backend/internal/` | Каталог, хранение прогресса, HTTP API, подписание кодов и интеграция с Telegram |
| `backend/configs/` | Пример каталога для развёртывания |
| `compose.yaml` | Запуск фронтенда и бэкенда в отдельных контейнерах |

Go-бэкенд использует стандартную библиотеку. Размещение исполняемых команд и приватных пакетов следует [шаблону Go Project Layout](https://github.com/golang-standards/project-layout/blob/master/README.md).

## Быстрый старт для деплоя

Короткая последовательность для запуска на сервере. Подробности и пояснения — в разделе «[Развёртывание в Telegram](#развёртывание-в-telegram)».

Требуется: сервер с Docker и Docker Compose, публичный домен с DNS на этот сервер и открытые входящие порты TCP 80 и 443. Команды даны для bash (Linux и macOS); варианты для Windows приведены в PowerShell-блоках.

```bash
# 1. Клонируйте репозиторий и перейдите в него
git clone <repo-url> itam-tg-app && cd itam-tg-app

# 2. Создайте каталог активностей из примера и отредактируйте его под себя
cp backend/configs/activities.example.json backend/configs/activities.json

# 3. Создайте .env и сгенерируйте секрет для кодов
cp .env.example .env
openssl rand -hex 32   # вставьте результат в CHECKIN_SECRET ниже
```

Windows (PowerShell):

```powershell
git clone <repo-url> itam-tg-app; cd itam-tg-app
Copy-Item backend/configs/activities.example.json backend/configs/activities.json
Copy-Item .env.example .env
docker run --rm alpine/openssl rand -hex 32   # если openssl не установлен
```

Заполните `.env` (значения ниже — для боевого режима Telegram):

```dotenv
APP_MODE=telegram
SITE_ADDRESS=app.example.org
BIND_ADDRESS=0.0.0.0
HTTP_PORT=80
HTTPS_PORT=443
TELEGRAM_BOT_TOKEN=замените_токеном_из_BotFather
PUBLIC_WEBAPP_URL=https://app.example.org/
CHECKIN_SECRET=замените_случайным_ключом
MENTORSHIP_URL=https://itatmisis.ru/
BOT_POLLING=true
CATALOG_SOURCE=./backend/configs/activities.json
```

```bash
# 4. Соберите и запустите контейнеры
docker compose up --build -d

# 5. Проверьте, что API отвечает (ожидается ответ от /api/health)
curl -fsS https://app.example.org/api/health
# Windows (PowerShell): curl.exe -fsS https://app.example.org/api/health
```

6. В [@BotFather](https://t.me/BotFather) назначьте `https://app.example.org/` как **Main Mini App** бота (это включает ссылки `?startapp=`). Дополнительно можно задать кнопку меню через `/setmenubutton`.

Готово: приложение открывается по адресу `https://app.example.org/` и запускается из Telegram. Полезные команды: `docker compose ps` — статус, `docker compose logs -f backend` — логи, `docker compose down` — остановка. Для демо-режима без Telegram используйте `APP_MODE=demo`; после правки каталога выполните `docker compose up -d --force-recreate backend`.

## Локальная разработка

Нужны Go 1.24+ и Node.js 24 LTS или Node.js 22.12+ с npm.

В первом терминале запустите Go API из корня проекта.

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

Во втором терминале запустите Vite из корня проекта.

```bash
cd frontend
npm install
npm run dev
```

Откройте [http://localhost:5173](http://localhost:5173). Vite передаёт запросы `/api` Go-серверу на `127.0.0.1:8080`. Для другого адреса запустите Vite с переменной `API_PROXY_TARGET`.

В деморежиме запись доступна в обычном браузере. Добавьте активность с ID `local-event` в файл каталога `configs/activities.example.json`, запишитесь на неё и выпустите код в папке `backend`.

```bash
go run ./cmd/checkin -demo -id local-event
```

Вставьте выданный код в карточку или в поле «Код или ссылка от организатора», которое открывается кнопкой «Сканировать QR» в браузере. Подтвердите посещение и обновите страницу. Подтверждение должно остаться в «Моих записях».

```bash
# В backend/
go test ./...
go vet ./...

# Во frontend/
npm run typecheck
npm run build
```

Нужен полный цикл в Telegram на локальной машине — Mini App, `?startapp=` и QR без VPS? Пошаговый сценарий с туннелем: [docs/local-development.md](docs/local-development.md).

## Docker

### Демо

Скопируйте настройки и запустите контейнеры из корня проекта.

```bash
cp .env.example .env
docker compose up --build -d
docker compose ps
```

В Windows вместо `cp` выполните `Copy-Item .env.example .env`, остальные команды совпадают.

Откройте [http://localhost:8080](http://localhost:8080). Для проверки добавьте активность `local-event` в демо-каталог и используйте `docker compose exec -T backend checkin -demo -id local-event`. Остановить контейнеры можно командой `docker compose down`. Данные сохраняются в томе `app_data`.

### Развёртывание в Telegram

1. Создайте бота через [@BotFather](https://t.me/BotFather). Подготовьте публичный домен, направьте DNS на сервер и откройте входящие порты TCP 80 и 443.
2. Выполните `cp backend/configs/activities.example.json backend/configs/activities.json` (Windows: `Copy-Item backend/configs/activities.example.json backend/configs/activities.json`). Добавьте свои активности в пустой каталог. Укажите даты в RFC 3339 с часовым поясом. Допустимые значения `kind` — `event` и `course`. Для `id` используйте до 30 строчных латинских букв, цифр или дефисов, начиная с буквы или цифры. Сохраняйте ID опубликованной активности при изменении её описания или даты. Для нового потока курса назначайте новый ID.
3. Заполните `.env` по примеру ниже. Сгенерируйте ключ для кодов командой `openssl rand -hex 32` (если `openssl` не установлен: `docker run --rm alpine/openssl rand -hex 32`). Направьте `MENTORSHIP_URL` на страницу программы, если есть отдельная ссылка. По умолчанию кнопка ведёт на официальный сайт ITAM.

```dotenv
APP_MODE=telegram
SITE_ADDRESS=app.example.org
BIND_ADDRESS=0.0.0.0
HTTP_PORT=80
HTTPS_PORT=443
TELEGRAM_BOT_TOKEN=замените_токеном_из_BotFather
PUBLIC_WEBAPP_URL=https://app.example.org/
CHECKIN_SECRET=замените_случайным_ключом
MENTORSHIP_URL=https://itatmisis.ru/
BOT_POLLING=true
CATALOG_SOURCE=./backend/configs/activities.json
```

4. Запустите `docker compose up --build -d`. Caddy обслуживает фронтенд, выпускает TLS-сертификат и проксирует запросы `/api` к Go. Проверьте `https://app.example.org/api/health`.
5. Назначьте тот же HTTPS-адрес как **Main Mini App** в настройках бота в BotFather. Это включает запуск через ссылки `?startapp=`. При желании задайте кнопку меню через `/setmenubutton`. В личном чате с ботом команды `/start` и `/app` отправляют кнопку «Открыть ITAM».
6. Для проверки откройте приложение в мобильном Telegram, запишитесь, отсканируйте QR-код активности с открытым чекином, подтвердите посещение и проверьте статус в «Моих записях». Для первой проверки удобно создать активность, которая начинается в ближайшие 30 минут.

Бот получает обновления через long polling. Используйте один экземпляр на токен. Если токен раньше работал с webhook, снимите webhook через метод Telegram Bot API `deleteWebhook` перед включением polling. Для запуска только API укажите `BOT_POLLING=false`. После обновления файла каталога выполните `docker compose up -d --force-recreate backend`. Файл прогресса рассчитан на один экземпляр Go-сервера. Для резервного копирования сохраните постоянный том `app_data`.

## QR-коды для организатора

Один QR-код может открыть карточку и заполнить поле для чекина. Регистрация и подтверждение посещения остаются отдельными действиями студента.

```bash
# Из корня проекта. Укажите ID и имя бота без @.
link="$(docker compose exec -T backend checkin -id welcome-meetup -bot YOUR_BOT -ttl 15m)"
printf '%s\n' "$link"
```

Windows (PowerShell):

```powershell
$link = docker compose exec -T backend checkin -id welcome-meetup -bot YOUR_BOT -ttl 15m
$link
```

Установите `qrencode`: `brew install qrencode` (macOS), `sudo apt install qrencode` (Debian/Ubuntu) или `choco install qrencode` / `scoop install qrencode` (Windows). Создайте QR-код ссылки и покажите его на входе.

```bash
printf '%s' "$link" | qrencode -s 8 -o itam-checkin.png
```

Windows (PowerShell):

```powershell
qrencode -s 8 -o itam-checkin.png "$link"
```

В мобильном Telegram кнопка «Сканировать QR» открывает встроенный сканер. Системная камера также может открыть ссылку Telegram. Для ручного ввода передайте ту же ссылку или получите код, убрав флаг `-bot`. Когда код истечёт, выпустите новый. Для постоянного QR, который только открывает карточку, закодируйте `https://t.me/YOUR_BOT?startapp=event_welcome-meetup`.

В режиме Telegram запись доступна ещё 90 минут после начала. Чекин открывается за 30 минут до начала и закрывается через 90 минут после старта. Сервер сверяет подписанный код с ID активности, сроком действия и записью студента. Код общий для участников активности и действует до 30 минут после выпуска. Организатор показывает актуальный QR на месте.

## Связь с организатором

Чтобы назначить организатора, добавьте к нужной активности в серверном каталоге `organizerTelegramId` с числовым Telegram ID её организатора, например `"organizerTelegramId": 123456789`. После правки каталога перезапустите бэкенд. Это поле доступно серверу и не выдаётся в публичном каталоге.

Назначенный организатор может показать или скрыть контакты в карточке. Настройки сохраняются отдельно для каждой активности.

## Профиль в Mini App

Во вкладке «Профиль» можно сохранить имя или псевдоним, описание, контакты, интересы и навыки. Полный профиль доступен владельцу по проверенной подписи Telegram. Удаление профиля сохраняет записи на активности и отметки о посещении.

Профиль ментора открывается из поиска и подборки, если профиль открыт и в нём сохранён статус ментора. В открытом профиле может отображаться аватарка Telegram. Показ описания и контактов настраивается отдельно. Если пользователь включил показ контактов и у него есть Telegram-ник, в карточке также доступна ссылка на его чат. Контакты по умолчанию видны только владельцу и не входят в поиск или ленты.

Профили хранятся в `data/telegram-profiles` в томе `app_data`. Демо хранит профили в отдельном каталоге `data/demo-profiles`.

## Разделы мини-приложения

Вкладки «Мероприятия» и «Курсы» содержат отдельные списки с поиском по названию, месту, описанию или теме. В карточке можно посмотреть расписание, записаться и отменить запись до подтверждения посещения. В режиме «Мои записи» доступны свои регистрации.

На вкладке «Менторы» можно найти открытый профиль по имени, интересу или навыку и оставить заявку. Отправленные заявки видны в «Моих заявках», полученные — во «Входящих». Контакт для ответа указывается по желанию и показывается получателю. Заявки сохраняются в `data/telegram-mentor-requests.json` в томе `app_data`, а в деморежиме используется отдельный файл `data/demo-mentor-requests.json`.

Во вкладке «Люди» можно искать открытые профили участников по имени, интересам и навыкам. Профили менторов вынесены во вкладку «Менторы». Под поиском показаны популярные варианты. В отдельном окне можно выбрать несколько навыков или тем и применить их вместе. Результат должен подходить хотя бы под один выбранный вариант и под текст поиска. «Сервисы ITAM» содержит поиск и карточки менторской программы и клубов. Анкета и история посещений открываются по аватарке в шапке.

Курсы и мероприятия загружаются из каталога. Во вкладках «Люди» и «Менторы» отображаются открытые профили участников.

## HTTP API

| Метод и путь | Назначение |
| --- | --- |
| `GET /api/health` | Проверка доступности |
| `GET /api/config` | Режим приложения и ссылка программы |
| `GET /api/activities` | Каталог с окнами регистрации и чекина. При авторизации включает прогресс пользователя |
| `GET /api/profile` | Собственный профиль. Возвращает `{"profile": null}`, если пользователь ещё его не заполнил |
| `PUT /api/profile` | Создаёт или заменяет собственный профиль. `discoverable` открывает профиль, `shareBio` раскрывает описание, `shareContacts` показывает контакты |
| `PATCH /api/profile` | Синхронизирует Telegram-ник и аватарку существующего профиля из проверенного initData с учётом настроек видимости |
| `DELETE /api/profile` | Удаляет собственный профиль и возвращает `{"profile": null}` |
| `GET /api/profiles/{ref}` | Возвращает разрешённые поля открытого профиля. `ref` выдаётся в карточках рекомендаций и не раскрывает Telegram ID |
| `GET /api/mentor-requests` | Возвращает исходящие и входящие заявки текущего пользователя |
| `PUT /api/mentor-requests/{ref}` | Сохраняет заявку открытому ментору. Тело запроса содержит `name`, `topic` и необязательное `contact`. Повторный запрос возвращает успех без создания дубля |
| `GET /api/search/profiles?kind=people` | Показывает открытые профили других участников без менторов |
| `GET /api/search/profiles/skills?kind=people` | Возвращает навыки открытых профилей участников. `kind=mentors` выбирает навыки менторов |
| `GET /api/search/profiles?q=...&kind=people` | Ищет открытые профили по имени, интересам и навыкам. `kind=mentors` ограничивает поиск менторами, Повторяющийся параметр `skill` фильтрует по любому из указанных навыков |
| `GET /api/recommendations/{feed}` | Личная лента `events`, `courses`, `mentors` или `people`. Возвращает до 20 карточек с причинами подбора |
| `PUT /api/activities/{id}/registration` | Запись. Возвращает `registeredAt` |
| `DELETE /api/activities/{id}/registration` | Отменяет запись текущего пользователя до подтверждения посещения |
| `PUT /api/activities/{id}/checkin` | Чекин с JSON-телом `{"code":"ck_..."}`. Возвращает `registeredAt` и `checkedInAt` |
| `GET /api/activities/{id}/organizer` | Возвращает способ связи и права текущего пользователя |
| `PUT /api/activities/{id}/organizer` | Сохраняет `mode` (`off` или `contacts`) и `contacts`. Доступно назначенному организатору |

Mini App передаёт `Authorization: tma <Telegram.WebApp.initData>`. Go проверяет подпись Telegram и принимает данные запуска в течение часа. После этого пользователь может заново открыть Mini App. Изменяющие запросы требуют авторизацию, повторная запись или отметка сохраняет исходные даты. Демо использует отдельный файл прогресса и отдельный заголовок `X-Demo-User`.

При раздельном размещении настройте HTTPS-хост фронтенда так, чтобы он проксировал `/api` на Go-сервер по внутренней сети. Для контейнера фронтенда адрес задаётся переменной `API_UPSTREAM`.

Документация по компонентам — [Telegram Mini Apps](https://core.telegram.org/bots/webapps), [Telegram Bot API](https://core.telegram.org/bots/api), [Tailwind CSS с Vite](https://tailwindcss.com/docs/installation/using-vite), [Caddy и HTTPS](https://caddyserver.com/docs/quick-starts/reverse-proxy).
