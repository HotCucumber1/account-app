# Cinemareg service

Персональный кинематографический реестр: пользователь ведёт каталог фильмов,
оценивает их (1–10), пишет заметки, сохраняет ссылки на просмотр и получает
подсказки по названию из внешнего источника метаданных.

## Сценарий

```text
HTTP / gRPC → app → unit of work → MySQL + outbox (одна транзакция)
                                          ↓
                                   relay → RabbitMQ (exchange domain-event)
                                          ↓
                          message-handler → inbox → лог (инфраструктура для будущих интеграций)
```

- Данные изолированы по владельцу: все операции адресованы аккаунту из заголовка
  `X-Account-ID`, который выставляет gateway-интерцептор `auth`. Токены сервис не проверяет.
- Публикация доменных событий — строго через транзакционный outbox (NFR-2); ошибки
  доставки уходят в DLQ `cinemareg.events.dead` (NFR-3).
- Идентификаторы — UUID v7, в MySQL хранятся как `BINARY(16)` (NFR-4).

## HTTP API (`/cinemareg/api/public/v1`, за gateway)

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/movies/suggest?q=...&limit=` | подсказки из внешнего источника метаданных (пустой список, если провайдер отключён) |
| `POST` | `/movies` | добавить фильм (`externalId` — предзаполнение из подсказки) |
| `GET` | `/movies?status=&genre=&q=&min_rating=&sort=&order=&limit=&offset=` | список с фильтрами, сортировкой и пагинацией; ответ `{items, total}` |
| `GET` | `/movies/{movieId}` | карточка фильма со заметками и ссылками |
| `PATCH` | `/movies/{movieId}` | редактирование, смена статуса, оценка (`rating`: 1–10 ставит, 0 сбрасывает) |
| `DELETE` | `/movies/{movieId}` | удалить фильм (физическое удаление + `MovieRemoved`) |
| `POST` / `PATCH` / `DELETE` | `/movies/{movieId}/notes[/{noteId}]` | заметки |
| `POST` / `PATCH` / `DELETE` | `/movies/{movieId}/links[/{linkId}]` | ссылки на просмотр; `isPrimary` — основная ссылка (одна на фильм) |
| `POST` | `/movies/{movieId}/recommendations` | порекомендовать фильм: `{accountIds: [...]}`; принимает запрос и рассылает письма асинхронно (202) |
| `GET` | `/stats?since=` | агрегаты: количество по статусам, средняя оценка, средняя за период |

Ошибки — `{code, message}`: `invalid_request` (400), `movie_not_found`,
`note_not_found`, `watch_link_not_found` (404), `movie_already_exists` (409 —
повторный `externalId` в каталоге).

Сортировка: `added_at` (по умолчанию `desc`), `title` (по умолчанию `asc`),
`rating` (`COALESCE(rating, 0)`, по умолчанию `desc`).

## gRPC

`cinemaregInternalAPI.CinemaregService/GetMovie` — карточка фильма по `MovieID`
и `AccountID` (для будущих интеграций, например уведомлений).

## События

Exchange `domain-event`, routing key `cinemareg.<EventType>`: `MovieAdded`,
`MovieUpdated`, `MovieRated`, `MovieRemoved`, `NoteAdded`, `NoteUpdated`,
`NoteRemoved`, `WatchLinkAdded`, `WatchLinkRemoved`, `MovieRecommended`.
Все события несут `MovieID` и `AccountID`.

`MovieRecommended` — самодостаточное: помимо идентификаторов несёт имя
владельца, сводку фильма (`MovieSummary`) и получателей с email
(`RecommendationRecipient`). Email/имя резолвит сам `cinemareg` через internal
gRPC `account` (`CINEMAREG_ACCOUNT_GRPC_ADDRESS`) до транзакции; потребители —
в первую очередь базовый `notification` — не зависят от продуктовых сервисов.

События `MovieAdded` и `MovieRated` предназначены для модуля `notification`;
модуль `audit` получает их автоматически (слушает `#`). Сам `cinemareg` в v1
ничего не потребляет: `message-handler` слушает очередь `cinemareg.events`
(binding `cinemareg.*`) с inbox-дедупликацией — инфраструктура заложена для
будущих интеграций (например, `AccountDeleted`).

## Автодополнение метаданных (FR-20…FR-27)

- Провайдер метаданных — сущность app-слоя: интерфейс `app.MetadataProvider`
  (`Suggest`, `Find`); реализация — TMDB-клиент (`infra/metadata/tmdb.go`),
  построенный на **сгенерированном клиенте** из OpenAPI-схемы
  `api/metadata/metadata.oapi.yaml` (инфраструктура не собирает URL вручную).
- Конфигурация: `CINEMAREG_METADATA_PROVIDER` (`tmdb` | `manual` | пусто),
  `CINEMAREG_METADATA_API_KEY`, `CINEMAREG_METADATA_BASE_URL`,
  `CINEMAREG_METADATA_TIMEOUT`, `CINEMAREG_METADATA_CACHE_TTL`,
  `CINEMAREG_METADATA_RATE_PER_SECOND`.
- Без ключа (или при `manual`) провайдер отключается: `/movies/suggest`
  возвращает пустой список, добавление фильма работает только с ручным вводом
  (FR-24), pipeline не зависит от внешнего API.
- Ключ подставляется через файл `modules/cinemareg/.env` (не коммитится,
  подключается в `compose.yaml` через `env_file`):
  ```sh
  CINEMAREG_METADATA_PROVIDER=tmdb
  CINEMAREG_METADATA_API_KEY=<ключ>
  ```
  После правки файла перезапустите сервисы модуля (`mise run local-up` или
  `docker compose ... up -d --force-recreate cinemareg-service`).
  Секреты в репозиторий не коммитятся.
- Выбор подсказки → `POST /movies` с `externalId` (`tmdb:12345`) — поля
  карточки предзаполняются; всё остаётся редактируемым (FR-25).
- Если постер не указан, он подбирается по названию (первая подсказка, FR-23).
- Поисковые запросы кэшируются в памяти (TTL `CACHE_TTL`) и ограничены
  rate-limit'ом `RATE_PER_SECOND` запросов в секунду (FR-26).
- Ошибка внешнего API никогда не прерывает операции каталога: enrichment
  молча пропускается, `suggest` возвращает пустой список (FR-24, NFR-5).

## Интеграция с платформой

- Gateway: `config/gateway/routes.yaml` — `/cinemareg/api/public/v1/...` через
  `auth-interceptor` и `access-interceptor` (ресурс `module.cinemareg`,
  действие `access`).
- RBAC: как остальные модули платформы. Роль с правом `module.cinemareg` /
  `access` создаётся администратором через API `access` и выдаётся
  пользователям/группам (роли группы получают её участники автоматически),
  код в `cinemareg` для этого не требуется.
- `notification`: письма по `MovieAdded` / `MovieRated` (когда модуль добавит
  шаблоны).
- `account`: `GetAccountInfo` нужен потребителям событий (например,
  notification), сам `cinemareg` в v1 к `account` не обращается.

## Структура

```text
api/events/events.proto                доменные события (package cinemaregEvents)
api/server/internalapi/internalapi.proto  внутренний gRPC
api/server/publicapi/publicapi.oapi.yaml  публичный HTTP-контракт
api/metadata/metadata.oapi.yaml        схема TMDB API → сгенерированный клиент
cmd/                                   service (HTTP+gRPC+relay) и message-handler
internal/cinemareg/app/                сценарии использования, входы/выходы
internal/cinemareg/domain/             модель (movie, note, watch_link), события, репозитории, сервисы
internal/cinemareg/infra/mysql/        репозитории, запросы, миграции
internal/cinemareg/infra/event/        маппинг доменных событий → proto
internal/cinemareg/infra/metadata/     TMDB-клиент, кэш, rate-limit
internal/cinemareg/infra/handlers/     public (HTTP), internalapi (gRPC), events (inbox)
internal/integration-tests/            testcontainers: MySQL + RabbitMQ + бинарники
config/gateway/routes.yaml             маршрут gateway
docker/mysql/init.sql                  создание БД и пользователя
```

## Конфигурация

Префикс `CINEMAREG_`: стандартные `MYSQL_*`, `AMQP_*` (`AMQP_QUEUE` —
`cinemareg.events`), `RELAY_*`, `HTTP_ADDRESS` (`:8082`), `GRPC_ADDRESS`
(`:8081`), плюс `METADATA_*` (см. выше).

## Команды

```sh
mise run //modules/cinemareg:all
mise run //modules/cinemareg:generate
mise run //modules/cinemareg:test
mise run //modules/cinemareg:integration-tests
mise run //modules/cinemareg:generate-migration "Описание"
```

## Принятые решения

1. **Удаление фильма** — физическое (`DELETE FROM movie`, каскадно заметки и
   ссылки удаляются приложением); событие `MovieRemoved` публикуется в любом
   случае (FR-5). Tombstone не использован — история не требуется в v1.
2. **Список фильмов** возвращает `{items, total}` (а не голый массив) — total
   нужен для пагинации на клиенте (FR-6).
3. **PATCH-семантика**: отсутствующее поле = «не менять»; пустая строка, `0`
   или пустой массив = «очистить» (в OpenAPI `null` и отсутствие поля
   неразличимы для oapi-codegen). Оценка: 1–10 ставит (событие `MovieRated`),
   0 сбрасывает (событие `MovieUpdated`).
4. **Сортировка** `rating` использует `COALESCE(rating, 0)` — фильмы без оценки
   сортируются как 0. Направление по умолчанию: `added_at`/`rating` — `desc`,
   `title` — `asc`.
5. **Заметки и ссылки** удаляются вместе с фильмом в одной транзакции; при
   `isPrimary = true` предыдущая основная ссылка фильма сбрасывается.
6. **События `WatchLinkUpdated`/`NoteUpdated`**: обновление заметки публикует
   `NoteUpdated`; обновление ссылки события не публикует (в спеке определены
   только `WatchLinkAdded`/`WatchLinkRemoved`).
7. **Статистика**: `averageRatingSince` считается по `updated_at` фильма
   (отдельной истории оценок нет — backlog); без параметра `since` поле
   возвращается как `null`.
8. **Метаданные**: реализован провайдер TMDB (v3 API), `externalId` в формате
   `tmdb:<id>`. Список жанров TMDB (genre_ids → названия) захардкожен.
   Провайдер без API-ключа отключается (nil) — фолбэк «только ручной ввод».
   Кэш — в памяти процесса (TTL), rate-limit — скользящее окно; этого достаточно
   для v1 и не добавляет внешних зависимостей.
9. **Enrichment** выполняется до транзакции MySQL: внешние вызовы не удерживают
   соединение/транзакцию (NFR-5). При `externalId` дозаполняются только пустые
   поля, без него — только постер по названию (FR-23).
10. **RBAC**: маршруты защищены `access-interceptor` с `resource:
    module.cinemareg`, `action: access`. Роли/права создаются
    через API модуля `access` (как для других модулей); в `cinemareg` нет
    собственного кода RBAC. Чтение чужого каталога в v1 не реализовано — записи
    всегда адресованы владельцу `X-Account-ID` (FR-19: шаринг открывает доступ
    к модулю через gateway, а не к чужим записям).
11. **Внутренний gRPC** — только `GetMovie` (read-only) для будущих интеграций;
    расширяется по мере необходимости.
12. **Порты**: стандартные `8081` (gRPC), `8082` (HTTP), healthz на `8082` (как
    в других модулях); переопределяются `CINEMAREG_GRPC_PORT`/`CINEMAREG_HTTP_PORT`.

## Отложено (backlog)

- История оценок (сейчас хранится только текущая).
- Встроенный плеер и загрузка постеров через `storage` (v1 — только URL).
- Реакция на `AccountDeleted` (каскадная очистка каталога) — inbox-инфраструктура готова.
- Импорт из Kinopoisk/IMDb/Letterboxd, рекомендательные подсказки из `planned`.
- `message-handler` с бизнес-логикой (сейчас только inbox-дедупликация и лог).
- Постраничный курсор вместо offset, кэш подсказок в Redis.

## Итоговый отчёт (автономная реализация)

**Статус этапов** — все этапы §9 выполнены, полный цикл проверок после каждого:

| Этап | Содержание | Проверки |
|------|-----------|----------|
| M0 | каркас `generate-module`, схема БД (movie/note/watch_link), миграция, healthz, маршрут gateway, конфигурация портов | generate/modules/build/test/lint/integration-tests — зелёные |
| M1 | CRUD фильмов, статусы, фильтры/сортировка/пагинация, события `Movie*` через outbox, unit-тесты домена | зелёные |
| M2 | рейтинг 1–10, заметки, FULLTEXT-поиск (title/description + body заметок), `/stats` | зелёные |
| M3 | CRUD ссылок, primary-ссылка | зелёные |
| M4 | `/movies/suggest`, TMDB-провайдер, кэш, rate-limit, enrichment, фолбэк без ключа | зелёные |
| M5 | RBAC-ресурс `module.cinemareg` в gateway, события для notification, integration-тесты (testcontainers) | зелёные |

**Проверки**: `mise run //modules/cinemareg:generate` / `:modules` / `:build` /
`:test` (unit-тесты домена и app-слоя) / `:lint` (golangci-lint, 0 issues) /
`:integration-tests` (testcontainers: MySQL 8.4 + RabbitMQ 4.1 + бинарники
`service` и `message-handler`, 10 тестов) — все зелёные.

**Локальная среда (`mise run local-up`)** — проверена на этой машине. Полный
`compose up --wait` падает на старте контейнера `appreg` (незакоммиченный WIP
другого автора: конфликт bind-mount `modules/appreg/master`), остальные модули
стартуют. Проверка cinemareg в общей среде (порты MySQL/gateway переопределены,
так как 3306/80 заняты другими проектами):

- сервис и message-handler стартуют, миграции применяются, AMQP-соединение установлено;
- `POST /cinemareg/api/public/v1/movies` через gateway: `auth-interceptor`
  (401 без токена) → `access-interceptor` (403 без права `module.cinemareg` /
  `access`) → 201 после выдачи роли; ответ корректный;
- событие `MovieAdded` ушло через outbox в RabbitMQ и обработано `audit`
  (`event_type: MovieAdded, producer: cinemareg`) и собственным
  `message-handler` (inbox);
- `GET /stats` и `GET /movies/suggest` (пустой список без ключа провайдера)
  отвечают корректно.

Роль для проверки создавалась напрямую в БД локальной среды (аналог действий
администратора через API `access`); после перезапуска среды воспроизводится
через `POST /access/api/public/v1/roles`, `permissions` и `subjects/.../roles`.

**Отложено по внешним причинам**:

- Полный `mise run local-up` блокируется незакоммиченным WIP модуля `appreg`
  (не относится к cinemareg; после исправления appreg環境 поднимается целиком).
- Реальный ключ TMDB недоступен — провайдер работает в режиме фолбэка (FR-24);
  для включения подставьте `CINEMAREG_METADATA_API_KEY` в окружение.
