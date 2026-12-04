import {FormEvent, useCallback, useEffect, useState} from 'react'
import {useSearchParams} from 'react-router-dom'
import {api, Group} from '../api'
import {useAuth} from '../auth'
import {SubjectRoles} from '../components/SubjectRoles'
import {errorMessage, useToast} from '../toast'

// Группы: список и создание, карточка группы с участниками и ролями.
export function GroupsPage() {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [searchParams, setSearchParams] = useSearchParams()
    const [groups, setGroups] = useState<Group[]>([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)
    const [name, setName] = useState('')
    const [creating, setCreating] = useState(false)

    const selectedId = searchParams.get('group')

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            setGroups(await api.listGroups(token))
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

    async function create(event: FormEvent) {
        event.preventDefault()
        if (!token) return
        setCreating(true)
        try {
            const group = await api.createGroup(token, name)
            setName('')
            toast('Группа создана')
            await reload()
            setSearchParams({group: group.id})
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setCreating(false)
        }
    }

    function select(id: string | null) {
        setSearchParams(id ? {group: id} : {})
    }

    return (
        <>
            <header className="page-head">
                <h1>Группы</h1>
            </header>

            <section className="card">
                <form className="inline-form" onSubmit={create}>
                    <label className="grow">
                        Название
                        <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={255}/>
                    </label>
                    <button type="submit" className="btn" disabled={creating}>
                        Создать группу
                    </button>
                </form>
            </section>

            <section className="card">
                {loading ? (
                    <span className="spinner"/>
                ) : error ? (
                    <p className="error">{error}</p>
                ) : groups.length ? (
                    <table className="table">
                        <thead>
                        <tr>
                            <th>Название</th>
                            <th>ID</th>
                            <th>Создана</th>
                        </tr>
                        </thead>
                        <tbody>
                        {groups.map((group) => (
                            <tr
                                key={group.id}
                                className={group.id === selectedId ? 'selected' : undefined}
                                onClick={() => select(group.id)}
                            >
                                <td>{group.name}</td>
                                <td>
                                    <code>{group.id}</code>
                                </td>
                                <td>{new Date(group.createdAt).toLocaleString('ru-RU')}</td>
                            </tr>
                        ))}
                        </tbody>
                    </table>
                ) : (
                    <p className="muted">Групп пока нет</p>
                )}
            </section>

            {selectedId && <GroupDetails groupId={selectedId} onClose={() => select(null)} onChanged={reload}/>}
        </>
    )
}

function GroupDetails({
    groupId,
    onClose,
    onChanged,
}: {
    groupId: string
    onClose: () => void
    onChanged: () => Promise<void>
}) {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [group, setGroup] = useState<Group | null>(null)
    const [error, setError] = useState<string | null>(null)
    const [memberId, setMemberId] = useState('')
    const [pending, setPending] = useState(false)

    async function reload() {
        if (!token) return
        setError(null)
        try {
            setGroup(await api.getGroup(token, groupId))
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        }
    }

    useEffect(() => {
        setGroup(null)
        void reload()
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [groupId, token])

    async function addMember(event: FormEvent) {
        event.preventDefault()
        if (!token) return
        setPending(true)
        try {
            await api.addGroupMember(token, groupId, memberId.trim())
            setMemberId('')
            toast('Участник добавлен')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setPending(false)
        }
    }

    async function removeMember(member: string) {
        if (!token) return
        try {
            await api.removeGroupMember(token, groupId, member)
            toast('Участник исключён')
            await reload()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function removeGroup() {
        if (!token || !group) return
        if (!confirm(`Удалить группу «${group.name}»? Её роли будут сняты.`)) return
        try {
            await api.deleteGroup(token, groupId)
            toast('Группа удалена')
            onClose()
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    if (error) {
        return (
            <section className="card">
                <p className="error">{error}</p>
            </section>
        )
    }
    if (!group) {
        return (
            <section className="card">
                <span className="spinner"/>
            </section>
        )
    }

    return (
        <section className="card">
            <header className="page-head">
                <h2>{group.name}</h2>
                <div className="row">
                    <button className="btn danger" onClick={() => void removeGroup()}>
                        Удалить группу
                    </button>
                    <button className="btn ghost" onClick={onClose}>
                        Закрыть
                    </button>
                </div>
            </header>
            <p>
                <code>{group.id}</code>
            </p>

            <h3>Участники</h3>
            <p className="muted small">Участники автоматически получают роли группы при вступлении и теряют их при выходе.</p>
            {group.memberIds.length ? (
                <ul className="members">
                    {group.memberIds.map((member) => (
                        <li key={member}>
                            <code>{member}</code>
                            <button className="btn ghost small" onClick={() => void removeMember(member)}>
                                Исключить
                            </button>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="muted">Участников нет</p>
            )}
            <form className="inline-form" onSubmit={addMember}>
                <label className="grow">
                    ID аккаунта
                    <input
                        value={memberId}
                        onChange={(e) => setMemberId(e.target.value)}
                        required
                        placeholder="0190…"
                        spellCheck={false}
                    />
                </label>
                <button type="submit" className="btn" disabled={pending}>
                    Добавить участника
                </button>
            </form>

            <SubjectRoles subjectType="group" subjectId={group.id}/>
        </section>
    )
}
