'use strict';

// Общий код страниц консоли. Все запросы идут через API Gateway того же origin:
// /auth, /account, /access, /group.

const API = {
  auth: '/auth/api/public/v1/auth',
  account: '/account/api/public/v1/accounts',
  access: '/access/api/public/v1',
  groups: '/group/api/public/v1/groups',
};

const state = {
  session: loadSession(),
  roles: [],
  permissions: [],
};

class ApiError extends Error {
  constructor(status, body) {
    super((body && body.message) || `HTTP ${status}`);
    this.status = status;
  }
}

// ---------- HTTP ----------

async function api(method, path, body) {
  const headers = {};
  if (state.session) headers.Authorization = `Bearer ${state.session.accessToken}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const response = await fetch(path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { message: text.trim() };
  }
  if (response.status === 401 && state.session) {
    clearSession();
    showToast('Сессия истекла, войдите снова', true);
    window.location.href = '/';
    return new Promise(() => {});
  }
  if (!response.ok) throw new ApiError(response.status, data);
  return data;
}

// ---------- Сессия ----------

// Токен дублируется в куке: браузерная навигация по URL не отправляет
// Authorization, а gateway проверяет куку access_token интерцептором auth.
function saveSession(tokens) {
  state.session = { accessToken: tokens.accessToken, accountID: tokens.accountID };
  try {
    localStorage.setItem('session', JSON.stringify(state.session));
  } catch {
    // Без localStorage сессия живёт до перезагрузки страницы.
  }
  document.cookie = `access_token=${encodeURIComponent(tokens.accessToken)}; path=/; SameSite=Lax`;
}

function clearSession() {
  state.session = null;
  try {
    localStorage.removeItem('session');
  } catch {
    // ignore
  }
  document.cookie = 'access_token=; path=/; Max-Age=0';
}

function loadSession() {
  try {
    return JSON.parse(localStorage.getItem('session'));
  } catch {
    return null;
  }
}

// ---------- DOM-хелперы ----------

const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];

function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs)) {
    if (key.startsWith('on')) node.addEventListener(key.slice(2), value);
    else if (key === 'class') node.className = value;
    else node.setAttribute(key, value);
  }
  for (const child of children.flat()) {
    if (child !== null && child !== undefined) node.append(child);
  }
  return node;
}

function formData(form) {
  return Object.fromEntries(new FormData(form).entries());
}

function formatDate(value) {
  return value ? new Date(value).toLocaleString('ru-RU') : '';
}

let toastTimer;
function showToast(message, isError = false) {
  const toast = $('#toast');
  toast.textContent = message;
  toast.className = isError ? 'toast error' : 'toast';
  toast.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { toast.hidden = true; }, 4000);
}

// Оборачивает обработчик: ошибки показываются тостом, кнопка блокируется на время запроса.
function action(handler) {
  return async (event) => {
    event.preventDefault();
    const button = event.submitter || (event.currentTarget instanceof HTMLButtonElement ? event.currentTarget : null);
    if (button) button.disabled = true;
    try {
      await handler(event);
    } catch (error) {
      showToast(errorMessage(error), true);
    } finally {
      if (button) button.disabled = false;
    }
  };
}

function errorMessage(error) {
  if (!(error instanceof ApiError)) return error.message;
  switch (error.status) {
    case 403: return 'Недостаточно прав';
    case 404: return `Не найдено: ${error.message}`;
    case 409: return `Конфликт: ${error.message}`;
    default: return error.message;
  }
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

// ---------- Хедер ----------

async function loadWhoami() {
  const me = await api('GET', `${API.account}/me`);
  $('#whoami').textContent = `${me.name} · ${me.email}`;
  return me;
}

function initLogout() {
  $('#logout').addEventListener('click', action(async () => {
    try {
      await api('POST', `${API.auth}/logout`);
    } finally {
      clearSession();
      window.location.href = '/';
    }
  }));
}

// ---------- Роли и права (общие данные и компоненты) ----------

async function refreshAccessData() {
  const [roles, permissions] = await Promise.all([
    api('GET', `${API.access}/roles`),
    api('GET', `${API.access}/permissions`),
  ]);
  state.roles = roles;
  state.permissions = permissions;
  renderRoleSelects();
}

function permissionLabel(permission) {
  return `${permission.resource}:${permission.action}`;
}

function roleOptions(placeholder) {
  return [
    el('option', { value: '' }, placeholder),
    ...state.roles.map((role) => el('option', { value: role.id }, role.name)),
  ];
}

function renderRoleSelects() {
  $$('select[data-roles]').forEach((select) => {
    const selected = select.value;
    select.replaceChildren(...roleOptions('- выберите роль -'));
    select.value = selected;
  });
}

// Блок «роли субъекта» с выдачей и отзывом; используется для групп и пользователей.
async function subjectRoles(subjectType, subjectId) {
  const container = el('div', { class: 'subject-roles' });
  const base = `${API.access}/subjects/${subjectType}/${subjectId}/roles`;
  const reload = async () => {
    if (!state.roles.length) await refreshAccessData();
    const roles = await api('GET', base);
    const select = el('select', {}, ...roleOptions('- роль -'));
    container.replaceChildren(
      el('h3', {}, 'Роли'),
      roles.length
        ? el('div', { class: 'chips' }, ...roles.map((role) => el('span', { class: 'chip' }, role.name,
          el('button', {
            class: 'chip-remove',
            title: 'Отозвать роль',
            onclick: action(async () => {
              await api('DELETE', `${base}/${role.id}`);
              await reload();
            }),
          }, '×'))))
        : el('p', { class: 'muted' }, 'Ролей нет'),
      el('form', {
        class: 'row',
        onsubmit: action(async () => {
          if (!select.value) return;
          await api('PUT', `${base}/${select.value}`);
          showToast('Роль выдана');
          await reload();
        }),
      }, select, el('button', { type: 'submit' }, 'Выдать роль')),
    );
  };
  await reload();
  return container;
}
