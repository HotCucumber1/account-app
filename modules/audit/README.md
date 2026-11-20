# Audit service

Автономный сборщик журнала аудита: модуль слушает события других сервисов в
RabbitMQ и в неизменяемом виде сохраняет их в свою БД. Прямых вызовов в audit
нет — публичного и внутреннего API у модуля нет, наружу торчит только
`/healthz`.

## Сценарий

```text
auth/account/session/access/group ──> outbox ──> RabbitMQ (exchange domain-event)
                                                        │
                                                        ▼
                            audit: consumer -> inbox -> audit_event (MySQL)
```

Каждое событие аудита фиксирует «что, когда, где»:

| Поле            | Откуда берётся                                            |
| --------------- | --------------------------------------------------------- |
| что (`event_type`) | тип события envelope'а                                  |
| когда (`occurred_at`) | время события из envelope'а (не время записи)         |
| где (`producer`) | сервис-продюсер                                           |

Полный payload события сохраняется рядом в JSON как `{"type_url", "value"}` —
аудит ничего не знает о схемах payload'ов других модулей и не интерпретирует
бизнес-данные; расшифровкой payload'а занимаются потребители журнала. Таблица
`audit_event` append-only: события не изменяются и не удаляются.

## Структура

- `cmd`: конфигурация, команда `service`, файлы сборки зависимостей по подсистемам: MySQL, миграции, AMQP, приложение.
- `internal/audit/app`: модель `Event`, операция `Append` (валидация + запись), интерфейс репозитория; транзакционная граница через SDK `UnitOfWork`.
- `internal/audit/infra/mysql`: `repository` — append-only репозиторий, `migrations` — миграции модуля.
- `internal/audit/infra/handlers/events`: универсальный обработчик событий.
- `internal/integration-tests`: инфраструктура, контейнеры и интеграционные проверки.

Audit — отдельный микросервис и не зависит от кода и схем других модулей: он
не знает ни типов, ни payload'ов событий, поэтому новые события и новые
продюсеры подхватываются без изменений в audit.

## Запуск

Из корня репозитория:

```sh
mise run local-up
```

Бинарник поддерживает единственную команду `service` (по умолчанию): consumer
событий и HTTP `/healthz`. Health endpoint отвечает 204 и проверяет liveness.

## Конфигурация

| Переменная | Значение по умолчанию |
| --- | --- |
| `AUDIT_APP_DEBUG` | `false` |
| `AUDIT_APP_GRACE_TIMEOUT` | `30s` |
| `AUDIT_HTTP_ADDRESS` | `:8082` |
| `AUDIT_MYSQL_ADDRESS` | `localhost:3306` |
| `AUDIT_MYSQL_DATABASE` | `audit` |
| `AUDIT_MYSQL_USER` | `audit` |
| `AUDIT_MYSQL_PASSWORD` | `audit` |
| `AUDIT_MYSQL_MAX_CONNECTIONS` | `10` |
| `AUDIT_MYSQL_CONNECTION_MAX_LIFETIME` | `30m` |
| `AUDIT_MYSQL_CONNECTION_MAX_IDLE_TIME` | `5m` |
| `AUDIT_MYSQL_CONNECT_TIMEOUT` | `5s` |
| `AUDIT_MYSQL_READ_TIMEOUT` | `10s` |
| `AUDIT_MYSQL_WRITE_TIMEOUT` | `10s` |
| `AUDIT_AMQP_URL` | `amqp://local:local@localhost:5672/` |
| `AUDIT_AMQP_QUEUE` | `audit.events` |
| `AUDIT_AMQP_CONNECT_TIMEOUT` | `5s` |
| `AUDIT_AMQP_PREFETCH_COUNT` | `10` |

DSN формируется рядом с connector через `mysqldriver.Config.FormatDSN()`;
`parseTime` и `utf8mb4` включаются там же. `--debug` также включает подробные логи.

## Миграции и сборка

```sh
mise run //modules/audit:generate-migration "Create a new table"
mise run //modules/audit:build
```

Генератор создаёт и регистрирует новую миграцию. Реализуйте `Up`: начальная
заглушка возвращает ошибку. `service` применяет все таргеты миграций: модуль
и inbox (outbox у audit нет — модуль ничего не публикует).

`build` собирает Linux-бинарник `dist/audit`. Dockerfile только копирует его
в образ. Для нативного запуска используйте задачу `run`, для выбора архитектуры
Linux-сборки — `GOARCH`.

## Гарантии

Событие записывается в той же транзакции, что и маркер inbox: успех коммита
означает и запись в `audit_event`, и отметку об обработке. Идентификатор события
из envelope'а — первичный ключ, поэтому дубль записи невозможен.

Очередь и DLQ объявляются durable. Доставка at-least-once: inbox подавляет
повторную обработку зафиксированных `(consumer, event_id)`. Ошибки consumer и
невалидные события попадают в `<queue>.dead` через общий exchange
`domain-event.dead`; автоматический retry не включён, восстановление ручное.

Все события домена доставляются в audit: очередь привязана к exchange
`domain-event` по wildcard-ключу `#`, новые типы событий и новые продюсеры
подхватываются без изменений в audit.

## Проверки

```sh
mise run //modules/audit:all
mise run //modules/audit:integration-tests
```

Интеграционные тесты публикуют в RabbitMQ произвольные события (в том числе
типы, которых нет ни в одном модуле) и проверяют записи в `audit_event`
(что/когда/где + payload), а также что повторная доставка не создаёт вторую
запись. Задача mise собирает Linux-бинарник и Docker-образ. Testcontainers
запускает сервис из этого образа вместе с MySQL и RabbitMQ в отдельной сети.
Тестовый MySQL-пароль содержит специальные символы для проверки DSN.
