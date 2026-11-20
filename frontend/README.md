# Frontend

Консоль без сборки (HTML + JS + CSS) для auth, account, access и group. Раздаётся nginx
(`compose.yaml`, сервис `frontend`) и открывается через gateway: `http://localhost/`.
Запросы к API идут на тот же origin (`/auth`, `/account`, `/access`, `/group`), CORS не нужен.

- Профиль: ID аккаунта, смена имени и пароля.
- Для пользователей с правом `access.admin` (например `ACCESS_SEED_ADMIN_ACCOUNT_ID`):
  выдача модуля новой группе, группы и участники, роли и права, роли пользователей.

Файлы монтируются в контейнер, поэтому после правок достаточно обновить страницу.
