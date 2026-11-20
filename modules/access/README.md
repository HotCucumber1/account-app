# Access service

RBAC платформы: роли, права, назначения ролей пользователям и группам, решение
`CheckAccess` и access-интерсептор Gateway. Вместе с `group` участвует в
хореографии «выдать модуль новой группе пользователей» (`module-share`).

## Модель

- `Role{id, name, description}`, `Permission{id, resource, action}`, связь роль↔право.
- `Assignment{subject_type: user|group, subject_id, role_id}`.
- Конвенция ресурсов: `module.<name>` + action `access` — доступ к модулю через Gateway;
  `access` + `admin` — управление ролями и группами. Action `*` разрешает любое действие.
- Миграция создаёт роль `platform.admin` (`00000000-0000-7000-8000-000000000001`) с правом
  `access.*` (`00000000-0000-7000-8000-000000000002`). Аккаунт из
  `ACCESS_SEED_ADMIN_ACCOUNT_ID` получает эту роль при каждом старте `service` (идемпотентно).

`CheckAccess(account, resource, action)` = прямые назначения пользователю ∪ назначения
его группам. Группы запрашиваются у модуля `group` (`GetAccountGroups`) синхронно, без
кэша и только если прямых прав нет.

## Шаринг модуля группе (хореография через события)

`POST /api/public/v1/module-shares {groupName, accountIds, roleId}` → `202 {groupId}`.
Центрального координатора нет: access и group реагируют на события друг друга
(outbox → RabbitMQ → inbox).

```text
access:  проверить роль              → ModuleShareRequested{groupId, name, accountIds, roleId}
group:   группа + участники (1 tx)   → ModuleShareGroupCreated | ModuleShareGroupFailed
access:  GrantRole(group, role)      → RoleGranted | ModuleShareFailed
group:   на ModuleShareFailed удалить группу (компенсация) → GroupDeleted
access:  на GroupDeleted снять все роли группы             → RoleRevoked
```

- Неизвестный аккаунт или занятое имя → `ModuleShareGroupFailed`; группа не создаётся
  (создание и участники — одна транзакция), компенсировать нечего.
- Роль исчезла до выдачи → `ModuleShareFailed` → group удаляет группу.
- Удаление группы любым способом снимает её роли в access.
- ID группы генерирует access, реакции идемпотентны (повторная доставка безопасна).

access слушает `group.ModuleShareGroupCreated`, `group.GroupDeleted` (очередь
`access.group-events`).

## API

- HTTP (`/api/public/v1`): `roles`, `roles/{id}/permissions/{permissionID}`, `permissions`,
  `subjects/{user|group}/{id}/roles[/{roleID}]`, `module-shares`. Через Gateway доступны
  только с правом `access.admin`.
- gRPC `accessInternalAPI.AccessService`: `CheckAccess`, `GrantRole`, `RevokeRole`,
  `ListRoles`, `ListSubjectRoles`.
- gRPC `interceptorgrpc.Interceptor` — access-интерсептор (`config/gateway/interceptor.yaml`).
  Ставится после `auth-interceptor`, требуемое право задаётся параметрами маршрута:

```yaml
interceptors:
  - id: auth-interceptor
  - id: access-interceptor
    parameters:
      resource: module.billing
      action: access
```

  Нет `X-Account-ID` → 401, нет права → 403, иначе запрос идёт дальше.
- События: `RoleGranted`, `RoleRevoked`, `ModuleShareRequested`, `ModuleShareFailed`.

## Конфигурация

Префикс `ACCESS_`, плюс к стандартным `MYSQL_*`, `AMQP_*`, `RELAY_*`, `HTTP_*`, `GRPC_*`:

| Переменная | По умолчанию |
|------------|--------------|
| `ACCESS_GROUP_GRPC_ADDRESS` | `group-service:8081` |
| `ACCESS_GROUP_TIMEOUT` | `5s` |
| `ACCESS_SEED_ADMIN_ACCOUNT_ID` | пусто — администратор не назначается |
| `ACCESS_AMQP_QUEUE` | `access.group-events` |

## Проверка

```sh
mise run //modules/access:test
mise run //modules/access:integration-tests   # поднимает account, group и access
```
