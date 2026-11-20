import {FormEvent, useCallback, useEffect, useState} from 'react'
import {Link} from 'react-router-dom'
import {api, Role} from '../api'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

const pollAttempts = 20
const pollIntervalMs = 1000

// Выдача модуля новой группе: хореография access + group.
// Результат определяется по состоянию сервисов: роль у группы или отсутствие группы.
export function SharePage() {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [roles, setRoles] = useState<Role[]>([])
    const [loading, setLoading] = useState(true)
    const [groupName, setGroupName] = useState('')
    const [accountIds, setAccountIds] = useState('')
    const [roleId, setRoleId] = useState('')
    const [pending, setPending] = useState(false)
    const [status, setStatus] = useState<'polling' | 'done' | 'failed' | 'pending-role' | null>(null)
    const [createdGroupId, setCreatedGroupId] = useState<string | null>(null)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        try {
            setRoles(await api.listRoles(token))
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setLoading(false)
        }
    }, [token, toast])

    useEffect(() => {
        void reload()
    }, [reload])

    async function submit(event: FormEvent) {
        event.preventDefault()
        if (!token) return
        setPending(true)
        setStatus(null)
        setCreatedGroupId(null)
        try {
            const ids = accountIds
                .split(/[\s,]+/)
                .map((id) => id.trim())
                .filter(Boolean)
            const {groupId} = await api.createModuleShare(token, groupName.trim(), ids, roleId)
            setCreatedGroupId(groupId)
            setStatus('polling')
            const outcome = await poll(token, groupId, roleId)
            if (outcome === 'granted') {
                setStatus('done')
                setGroupName('')
                setAccountIds('')
                setRoleId('')
                toast('Модуль выдан: группа создана, роль назначена')
            } else if (outcome === 'no-group') {
                setStatus('failed')
            } else {
                setStatus('pending-role')
            }
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
            setStatus(null)
        } finally {
            setPending(false)
        }
    }

    return (
        <>
            <header className="page-head">
                <h1>Выдать модуль</h1>
            </header>

            <section className="card">
                <p className="muted small">
                    Access публикует событие, group создаёт группу с участниками, access выдаёт ей роль. Если выдать
                    роль не удалось, group удаляет группу.
                </p>
                <form className="stack" onSubmit={submit}>
                    <label>
                        Название группы
                        <input
                            value={groupName}
                            onChange={(e) => setGroupName(e.target.value)}
                            required
                            maxLength={255}
                        />
                    </label>
                    <label>
                        ID аккаунтов (по одному в строке)
                        <textarea
                            value={accountIds}
                            onChange={(e) => setAccountIds(e.target.value)}
                            rows={4}
                            required
                            placeholder="0190…"
                            spellCheck={false}
                        />
                    </label>
                    <label>
                        Роль
                        {loading ? (
                            <span className="spinner"/>
                        ) : (
                            <select value={roleId} onChange={(e) => setRoleId(e.target.value)} required>
                                <option value="" disabled>
                                    - выберите роль -
                                </option>
                                {roles.map((role) => (
                                    <option key={role.id} value={role.id}>
                                        {role.name}
                                    </option>
                                ))}
                            </select>
                        )}
                    </label>
                    <div className="row">
                        <button type="submit" className="btn" disabled={pending || loading}>
                            Выдать
                        </button>
                    </div>
                </form>

                {status === 'polling' && (
                    <p className="notice">
                        <span className="spinner"/> Запрос принят, ждём событий от group и access…
                    </p>
                )}
                {status === 'done' && createdGroupId && (
                    <p className="success">
                        Готово: группа создана, роль выдана.{' '}
                        <Link to={`/groups?group=${encodeURIComponent(createdGroupId)}`}>Открыть группу</Link>
                    </p>
                )}
                {status === 'pending-role' && createdGroupId && (
                    <p className="notice">
                        Группа создана, но роль пока не выдана. Проверьте позже на странице{' '}
                        <Link to={`/groups?group=${encodeURIComponent(createdGroupId)}`}>«Группы»</Link>.
                    </p>
                )}
                {status === 'failed' && (
                    <p className="error">
                        Группа не создана: проверьте ID аккаунтов и уникальность названия. Изменения откатились.
                    </p>
                )}
            </section>
        </>
    )
}

type Outcome = 'granted' | 'no-group' | 'timeout'

async function poll(token: string, groupId: string, roleId: string): Promise<Outcome> {
    for (let attempt = 0; attempt < pollAttempts; attempt += 1) {
        await sleep(pollIntervalMs)
        try {
            const roles = await api.listSubjectRoles(token, 'group', groupId)
            if (roles.some((role) => role.id === roleId)) {
                return 'granted'
            }
        } catch (error) {
            const status = error instanceof Error && 'status' in error ? (error as { status: number }).status : 0
            if (status !== 404) {
                return 'timeout'
            }
        }
    }
    try {
        await api.getGroup(token, groupId)
        return 'timeout'
    } catch (error) {
        const status = error instanceof Error && 'status' in error ? (error as { status: number }).status : 0
        return status === 404 ? 'no-group' : 'timeout'
    }
}

function sleep(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms))
}
