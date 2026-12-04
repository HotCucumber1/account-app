# Access service

RBAC платформы: роли, права, назначения ролей пользователям и группам, решение
`CheckAccess` и access-интерсептор Gateway.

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

## Роли группы и участников

Роль выдаётся группе напрямую: `PUT /api/public/v1/subjects/group/{groupID}/roles/{roleID}`
(страница «Группы» в консоли). Участники получают роли группы автоматически
в обоих направлениях:

```text
выдача роли группе       → access: assignment + sources всем существующим участникам
                           (состав запрашивается у group по внутреннему gRPC)
group: MemberAdded       → access: проверка аккаунта, sources по ролям группы → MemberRolesGranted
group: MemberRemoved     → access: снять sources участника → MemberRolesRevoked
group: GroupDeleted      → access: RevokeAll — снять все роли группы и её sources
```

- Порядок не важен: участники, вступившие до выдачи роли, получают её проекцией
  при `GrantRole`; вступившие после — проекцией при `MemberAdded`.
- Права участника = прямые назначения ∪ роли его групп; прямой грант переживает
  выход из группы, роль снимается, когда участник покидает все группы с этой ролью.
- Удаление группы снимает её роли вместе с производными выдачами участникам.

### Сага-компенсация

Если аккаунт участника не существует (удалён между добавлением в группу и
проекцией), access публикует `MemberRolesGrantFailed` — `group` компенсирует,
исключая участника из группы (`MemberRemoved`), и состав снова согласован с
выданными ролями. Технические ошибки компенсации не запускают: сообщение
повторно доставляется через inbox. События `MemberRolesGranted` /
`MemberRolesRevoked` / `MemberRolesGrantFailed` попадают в `audit`.

## API

- HTTP (`/api/public/v1`): `roles`, `roles/{id}/permissions/{permissionID}`, `permissions`,
  `subjects/{user|group}/{id}/roles[/{roleID}]`. Через Gateway доступны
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
- События: `RoleGranted`, `RoleRevoked`, `MemberRolesGranted`, `MemberRolesRevoked`,
  `MemberRolesGrantFailed`.

## Конфигурация

Префикс `ACCESS_`, плюс к стандартным `MYSQL_*`, `AMQP_*`, `RELAY_*`, `HTTP_*`, `GRPC_*`:

| Переменная | По умолчанию |
|------------|--------------|
| `ACCESS_ACCOUNT_GRPC_ADDRESS` | `account-service:8081` |
| `ACCESS_ACCOUNT_TIMEOUT` | `5s` |
| `ACCESS_GROUP_GRPC_ADDRESS` | `group-service:8081` |
| `ACCESS_GROUP_TIMEOUT` | `5s` |
| `ACCESS_SEED_ADMIN_ACCOUNT_ID` | пусто — администратор не назначается |
| `ACCESS_AMQP_QUEUE` | `access.group-events` |

## Проверка

```sh
mise run //modules/access:test
mise run //modules/access:integration-tests   # поднимает account, group и access
```
