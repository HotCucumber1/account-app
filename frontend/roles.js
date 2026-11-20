'use strict';

// Страница «Роли и права»: создание прав и ролей, привязка прав к ролям.
// Доступ только для админов — проверяется интерцепторами gateway (auth + access.admin).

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

async function refreshRoles() {
  await refreshAccessData();
  renderPermissions();
  renderRoles();
}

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

initLogout();
loadWhoami().catch((error) => showToast(errorMessage(error), true));
refreshRoles().catch((error) => showToast(errorMessage(error), true));
