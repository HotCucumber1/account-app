# Group service

Группы пользователей как субъекты назначения ролей в `access`. Без владельцев и
иерархии: составом управляет только платформенный RBAC (`access.admin` на Gateway).

## Модель

- `Group{id, name}` (имя уникально), `Membership{group_id, account_id}`.
- Аккаунты проверяются через `accountInternalAPI.GetAccountInfo`; добавление нескольких
  участников атомарно — либо все, либо никто.

## API

- HTTP (`/api/public/v1/groups`): список, создание, просмотр с участниками, удаление,
  `POST /groups/{id}/members`, `DELETE /groups/{id}/members/{accountID}`.
- gRPC `groupInternalAPI.GroupService`: `GetAccountGroups`, `GetGroupMembers`
  (`NotFound`, если группы нет), `CheckMembership`.
- События: `GroupCreated`, `GroupDeleted`, `MemberAdded`, `MemberRemoved`.
  Их слушает `access`: при вступлении в группу участник автоматически получает
  её роли, при выходе — теряет; при удалении группы её роли снимаются.

## Компенсация (сага с access)

`message-handler` слушает событие `access.MemberRolesGrantFailed` (очередь
`group.access-events`): если access не смог выдать участнику роли группы
(например, аккаунт удалён), group компенсирует — исключает участника из группы
и публикует `MemberRemoved`. Реакция идемпотентна: участника нет или группа
удалена — событие подтверждается без действий.

## Конфигурация

Префикс `GROUP_`: `ACCOUNT_GRPC_ADDRESS` (`account-service:8081`), `ACCOUNT_TIMEOUT`
(`5s`), `AMQP_QUEUE` (`group.access-events`) плюс стандартные `MYSQL_*`, `AMQP_*`,
`RELAY_*`, `HTTP_*`, `GRPC_*`.

## Проверка

```sh
mise run //modules/group:test
mise run //modules/group:integration-tests   # поднимает account и group
```
