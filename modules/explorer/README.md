# Explorer service

Продукт для мобильного приложения World Explorer (Fog of War карта): мобильный
клиент отправляет GPS-треки и точки, сервер ведёт исследованную территорию
(сетка ячеек 1/20000°, идентичная клиентской), считает статистику и лидерборд.
Веб-статистика доступна через gateway.

## Сценарий

```text
HTTP / gRPC → app → unit of work → track/points/cells + outbox (одна MySQL-транзакция)
                                             ↓
                                      relay → RabbitMQ
                                             ↓
                              message-handler → inbox → лог
```

## HTTP API (public)

Все запросы требуют заголовок `X-Account-ID` (ставится gateway после
auth-interceptor).

- `POST /api/public/v1/tracks` — создать трек (`{"startedAt": ...}`, опционально).
- `GET /api/public/v1/tracks?status=&limit=&offset=` — список своих треков.
- `GET /api/public/v1/tracks/{trackId}` — трек по ID.
- `PATCH /api/public/v1/tracks/{trackId}` — завершить трек (`{"endedAt": ...}`).
- `POST /api/public/v1/tracks/{trackId}/points` — батч точек (до 1000):
  `{"points":[{"latitude","longitude","timestamp","accuracy","exploreRadius"}]}`.
  Сервер сам вычисляет пройденную дистанцию (haversine) и ячейки, открытые
  в радиусе `exploreRadius`, и возвращает `{"recorded","cellsExplored"}`.
- `GET /api/public/v1/tracks/{trackId}/points?after=&limit=` — выгрузка точек
  с курсором по времени (для синхронизации клиента).
- `GET /api/public/v1/stats/me` — личная статистика: треки, дистанция,
  кол-во ячеек и суммарная площадь.
- `GET /api/public/v1/stats/overview` — агрегат по всем пользователям.
- `GET /api/public/v1/leaderboard?limit=` — топ пользователей по площади.

gRPC (internal): `explorerInternalAPI.ExplorerService/GetTrack|ListTracks`,
reflection включён.

## События

Публикуются через outbox в exchange `domain-event`, routing key
`explorer.<Type>`: `TrackCreated`, `TrackCompleted`, `PointsRecorded`,
`CellsExplored` (`api/events/events.proto`). Message-handler потребляет
собственные события (binding по этим ключам) с inbox-дедупликацией.

## Геосетка

`internal/explorer/domain/geo` — Go-порт клиентской сетки
(`ExplorationGrid`/`GeoMath` из realworld-map): шаг 1/20000°, ряд 0 на широте
−90°, колонка 0 на долготе −180°, колонки замыкаются через антимеридиан,
площадь ячейки зависит от широты (`cos`). Покрыто unit-тестами
(`geo_test.go`), включая антимеридиан и площадь.

## Структура

- `cmd`: конфигурация и команды `service` (HTTP + gRPC + relay) и
  `message-handler` (consumer + `/healthz`).
- `internal/explorer/app`: транзакционная граница через SDK
  `UnitOfWorkWithRepositoryProvider`; query-сервис в `app/query`.
- `internal/explorer/domain`: модели Track/Point/Cell, сервис треков,
  интерфейс репозитория, события.
- `internal/explorer/infra/mysql`: репозиторий, query-сервис, миграции
  (`track`, `track_point`, `explored_cell`).
- `internal/explorer/infra/event`: доменные события → protobuf.
- `internal/explorer/infra/handlers`: HTTP (strict oapi), gRPC, события.
- `internal/integration-tests`: testcontainers (MySQL, RabbitMQ, оба процесса).

## Gateway

`config/gateway/routes.yaml` проксирует `/explorer/api/public/v1/...` на
`explorer-service:8082` с интерцепторами `auth-interceptor` и
`access-interceptor` (`resource: module.explorer`, `action: access`).
Продукт зарегистрирован в `modules/appreg/config/products.yaml`.

## Запуск

```sh
mise run local-up
```

## Конфигурация

| Переменная | Значение по умолчанию |
| --- | --- |
| `EXPLORER_APP_DEBUG` | `false` |
| `EXPLORER_APP_GRACE_TIMEOUT` | `30s` |
| `EXPLORER_HTTP_ADDRESS` | `:8082` |
| `EXPLORER_GRPC_ADDRESS` | `:8081` |
| `EXPLORER_MYSQL_ADDRESS` | `localhost:3306` |
| `EXPLORER_MYSQL_DATABASE` | `explorer` |
| `EXPLORER_MYSQL_USER` | `explorer` |
| `EXPLORER_MYSQL_PASSWORD` | `explorer` |
| `EXPLORER_AMQP_URL` | `amqp://local:local@localhost:5672/` |
| `EXPLORER_AMQP_QUEUE` | `explorer.events` |
| `EXPLORER_AMQP_PREFETCH_COUNT` | `10` |
| `EXPLORER_RELAY_INTERVAL` | `1s` |
| `EXPLORER_RELAY_BATCH_SIZE` | `100` |

## Гарантии

Успех API означает commit бизнес-данных и outbox одной транзакцией.
Доставка событий at-least-once, inbox подавляет повторы `(consumer, event_id)`,
ошибки уходят в `explorer.events.dead`. Ячейки хранятся с правилом «keep
earliest» (`LEAST(first_visited_at)`), повторная загрузка тех же ячеек не
увеличивает счётчики.

## Проверки

```sh
mise run //modules/explorer:all
mise run //modules/explorer:integration-tests
```

Юнит-тесты: геосетка (haversine, площадь, ячейки в радиусе) и доменный сервис
треков (валидация, дистанция, ячейки, завершение). Интеграционные тесты:
жизненный цикл трека (создание → точки → завершение → курсорная выгрузка),
изоляция аккаунтов и валидация, статистика и лидерборд, обработка событий
message-handler'ом с проверкой inbox.
