# Telegram Bot (Go)

Простой телеграм-бот на Go с echo-функционалом, командами `/start` и `/help`, health-check HTTP сервером и готовым Dockerfile.

## Возможности
- Долгий опрос (long polling) — работает локально без webhook
- Health-check на `GET /healthz` (порт настраивается)
- Кроссплатформенные скрипты запуска/сборки (Windows/Linux/macOS)
- Контейнеризация через Docker (multi-stage)

## Требования
- Go 1.22+
- Telegram Bot Token (получите у @BotFather)

## Переменные окружения
Создайте файл `.env` по примеру `.env.example` или задайте переменные в окружении:

- `TELEGRAM_BOT_TOKEN` — токен бота (обязательно)
- `DEBUG` — режим отладки (`true/false`), по умолчанию `false`
- `PORT` — порт для health-сервера, по умолчанию `8080`

## Локальный запуск (Windows)
1. Скопируйте `.env.example` в `.env` и заполните `TELEGRAM_BOT_TOKEN`.
2. Запуск через PowerShell:
   - `scripts/run.ps1` — запуск в интерпретаторе (`go run`)
   - `scripts/build.ps1` — сборка бинарника в `bin/bot.exe`

Также можно:
```
$env:TELEGRAM_BOT_TOKEN="<ваш токен>"
$env:PORT="8080"
go run ./cmd/bot
```

## Локальный запуск (Linux/macOS)
1. Скопируйте `.env.example` в `.env` и заполните `TELEGRAM_BOT_TOKEN`.
2. Запуск:
```
./scripts/run.sh
```
или сборка:
```
./scripts/build.sh
./bin/bot
```

## Docker
Сборка образа:
```
docker build -t bot-semyon:latest .
```
Запуск контейнера (long polling, без вебхука):
```
docker run --rm \
  -e TELEGRAM_BOT_TOKEN="<ваш токен>" \
  -e PORT=8080 -p 8080:8080 \
  bot-semyon:latest
```
Проверка health:
```
curl http://localhost:8080/healthz
```

## Деплой на сервер
- Вариант 1: Скопируйте бинарник и запустите как сервис (например, systemd)
- Вариант 2: Используйте Docker/Podman и оркестратор

Пример systemd unit (long polling, без reverse proxy):
```
[Unit]
Description=Telegram Bot (Go)
After=network.target

[Service]
User=ubuntu
WorkingDirectory=/opt/bot-semyon
Environment=TELEGRAM_BOT_TOKEN=<ваш токен>
Environment=PORT=8080
ExecStart=/opt/bot-semyon/bot
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

## Структура проекта
- `cmd/bot` — точка входа
- `internal/config` — загрузка конфигурации (.env и переменные окружения)
- `internal/bot` — логика телеграм-бота (echo, команды)
- `internal/http` — health-check сервер
- `scripts/` — скрипты запуска/сборки для Windows/Linux
- `Dockerfile` — сборка контейнера

## Заметки
- Проект использует long polling, что удобно для локальной разработки и простого деплоя. Для переключения на webhook потребуется внешний доступ (HTTPS) и настройка `SetWebhook` в Telegram API.
- Файл `.env` не коммитится (содержит секреты). Пример — `.env.example`.

## Лицензия
Без лицензии (по умолчанию все права защищены). Добавьте LICENSE при необходимости.
