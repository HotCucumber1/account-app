'use strict';

// Страница «Группы»: список групп, участники, роли группы.
// Доступ только для админов — проверяется интерцепторами gateway (auth + access.admin).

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

$('#group-form').addEventListener('submit', action(async (event) => {
  const group = await api('POST', API.groups, formData(event.target));
  event.target.reset();
  await loadGroups();
  await showGroup(group.id);
}));

initLogout();
loadWhoami().catch((error) => showToast(errorMessage(error), true));
loadGroups().catch((error) => showToast(errorMessage(error), true));

// Страница открывается с конкретной группой: /groups?group=<id> (ссылка со страницы «Выдать модуль»).
const requestedGroup = new URLSearchParams(window.location.search).get('group');
if (requestedGroup) {
  showGroup(requestedGroup).catch((error) => showToast(errorMessage(error), true));
}
