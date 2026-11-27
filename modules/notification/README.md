# Notification service

Сервис уведомлений: принимает события других модулей, рендерит шаблон и отправляет
email по SMTP, фиксируя статус отправки (queued / sent / failed).

## Сценарий

```text
RabbitMQ (domain-event) → message-handler → inbox → infra: шаблон → app.Send → SMTP
                                                                      ↓
                                                        MySQL: статус отправки
HTTP / gRPC → app.Send (синхронная отправка + статус)
```

App знает только универсальную отправку: `Send(recipient, subject, body)` не знает,
какое письмо отправляется. Инфраструктура (хендлеры событий) решает, какой
HTML-шаблон загрузить и какие данные подставить: новый тип письма — это новый
файл в `internal/notification/infra/templates/html/` и новый case в хендлере,
app при этом не меняется.

События-триггеры (routing keys в exchange `domain-event`):

| Событие                | Producer | Реакция                                   |
|------------------------|----------|-------------------------------------------|
| `account.AccountCreated` | account  | приветственное письмо на email из события |
| `access.RoleGranted`     | access   | письмо о выданной роли (только для `user`) |
| `group.MemberAdded`      | group    | письмо о добавлении в группу              |

Email получателя для событий с одним `AccountID` берётся из Account
(`GetAccountInfo` по gRPC).

HTTP: `POST /api/public/v1/notifications` с JSON `{"recipient","subject","body"}`,
ответ `{"notificationID","status","recipient","subject"}`. Статус отправки:
`GET /api/public/v1/notifications/{id}`.

gRPC: `notificationInternalAPI.NotificationService/Send` и `/GetStatus`.

## Конфигурация

Основные переменные окружения (префикс `NOTIFICATION_`): `SMTP_HOST`, `SMTP_PORT`,
`SMTP_FROM`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `ACCOUNT_GRPC_ADDRESS`, `AMQP_QUEUE`.
В локальном окружении письма ловит Mailpit: http://localhost:8025.

## Структура

```text
api/server/internalapi  gRPC-контракт (Send, GetStatus)
api/server/publicapi    HTTP-контракт (OpenAPI)
internal/notification/
  app/                  универсальная отправка: хранение, mailer, статус
  domain/               модель уведомления и интерфейсы репозитория и mailer
  infra/account/        gRPC-клиент Account (получение email)
  infra/mailer/         SMTP-отправитель
  infra/mysql/          репозиторий уведомлений и миграции
  infra/templates/      HTML-шаблоны писем (html/*.html) и рендер
  infra/handlers/       хендлеры событий (выбор шаблона), gRPC и HTTP
```
