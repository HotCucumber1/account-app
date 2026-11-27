# Frontend

React-приложение (Vite + TypeScript + react-router-dom), единый SPA для личного кабинета,
админ-консоли auth, account, access и group и продуктовых страниц (кинорегистр). Раздаётся
nginx (`compose.yaml`, сервис `product-frontend`) и открывается через gateway:
`http://localhost/`. Запросы к API идут на тот же origin (`/auth`, `/account`, `/access`,
`/group`, `/appreg`, `/cinemareg`), CORS не нужен.

## Роуты

| Роут      | Страница        | Доступ                        |
|-----------|-----------------|-------------------------------|
| `/login`  | Вход            | все                           |
| `/register` | Регистрация   | все                           |
| `/`       | Профиль         | авторизованные                |
| `/product`| Продукт         | авторизованные с `module.product:access` |
| `/cinemareg` | Кинорегистр (каталог фильмов) | авторизованные с `module.cinemareg:access` |
| `/cinemareg/movies/:movieId` | Карточка фильма | авторизованные с `module.cinemareg:access` |
| `/share`  | Выдать модуль   | только админ (`access:admin`) |
| `/groups` | Группы          | только админ (`access:admin`) |
| `/roles`  | Роли и права    | только админ (`access:admin`) |
| `/users`  | Пользователи    | только админ (`access:admin`) |

Доступ проверяется на gateway (`config/gateway/frontend.yaml`, `config/gateway/product.yaml`):
на роуты навешаны `auth-interceptor` (неавторизованных отправляет на `/login`) и
`access-interceptor` с `resource: access`, `action: admin` для админ-страниц. Токен
дублируется в куке `access_token`, которую фронт выставляет при логине (`src/auth.tsx`):
браузерная навигация по URL не отправляет `Authorization`. На клиенте админ-роуты
дополнительно обёрнуты в `AdminRoute` (`src/AdminRoute.tsx`), право проверяется запросом
списка ролей (`src/admin.tsx`).

## Структура

- `src/api.ts` — HTTP-клиент и типы (auth, account, access, group, appreg, cinemareg).
- `src/auth.tsx` — сессия (токен + аккаунт), провайдер `AuthProvider`.
- `src/admin.tsx` — проверка права `access.admin`, провайдер `AdminProvider`.
- `src/toast.tsx` — всплывающие уведомления.
- `src/cinemareg.ts` — подписи статусов просмотра и типов ссылок кинорегистра.
- `src/components/Layout.tsx` — каркас: сайдбар с навигацией и топбар.
- `src/components/SubjectRoles.tsx` — блок «роли субъекта» (выдача/отзыв), общий для
  страниц «Группы» и «Пользователи».
- `src/pages/` — страницы: профиль, кинорегистр (каталог и карточка фильма), выдача
  модуля, группы, роли и права, пользователи.
- `src/styles.css` — дизайн-система (тёмная тема, glassmorphism).

## Разработка и сборка

- `npm run dev` — dev-сервер Vite на `:5173`, API проксируется на `GATEWAY_URL`
  (по умолчанию `http://localhost:80`).
- `npm run build` — проверка типов (`tsc --noEmit`) и сборка в `dist/`.

`dist/` монтируется в контейнер, поэтому после пересборки достаточно обновить страницу.
