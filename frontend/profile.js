'use strict';

// Страница профиля (доступна всем): вход, регистрация, смена имени и пароля.
// Админ-ссылки показываются только при наличии права access.admin.

function render() {
  const loggedIn = Boolean(state.session);
  $('#auth').hidden = loggedIn;
  $('#app').hidden = !loggedIn;
  $('#logout').hidden = !loggedIn;
  if (loggedIn) return;
  // Сброс данных прошлой сессии, чтобы следующий пользователь их не увидел.
  $('#whoami').textContent = '';
  $('#admin-note').textContent = '';
  $$('[data-admin]').forEach((link) => { link.hidden = true; });
}

async function loadProfile() {
  const me = await loadWhoami();
  $('#me-id').textContent = me.id;
  $('#me-email').textContent = me.email;
  $('#me-created').textContent = formatDate(me.createdAt);
  $('#me-name').value = me.name;
}

// Админ-ссылки видны, только если access-интерсептор пропускает запросы к access.
async function detectAdmin() {
  let isAdmin = false;
  try {
    await api('GET', `${API.access}/roles`);
    isAdmin = true;
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 403) throw error;
  }
  $$('[data-admin]').forEach((link) => { link.hidden = !isAdmin; });
  $('#admin-note').textContent = isAdmin
    ? 'У вас есть право access.admin: доступны разделы администрирования.'
    : 'Администрирование недоступно. Чтобы выдать вам доступ, передайте администратору ID аккаунта.';
}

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
    render();
    initLogout();
    await loadProfile();
    await detectAdmin();
  }));

  $('#register-form').addEventListener('submit', action(async (event) => {
    const data = formData(event.target);
    await api('POST', `${API.auth}/register`, data);
    const tokens = await api('POST', `${API.auth}/login`, { email: data.email, password: data.password });
    saveSession(tokens);
    event.target.reset();
    showToast('Аккаунт создан');
    render();
    initLogout();
    await loadProfile();
    await detectAdmin();
  }));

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
}

bind();
render();
if (state.session) {
  initLogout();
  loadProfile()
    .then(detectAdmin)
    .catch((error) => showToast(errorMessage(error), true));
}
