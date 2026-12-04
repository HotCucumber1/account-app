# AppReg

Реестр продуктов платформы. Единственный источник правды — yaml-файл `config/products.yaml`
(kind: `appreg/products/v1`), который монтируется в сервис при запуске (в локальной среде —
через volume в `compose.yaml`). База данных не используется: реестр целиком загружается
в память при старте.

Сервис:

- отдаёт список продуктов для сайдбара: `GET /api/public/v1/products` и
  `GET /api/public/v1/products/{id}` (аутентификация — заголовок `X-Account-ID` от шлюза);
- предоставляет внутренний gRPC API `AppRegService` (`ListProducts`, `GetProduct`).

## Схема реестра

```yaml
kind: appreg/products/v1
products:
  - id: slides            # [a-z][a-z0-9_]*, уникален
    name: Slides          # имя для сайдбара
    description: Презентации
    icon: slides
    entrypoint: /slides/
    access:               # канонические значения для access-модуля
      resource: slides    # уникален между продуктами
      actions: [ view, edit ]
```

## Конфигурация

Только env-переменные (префикс `APPREG_`): `APP_GRACE_TIMEOUT`, `HTTP_ADDRESS` (`:8082`),
`GRPC_ADDRESS` (`:8081`), `REGISTRY_PATH` (`config/products.yaml`).

## Разработка

- `mise run //modules/appreg:generate` — кодогенерация из `.proto`/`.oapi.yaml`;
- `mise run //modules/appreg:test` — unit-тесты;
- `mise run //modules/appreg:integration-tests` — integration-тесты (RabbitMQ + сервис);
- `mise run //modules/appreg:lint` — golangci-lint.
