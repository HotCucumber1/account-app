import {FormEvent, useState} from 'react'
import {api} from '../api'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

export function CabinetPage() {
    const {token, account, setAccount, handleError} = useAuth()
    const {toast} = useToast()
    const [editing, setEditing] = useState(false)
    const [name, setName] = useState(account?.name ?? '')
    const [error, setError] = useState<string | null>(null)
    const [saved, setSaved] = useState(false)
    const [pending, setPending] = useState(false)

    const [oldPassword, setOldPassword] = useState('')
    const [newPassword, setNewPassword] = useState('')
    const [passwordPending, setPasswordPending] = useState(false)
    const [passwordError, setPasswordError] = useState<string | null>(null)

    if (!account || !token) {
        return null
    }

    function startEditing() {
        setName(account!.name)
        setError(null)
        setSaved(false)
        setEditing(true)
    }

    async function save(event: FormEvent) {
        event.preventDefault()
        setPending(true)
        setError(null)
        try {
            const updated = await api.updateMe(token!, name)
            setAccount(updated)
            setEditing(false)
            setSaved(true)
            toast('Имя сохранено')
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        } finally {
            setPending(false)
        }
    }

    async function changePassword(event: FormEvent) {
        event.preventDefault()
        setPasswordPending(true)
        setPasswordError(null)
        try {
            await api.changePassword(token!, oldPassword, newPassword)
            setOldPassword('')
            setNewPassword('')
            toast('Пароль изменён, остальные сессии закрыты')
        } catch (e) {
            handleError(e)
            setPasswordError(errorMessage(e))
        } finally {
            setPasswordPending(false)
        }
    }

    async function copyId() {
        try {
            await navigator.clipboard.writeText(account!.id)
            toast('ID скопирован')
        } catch {
            toast('Не удалось скопировать ID', 'error')
        }
    }

    return (
        <>
            <header className="page-head">
                <h1>Профиль</h1>
                {/* Полная загрузка: право на /product проверяет gateway, а не фронтенд. */}
                <a className="btn secondary" href="/product">
                    Перейти в продукт
                </a>
            </header>

            <section className="card">
                <h2>Аккаунт</h2>
                {editing ? (
                    <form onSubmit={save} className="stack">
                        <label>
                            Имя
                            <input
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                required
                                maxLength={255}
                                autoFocus
                            />
                        </label>
                        {error && <p className="error">{error}</p>}
                        <div className="row">
                            <button type="submit" className="btn" disabled={pending}>
                                Сохранить
                            </button>
                            <button
                                type="button"
                                className="btn ghost"
                                onClick={() => setEditing(false)}
                                disabled={pending}
                            >
                                Отмена
                            </button>
                        </div>
                    </form>
                ) : (
                    <>
                        <dl className="props">
                            <dt>ID аккаунта</dt>
                            <dd>
                                <code>{account.id}</code>
                                <button type="button" className="btn ghost small" onClick={() => void copyId()}>
                                    Копировать
                                </button>
                            </dd>
                            <dt>Имя</dt>
                            <dd>{account.name}</dd>
                            <dt>Email</dt>
                            <dd>{account.email}</dd>
                            <dt>Зарегистрирован</dt>
                            <dd>{new Date(account.createdAt).toLocaleString('ru-RU')}</dd>
                        </dl>
                        {saved && <p className="success">Данные сохранены.</p>}
                        <div className="row">
                            <button className="btn" onClick={startEditing}>
                                Редактировать
                            </button>
                        </div>
                    </>
                )}
            </section>

            <section className="card">
                <h2>Смена пароля</h2>
                <form onSubmit={changePassword} className="stack">
                    <div className="grid-two">
                        <label>
                            Текущий пароль
                            <input
                                type="password"
                                value={oldPassword}
                                onChange={(e) => setOldPassword(e.target.value)}
                                required
                                autoComplete="current-password"
                            />
                        </label>
                        <label>
                            Новый пароль
                            <input
                                type="password"
                                value={newPassword}
                                onChange={(e) => setNewPassword(e.target.value)}
                                required
                                autoComplete="new-password"
                            />
                        </label>
                    </div>
                    {passwordError && <p className="error">{passwordError}</p>}
                    <div className="row">
                        <button type="submit" className="btn" disabled={passwordPending}>
                            Сменить пароль
                        </button>
                    </div>
                </form>
            </section>
        </>
    )
}
