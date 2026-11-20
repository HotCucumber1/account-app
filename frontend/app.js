'use strict';

// Все запросы идут через API Gateway того же origin: /auth, /account, /access, /group.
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
  isAdmin: false,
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
    render();
  }
  if (!response.ok) throw new ApiError(response.status, data);
  return data;
}

// ---------- Сессия ----------

function loadSession() {
  try {
    return JSON.parse(localStorage.getItem('session'));
  } catch {
    return null;
  }
}

function saveSession(tokens) {
  state.session = { accessToken: tokens.accessToken, accountID: tokens.accountID };
  try {
    localStorage.setItem('session', JSON.stringify(state.session));
  } catch {
    // Без localStorage сессия живёт до перезагрузки страницы.
  }
}

function clearSession() {
  state.session = null;
  state.isAdmin = false;
  try {
    localStorage.removeItem('session');
  } catch {
    // ignore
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

// ---------- Рендер ----------

function render() {
  const loggedIn = Boolean(state.session);
  $('#auth').hidden = loggedIn;
  $('#app').hidden = !loggedIn;
  $('#logout').hidden = !loggedIn;
  if (loggedIn) return;
  // Сброс данных прошлой сессии, чтобы следующий пользователь их не увидел.
  $('#whoami').textContent = '';
  $('#admin-note').textContent = '';
  $$('[data-admin]').forEach((tab) => { tab.hidden = true; });
  $('#group-details').hidden = true;
  $('#user-roles').replaceChildren();
  $('#share-result').replaceChildren();
  switchTab('profile');
}

async function start() {
  render();
  if (!state.session) return;
  await loadProfile();
  await detectAdmin();
}

async function loadProfile() {
  const me = await api('GET', `${API.account}/me`);
  $('#whoami').textContent = `${me.name} · ${me.email}`;
  $('#me-id').textContent = me.id;
  $('#me-email').textContent = me.email;
  $('#me-created').textContent = formatDate(me.createdAt);
  $('#me-name').value = me.name;
}

// Админ-вкладки видны, только если access-интерсептор пропускает запросы к access.
async function detectAdmin() {
  try {
    await refreshRoles();
    state.isAdmin = true;
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 403) throw error;
    state.isAdmin = false;
  }
  $$('[data-admin]').forEach((tab) => { tab.hidden = !state.isAdmin; });
  $('#admin-note').textContent = state.isAdmin
    ? 'У вас есть право access.admin: доступны вкладки администрирования.'
    : 'Администрирование недоступно. Чтобы выдать вам доступ, передайте администратору ID аккаунта.';
}

function switchTab(name) {
  $$('#app-tabs button').forEach((tab) => tab.classList.toggle('active', tab.dataset.tab === name));
  $$('[data-panel]').forEach((panel) => { panel.hidden = panel.dataset.panel !== name; });
  const loaders = {
    groups: loadGroups,
    roles: refreshRoles,
    share: refreshRoles,
  };
  if (loaders[name]) loaders[name]().catch((error) => showToast(errorMessage(error), true));
}

// ---------- Роли и права ----------

async function refreshRoles() {
  const [roles, permissions] = await Promise.all([
    api('GET', `${API.access}/roles`),
    api('GET', `${API.access}/permissions`),
  ]);
  state.roles = roles;
  state.permissions = permissions;
  renderRoleSelects();
  renderPermissions();
  renderRoles();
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

function renderPermissions() {
  $('#permissions-list').replaceChildren(
    ...state.permissions.map((permission) => el('span', { class: 'chip' }, permissionLabel(permission))),
  );
}

function renderRoles() {
  $('#roles-list').replaceChildren(...state.roles.map((role) => {
    const attached = new Set(role.permissions.map((permission) => permission.id));
    const select = el('select', {},
      el('option', { value: '' }, '+ право'),
      ...state.permissions
        .filter((permission) => !attached.has(permission.id))
        .map((permission) => el('option', { value: permission.id }, permissionLabel(permission))));
    select.addEventListener('change', action(async () => {
      if (!select.value) return;
      await api('PUT', `${API.access}/roles/${role.id}/permissions/${select.value}`);
      await refreshRoles();
    }));
    return el('div', { class: 'role' },
      el('div', { class: 'role-head' },
        el('strong', {}, role.name),
        role.description ? el('span', { class: 'muted' }, ` - ${role.description}`) : null,
        el('code', { class: 'muted small' }, role.id)),
      el('div', { class: 'chips' },
        ...role.permissions.map((permission) => el('span', { class: 'chip' },
          permissionLabel(permission),
          el('button', {
            class: 'chip-remove',
            title: 'Отвязать право',
            onclick: action(async () => {
              await api('DELETE', `${API.access}/roles/${role.id}/permissions/${permission.id}`);
              await refreshRoles();
            }),
          }, '×'))),
        select));
  }));
}

// Блок «роли субъекта» с выдачей и отзывом; используется для групп и пользователей.
async function subjectRoles(subjectType, subjectId) {
  const container = el('div', { class: 'subject-roles' });
  const base = `${API.access}/subjects/${subjectType}/${subjectId}/roles`;
  const reload = async () => {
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

// ---------- Группы ----------

async function loadGroups() {
  const groups = await api('GET', API.groups);
  $('#groups-list').replaceChildren(...groups.map((group) => el('tr', {
    class: 'clickable',
    onclick: () => showGroup(group.id).catch((error) => showToast(errorMessage(error), true)),
  }, el('td', {}, group.name), el('td', {}, el('code', {}, group.id)), el('td', {}, formatDate(group.createdAt)))));
  if (!groups.length) {
    $('#groups-list').replaceChildren(el('tr', {}, el('td', { colspan: '3', class: 'muted' }, 'Групп пока нет')));
  }
}

async function showGroup(groupId) {
  if (!state.roles.length) await refreshRoles();
  const group = await api('GET', `${API.groups}/${groupId}`);
  const details = $('#group-details');
  const memberInput = el('input', { name: 'accountId', required: '', placeholder: 'ID аккаунта' });
  details.replaceChildren(
    el('div', { class: 'role-head' },
      el('h2', {}, group.name),
      el('button', {
        class: 'danger',
        onclick: action(async () => {
          if (!confirm(`Удалить группу «${group.name}»? Её роли будут сняты.`)) return;
          await api('DELETE', `${API.groups}/${group.id}`);
          details.hidden = true;
          showToast('Группа удалена');
          await loadGroups();
        }),
      }, 'Удалить группу')),
    el('p', {}, el('code', { class: 'muted' }, group.id)),
    el('h3', {}, 'Участники'),
    group.memberIds.length
      ? el('ul', { class: 'members' }, ...group.memberIds.map((memberId) => el('li', {},
        el('code', {}, memberId),
        el('button', {
          class: 'ghost small',
          onclick: action(async () => {
            await api('DELETE', `${API.groups}/${group.id}/members/${memberId}`);
            await showGroup(group.id);
          }),
        }, 'Исключить'))))
      : el('p', { class: 'muted' }, 'Участников нет'),
    el('form', {
      class: 'row',
      onsubmit: action(async () => {
        await api('POST', `${API.groups}/${group.id}/members`, { accountId: memberInput.value.trim() });
        showToast('Участник добавлен');
        await showGroup(group.id);
      }),
    }, memberInput, el('button', { type: 'submit' }, 'Добавить участника')),
    await subjectRoles('group', group.id),
  );
  details.hidden = false;
}

// ---------- Выдача модуля группе (хореография) ----------

async function shareModule(form) {
  const data = formData(form);
  const accountIds = data.accountIds.split(/[\s,]+/).map((id) => id.trim()).filter(Boolean);
  const result = $('#share-result');
  const { groupId } = await api('POST', `${API.access}/module-shares`, {
    groupName: data.groupName,
    accountIds,
    roleId: data.roleId,
  });
  result.replaceChildren(el('p', { class: 'pending' }, 'Запрос принят, ждём событий от group и access…'));

  // Результат хореографии виден по состоянию сервисов: роль у группы или отсутствие группы.
  for (let attempt = 0; attempt < 20; attempt += 1) {
    await sleep(1000);
    let roles = [];
    try {
      roles = await api('GET', `${API.access}/subjects/group/${groupId}/roles`);
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 404) throw error;
    }
    if (roles.some((role) => role.id === data.roleId)) {
      result.replaceChildren(el('p', { class: 'success' }, 'Готово: группа создана, роль выдана. ',
        el('a', { href: '#', onclick: (event) => { event.preventDefault(); switchTab('groups'); showGroup(groupId); } }, 'Открыть группу')));
      form.reset();
      return;
    }
  }
  let exists = true;
  try {
    await api('GET', `${API.groups}/${groupId}`);
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 404) throw error;
    exists = false;
  }
  result.replaceChildren(el('p', { class: 'error-text' }, exists
    ? 'Группа создана, но роль пока не выдана. Проверьте позже на вкладке «Группы».'
    : 'Группа не создана: проверьте ID аккаунтов и уникальность названия. Изменения откатились.'));
}

// ---------- Обработчики ----------

function bind() {
  $$('[data-auth-tab]').forEach((tab) => tab.addEventListener('click', () => {
    $$('[data-auth-tab]').forEach((other) => other.classList.toggle('active', other === tab));
    $('#login-form').hidden = tab.dataset.authTab !== 'login';
    $('#register-form').hidden = tab.dataset.authTab !== 'register';
  }));

  $('#login-form').addEventListener('submit', action(async (event) => {
    const tokens = await api('POST', `${API.auth}/login`, formData(event.target));
    saveSession(tokens);
    event.target.reset();
    await start();
  }));

  $('#register-form').addEventListener('submit', action(async (event) => {
    const data = formData(event.target);
    await api('POST', `${API.auth}/register`, data);
    const tokens = await api('POST', `${API.auth}/login`, { email: data.email, password: data.password });
    saveSession(tokens);
    event.target.reset();
    showToast('Аккаунт создан');
    await start();
  }));

  $('#logout').addEventListener('click', action(async () => {
    try {
      await api('POST', `${API.auth}/logout`);
    } finally {
      clearSession();
      render();
    }
  }));

  $$('#app-tabs button').forEach((tab) => tab.addEventListener('click', () => switchTab(tab.dataset.tab)));

  $('#copy-id').addEventListener('click', action(async () => {
    await navigator.clipboard.writeText($('#me-id').textContent);
    showToast('ID скопирован');
  }));

  $('#rename-form').addEventListener('submit', action(async (event) => {
    await api('PATCH', `${API.account}/me`, formData(event.target));
    showToast('Имя сохранено');
    await loadProfile();
  }));

  $('#password-form').addEventListener('submit', action(async (event) => {
    await api('POST', `${API.auth}/password/change`, formData(event.target));
    event.target.reset();
    showToast('Пароль изменён, остальные сессии закрыты');
  }));

  $('#group-form').addEventListener('submit', action(async (event) => {
    const group = await api('POST', API.groups, formData(event.target));
    event.target.reset();
    await loadGroups();
    await showGroup(group.id);
  }));

  $('#permission-form').addEventListener('submit', action(async (event) => {
    await api('POST', `${API.access}/permissions`, formData(event.target));
    event.target.reset();
    await refreshRoles();
  }));

  $('#role-form').addEventListener('submit', action(async (event) => {
    await api('POST', `${API.access}/roles`, formData(event.target));
    event.target.reset();
    await refreshRoles();
  }));

  $('#user-form').addEventListener('submit', action(async (event) => {
    const accountId = formData(event.target).accountId.trim();
    $('#user-roles').replaceChildren(await subjectRoles('user', accountId));
  }));

  $('#share-form').addEventListener('submit', action((event) => shareModule(event.target)));
}

bind();
start().catch((error) => showToast(errorMessage(error), true));
