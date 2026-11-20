import {FormEvent, useCallback, useEffect, useState} from 'react'
import {api, Role, SubjectType} from '../api'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

// Блок «роли субъекта»: список выданных ролей с отзывом и выдача новой роли.
export function SubjectRoles({subjectType, subjectId}: { subjectType: SubjectType; subjectId: string }) {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [allRoles, setAllRoles] = useState<Role[]>([])
    const [assigned, setAssigned] = useState<Role[]>([])
    const [selected, setSelected] = useState('')
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            const [roles, subjectRoles] = await Promise.all([
                api.listRoles(token),
                api.listSubjectRoles(token, subjectType, subjectId),
            ])
            setAllRoles(roles)
            setAssigned(subjectRoles)
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        } finally {
            setLoading(false)
        }
    }, [token, subjectType, subjectId])

    useEffect(() => {
        void reload()
    }, [reload])

    async function grant(event: FormEvent) {
        event.preventDefault()
        if (!token || !selected) return
        try {
            await api.grantRole(token, subjectType, subjectId, selected)
            toast('Роль выдана')
            setSelected('')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function revoke(roleId: string) {
        if (!token) return
        try {
            await api.revokeRole(token, subjectType, subjectId, roleId)
            toast('Роль отозвана')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    if (loading) {
        return <span className="spinner"/>
    }
    if (error) {
        return <p className="error">{error}</p>
    }

    const available = allRoles.filter((role) => !assigned.some((item) => item.id === role.id))

    return (
        <section className="stack">
            <h3>Роли</h3>
            {assigned.length ? (
                <div className="chips">
                    {assigned.map((role) => (
                        <span key={role.id} className="chip">
                            {role.name}
                            <button
                                type="button"
                                className="chip-remove"
                                title="Отозвать роль"
                                onClick={() => void revoke(role.id)}
                            >
                                ×
                            </button>
                        </span>
                    ))}
                </div>
            ) : (
                <p className="muted">Ролей нет</p>
            )}
            <form className="inline-form" onSubmit={grant}>
                <select value={selected} onChange={(e) => setSelected(e.target.value)} required>
                    <option value="" disabled>
                        - выберите роль -
                    </option>
                    {available.map((role) => (
                        <option key={role.id} value={role.id}>
                            {role.name}
                        </option>
                    ))}
                </select>
                <button type="submit" className="btn" disabled={!selected}>
                    Выдать роль
                </button>
            </form>
        </section>
    )
}
