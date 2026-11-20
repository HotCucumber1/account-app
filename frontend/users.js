'use strict';

// Страница «Пользователи»: роли произвольного аккаунта.
// Доступ только для админов — проверяется интерцепторами gateway (auth + access.admin).

$('#user-form').addEventListener('submit', action(async (event) => {
  const accountId = formData(event.target).accountId.trim();
  $('#user-roles').replaceChildren(await subjectRoles('user', accountId));
}));

initLogout();
loadWhoami().catch((error) => showToast(errorMessage(error), true));
