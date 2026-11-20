'use strict';

// Страница «Выдать модуль»: хореография module-share (access + group).
// Доступ только для админов — проверяется интерцепторами gateway (auth + access.admin).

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
        el('a', { href: `/groups?group=${encodeURIComponent(groupId)}` }, 'Открыть группу')));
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
    ? 'Группа создана, но роль пока не выдана. Проверьте позже на странице «Группы».'
    : 'Группа не создана: проверьте ID аккаунтов и уникальность названия. Изменения откатились.'));
}

$('#share-form').addEventListener('submit', action((event) => shareModule(event.target)));

initLogout();
loadWhoami().catch((error) => showToast(errorMessage(error), true));
refreshAccessData().catch((error) => showToast(errorMessage(error), true));
