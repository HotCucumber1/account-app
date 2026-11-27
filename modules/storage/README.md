# Storage service

Модуль файлового хранилища: S3-совместимое хранилище (MinIO) поверх общего
инфраструктурного каркаса go-sdk (MySQL, outbox/inbox, RabbitMQ).

## Сценарий

```text
HTTP / gRPC (healthz, reflection)
        ↓
relay → RabbitMQ (outbox)
        ↓
message-handler → inbox
```

Бизнес-сценарии поверх S3 будут добавляться по мере развития модуля; сейчас
реализована инфраструктура и файловое хранилище.

## Структура

- `cmd`: конфигурация, команды запуска и файлы сборки зависимостей по подсистемам: MySQL, миграции, AMQP, события и серверы.
- `internal/storage/domain`: интерфейс файлового хранилища.
- `internal/storage/infra/s3`: реализация `FileStorage` поверх MinIO.
- `internal/storage/infra/mysql`: repository provider; `migrations` — миграции модуля.
- `internal/storage/infra/handlers`: обработчики событий.
- `internal/integration-tests`: инфраструктура, контейнеры и интеграционные проверки.

## Запуск

Из корня репозитория:

```sh
mise run local-up
```

Корневой mise автоматически подключает модульный `compose.yaml`, собирает бинарник
и поднимает сервис и consumer в контейнерах.

Бинарник поддерживает `service` (по умолчанию) и `message-handler`.
`service` запускает HTTP, gRPC и relay. `message-handler` запускает consumer
и HTTP `/healthz`. Health endpoint отвечает 204 и проверяет liveness.

## Конфигурация

| Переменная | Значение по умолчанию |
| --- | --- |
| `STORAGE_APP_DEBUG` | `false` |
| `STORAGE_APP_GRACE_TIMEOUT` | `30s` |
| `STORAGE_HTTP_ADDRESS` | `:8082` |
| `STORAGE_GRPC_ADDRESS` | `:8081` |
| `STORAGE_MYSQL_ADDRESS` | `localhost:3306` |
| `STORAGE_MYSQL_DATABASE` | `storage` |
| `STORAGE_MYSQL_USER` | `storage` |
| `STORAGE_MYSQL_PASSWORD` | `storage` |
| `STORAGE_MYSQL_MAX_CONNECTIONS` | `10` |
| `STORAGE_MYSQL_CONNECTION_MAX_LIFETIME` | `30m` |
| `STORAGE_MYSQL_CONNECTION_MAX_IDLE_TIME` | `5m` |
| `STORAGE_MYSQL_CONNECT_TIMEOUT` | `5s` |
| `STORAGE_MYSQL_READ_TIMEOUT` | `10s` |
| `STORAGE_MYSQL_WRITE_TIMEOUT` | `10s` |
| `STORAGE_AMQP_URL` | `amqp://local:local@localhost:5672/` |
| `STORAGE_AMQP_QUEUE` | `storage.events` |
| `STORAGE_AMQP_CONNECT_TIMEOUT` | `5s` |
| `STORAGE_AMQP_PREFETCH_COUNT` | `10` |
| `STORAGE_RELAY_INTERVAL` | `1s` |
| `STORAGE_RELAY_BATCH_SIZE` | `100` |
| `STORAGE_RELAY_PUBLISH_TIMEOUT` | `10s` |
| `STORAGE_RELAY_LOCK_TIMEOUT` | `1s` |
| `STORAGE_S3_ENDPOINT` | `localhost:9000` |
| `STORAGE_S3_SECURE` | `false` |
| `STORAGE_S3_ACCESS_KEY` | `local` |
| `STORAGE_S3_SECRET_KEY` | `local` |
| `STORAGE_S3_BUCKET` | `storage` |
| `STORAGE_S3_REGION` | `us-east-1` |
| `STORAGE_S3_CONNECT_TIMEOUT` | `5s` |

DSN формируется рядом с connector через `mysqldriver.Config.FormatDSN()`;
`parseTime` и `utf8mb4` включаются там же. `--debug` также включает подробные логи.
Новые модули используют свой env-префикс.

## Миграции и сборка

```sh
mise run //modules/storage:generate-migration "Create a new table"
mise run //modules/storage:build
```

Генератор создаёт и регистрирует новую миграцию. Обе команды сервиса применяют
все таргеты миграций: модуль, outbox и inbox.

`build` генерирует контракты и локально собирает Linux-бинарник `dist/storage`.
Dockerfile только копирует его в образ. Для нативного запуска используйте задачу
`run`, для выбора архитектуры Linux-сборки — `GOARCH`.

## Гарантии

Оба процесса объявляют durable-очередь. Relay использует publisher confirms и
повторяет неудавшиеся публикации; backlog отправляется после восстановления
соединения. Ошибка подключения при первоначальном запуске останавливает процесс.

Доставка at-least-once. Inbox подавляет повторную обработку зафиксированных
`(consumer, event_id)`. Ошибки consumer и невалидные события попадают в
`<queue>.dead` через общий exchange `domain-event.dead`. Автоматический retry
consumer не включён.

HTTP и gRPC принудительно закрываются после grace timeout и возвращают ошибку,
для которой `errors.Is(err, context.DeadlineExceeded)` истинно.
Очистка outbox/inbox через SDK `Cleanup` в пример не входит.

## Проверки

```sh
mise run //modules/storage:all
mise run //modules/storage:integration-tests
```

Интеграционные тесты проверяют файловое хранилище: загрузку и скачивание файлов,
ошибку скачивания отсутствующего файла и удаление с отчётом об удалённых объектах.
Задача mise собирает Linux-бинарник и Docker-образ. Testcontainers запускает
сервис и consumer из этого образа вместе с MySQL, RabbitMQ и MinIO в отдельной сети.
Тестовый MySQL-пароль содержит специальные символы для проверки DSN.
