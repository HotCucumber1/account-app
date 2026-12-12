import {useCallback, useEffect, useState} from 'react'
import {api, ExplorerStats, LeaderboardEntry, OverviewStats} from '../api'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

function formatDistance(meters: number): string {
    if (meters >= 1000) {
        return `${(meters / 1000).toLocaleString('ru-RU', {maximumFractionDigits: 2})} км`
    }
    return `${Math.round(meters).toLocaleString('ru-RU')} м`
}

function formatArea(squareMeters: number): string {
    if (squareMeters >= 1_000_000) {
        return `${(squareMeters / 1_000_000).toLocaleString('ru-RU', {maximumFractionDigits: 2})} км²`
    }
    return `${Math.round(squareMeters).toLocaleString('ru-RU')} м²`
}

function formatCount(value: number): string {
    return value.toLocaleString('ru-RU')
}

function shortId(id: string): string {
    return id.slice(0, 8)
}

// Страница продукта «Исследователь»: статистика по пользователям мобильного
// приложения World Explorer — обзор, личные показатели и лидерборд.
export function ExplorerPage() {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [overview, setOverview] = useState<OverviewStats | null>(null)
    const [stats, setStats] = useState<ExplorerStats | null>(null)
    const [leaderboard, setLeaderboard] = useState<LeaderboardEntry[]>([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            const [overviewData, statsData, leaderboardData] = await Promise.all([
                api.getExplorerOverview(token),
                api.getExplorerStats(token),
                api.getExplorerLeaderboard(token),
            ])
            setOverview(overviewData)
            setStats(statsData)
            setLeaderboard(leaderboardData.items)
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

    async function refresh() {
        await reload()
        if (!error) {
            toast('Статистика обновлена')
        }
    }

    return (
        <>
            <header className="page-head">
                <h1>Исследователь</h1>
                <button className="btn ghost" onClick={() => void refresh()} disabled={loading}>
                    Обновить
                </button>
            </header>

            <section className="card">
                <h2>Обзор</h2>
                {loading ? (
                    <span className="spinner"/>
                ) : error ? (
                    <p className="error">{error}</p>
                ) : overview ? (
                    <div className="stats-row">
                        <div className="stat">
                            <span className="stat-value">{formatCount(overview.userCount)}</span>
                            <span className="muted">исследователей</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatCount(overview.trackCount)}</span>
                            <span className="muted">треков</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatDistance(overview.totalDistanceMeters)}</span>
                            <span className="muted">пройдено</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatCount(overview.exploredCellCount)}</span>
                            <span className="muted">ячеек открыто</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatArea(overview.totalAreaSquareMeters)}</span>
                            <span className="muted">площадь</span>
                        </div>
                    </div>
                ) : null}
            </section>

            <section className="card">
                <h2>Моя статистика</h2>
                {loading ? (
                    <span className="spinner"/>
                ) : error ? null : stats ? (
                    <div className="stats-row">
                        <div className="stat">
                            <span className="stat-value">{formatCount(stats.trackCount)}</span>
                            <span className="muted">треков</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatCount(stats.completedTrackCount)}</span>
                            <span className="muted">завершено</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatDistance(stats.totalDistanceMeters)}</span>
                            <span className="muted">пройдено</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatCount(stats.exploredCellCount)}</span>
                            <span className="muted">ячеек открыто</span>
                        </div>
                        <div className="stat">
                            <span className="stat-value">{formatArea(stats.totalAreaSquareMeters)}</span>
                            <span className="muted">площадь</span>
                        </div>
                    </div>
                ) : null}
            </section>

            <section className="card">
                <h2>Лидерборд</h2>
                {loading ? (
                    <span className="spinner"/>
                ) : error ? null : leaderboard.length ? (
                    <table className="table">
                        <thead>
                            <tr>
                                <th>Место</th>
                                <th>Исследователь</th>
                                <th>Треки</th>
                                <th>Дистанция</th>
                                <th>Ячейки</th>
                                <th>Площадь</th>
                            </tr>
                        </thead>
                        <tbody>
                            {leaderboard.map((entry) => (
                                <tr key={entry.accountId}>
                                    <td>{entry.rank}</td>
                                    <td><code>{shortId(entry.accountId)}</code></td>
                                    <td>{formatCount(entry.trackCount)}</td>
                                    <td>{formatDistance(entry.totalDistanceMeters)}</td>
                                    <td>{formatCount(entry.exploredCellCount)}</td>
                                    <td>{formatArea(entry.totalAreaSquareMeters)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                ) : (
                    <p className="muted">Пока никто не исследовал мир — самое время начать</p>
                )}
            </section>
        </>
    )
}
