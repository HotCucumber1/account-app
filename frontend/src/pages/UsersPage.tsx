import {useCallback, useEffect, useState} from 'react'
import {api, Account} from '../api'
import {useAuth} from '../auth'
import {errorMessage} from '../toast'

// Список всех пользователей.
export function UsersPage() {
    const {token, handleError} = useAuth()
    const [accounts, setAccounts] = useState<Account[]>([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            setAccounts(await api.listAccounts(token))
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

    return (
        <>
            <header className="page-head">
                <h1>Пользователи</h1>
            </header>

            <section className="card">
                {loading ? (
                    <span className="spinner"/>
                ) : error ? (
                    <p className="error">{error}</p>
                ) : accounts.length ? (
                    <table className="table">
                        <thead>
                        <tr>
                            <th>Имя</th>
                            <th>Email</th>
                            <th>ID</th>
                            <th>Создан</th>
                        </tr>
                        </thead>
                        <tbody>
                        {accounts.map((account) => (
                            <tr key={account.id}>
                                <td>{account.name}</td>
                                <td>{account.email}</td>
                                <td>
                                    <code>{account.id}</code>
                                </td>
                                <td>{new Date(account.createdAt).toLocaleString('ru-RU')}</td>
                            </tr>
                        ))}
                        </tbody>
                    </table>
                ) : (
                    <p className="muted">Пользователей нет</p>
                )}
            </section>
        </>
    )
}
