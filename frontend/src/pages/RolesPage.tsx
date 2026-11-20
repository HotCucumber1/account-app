import {FormEvent, useCallback, useEffect, useState} from 'react'
import {api, Permission, Role} from '../api'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

function permissionLabel(permission: Permission): string {
    return `${permission.resource}:${permission.action}`
}

// Роли и права: создание прав и ролей, привязка прав к ролям.
export function RolesPage() {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [roles, setRoles] = useState<Role[]>([])
    const [permissions, setPermissions] = useState<Permission[]>([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)

    const [resource, setResource] = useState('')
    const [action, setAction] = useState('')
    const [roleName, setRoleName] = useState('')
    const [roleDescription, setRoleDescription] = useState('')
    const [pending, setPending] = useState(false)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            const [roleList, permissionList] = await Promise.all([
                api.listRoles(token),
                api.listPermissions(token),
            ])
            setRoles(roleList)
            setPermissions(permissionList)
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        } finally {
            setLoading(false)
        }
    }, [token])

    useEffect(() => {
        void reload()
    }, [reload])

    async function createPermission(event: FormEvent) {
        event.preventDefault()
        if (!token) return
        setPending(true)
        try {
            await api.createPermission(token, resource.trim(), action.trim())
            setResource('')
            setAction('')
            toast('Право создано')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setPending(false)
        }
    }

    async function createRole(event: FormEvent) {
        event.preventDefault()
        if (!token) return
        setPending(true)
        try {
            await api.createRole(token, roleName.trim(), roleDescription.trim())
            setRoleName('')
            setRoleDescription('')
            toast('Роль создана')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setPending(false)
        }
    }

    async function attach(roleId: string, permissionId: string) {
        if (!token || !permissionId) return
        try {
            await api.attachPermission(token, roleId, permissionId)
            toast('Право привязано')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function detach(roleId: string, permissionId: string) {
        if (!token) return
        try {
            await api.detachPermission(token, roleId, permissionId)
            toast('Право отвязано')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    return (
        <>
            <header className="page-head">
                <h1>Роли и права</h1>
            </header>

            <section className="card">
                <h2>Права</h2>
                <p className="muted small">
                    Конвенция: <code>module.&lt;имя&gt;</code> + <code>access</code> — доступ к модулю,{' '}
                    <code>access</code> + <code>admin</code> — администрирование. Action <code>*</code> — любое
                    действие.
                </p>
                <form className="inline-form" onSubmit={createPermission}>
                    <label className="grow">
                        Ресурс
                        <input
                            value={resource}
                            onChange={(e) => setResource(e.target.value)}
                            required
                            placeholder="module.billing"
                            spellCheck={false}
                        />
                    </label>
                    <label>
                        Действие
                        <input
                            value={action}
                            onChange={(e) => setAction(e.target.value)}
                            required
                            placeholder="access"
                            spellCheck={false}
                        />
                    </label>
                    <button type="submit" className="btn" disabled={pending}>
                        Создать право
                    </button>
                </form>
                {loading ? (
                    <span className="spinner"/>
                ) : error ? (
                    <p className="error">{error}</p>
                ) : permissions.length ? (
                    <div className="chips">
                        {permissions.map((permission) => (
                            <span key={permission.id} className="chip">
                                {permissionLabel(permission)}
                            </span>
                        ))}
                    </div>
                ) : (
                    <p className="muted">Прав нет</p>
                )}
            </section>

            <section className="card">
                <h2>Роли</h2>
                <form className="inline-form" onSubmit={createRole}>
                    <label className="grow">
                        Название
                        <input
                            value={roleName}
                            onChange={(e) => setRoleName(e.target.value)}
                            required
                            placeholder="module.billing.user"
                            spellCheck={false}
                        />
                    </label>
                    <label className="grow">
                        Описание
                        <input
                            value={roleDescription}
                            onChange={(e) => setRoleDescription(e.target.value)}
                            placeholder="Доступ к модулю billing"
                        />
                    </label>
                    <button type="submit" className="btn" disabled={pending}>
                        Создать роль
                    </button>
                </form>
                {loading ? (
                    <span className="spinner"/>
                ) : error ? (
                    <p className="error">{error}</p>
                ) : roles.length ? (
                    <div className="role-list">
                        {roles.map((role) => {
                            const attached = new Set(role.permissions.map((permission) => permission.id))
                            const available = permissions.filter((permission) => !attached.has(permission.id))
                            return (
                                <div key={role.id} className="role">
                                    <div className="role-head">
                                        <strong>{role.name}</strong>
                                        {role.description && <span className="muted">{role.description}</span>}
                                        <code className="muted small">{role.id}</code>
                                    </div>
                                    <div className="chips">
                                        {role.permissions.map((permission) => (
                                            <span key={permission.id} className="chip">
                                                {permissionLabel(permission)}
                                                <button
                                                    type="button"
                                                    className="chip-remove"
                                                    title="Отвязать право"
                                                    onClick={() => void detach(role.id, permission.id)}
                                                >
                                                    ×
                                                </button>
                                            </span>
                                        ))}
                                        <select
                                            value=""
                                            required={false}
                                            onChange={(e) => void attach(role.id, e.target.value)}
                                        >
                                            <option value="" disabled>
                                                + право
                                            </option>
                                            {available.map((permission) => (
                                                <option key={permission.id} value={permission.id}>
                                                    {permissionLabel(permission)}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                </div>
                            )
                        })}
                    </div>
                ) : (
                    <p className="muted">Ролей нет</p>
                )}
            </section>
        </>
    )
}
