import {FormEvent, useCallback, useEffect, useRef, useState} from 'react'
import {Link} from 'react-router-dom'
import {api, CatalogStats, Movie, MovieCreate, Suggestion, WatchStatus} from '../api'
import {formatGenres, parseGenres, statusClasses, statusLabels, watchStatuses} from '../cinemareg'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

const pageSize = 20

type MovieForm = {
    title: string
    originalTitle: string
    year: string
    genres: string
    director: string
    description: string
    posterUrl: string
    externalId: string
    status: WatchStatus
}

const emptyForm: MovieForm = {
    title: '',
    originalTitle: '',
    year: '',
    genres: '',
    director: '',
    description: '',
    posterUrl: '',
    externalId: '',
    status: 'planned',
}

// Кинорегистр: каталог фильмов с подсказками метаданных, фильтрами и статистикой.
export function MoviesPage() {
    const {token, handleError} = useAuth()

    const [movies, setMovies] = useState<Movie[]>([])
    const [total, setTotal] = useState(0)
    const [stats, setStats] = useState<CatalogStats | null>(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState<string | null>(null)

    const [status, setStatus] = useState<'' | WatchStatus>('')
    const [genre, setGenre] = useState('')
    const [minRating, setMinRating] = useState('')
    const [search, setSearch] = useState('')
    const [sort, setSort] = useState<'added_at' | 'title' | 'rating'>('added_at')
    const [order, setOrder] = useState<'asc' | 'desc'>('desc')
    const [offset, setOffset] = useState(0)

    const reload = useCallback(async () => {
        if (!token) return
        setLoading(true)
        setError(null)
        try {
            const [list, catalogStats] = await Promise.all([
                api.listMovies(token, {
                    status: status || undefined,
                    genre: genre || undefined,
                    q: search || undefined,
                    minRating: minRating ? Number(minRating) : undefined,
                    sort,
                    order,
                    limit: pageSize,
                    offset,
                }),
                api.getCatalogStats(token),
            ])
            setMovies(list.items)
            setTotal(list.total)
            setStats(catalogStats)
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        } finally {
            setLoading(false)
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [token, status, genre, minRating, search, sort, order, offset])

    useEffect(() => {
        void reload()
    }, [reload])

    function resetPagination() {
        setOffset(0)
    }

    return (
        <>
            <header className="page-head">
                <h1>Кинорегистр</h1>
            </header>

            <AddMovieCard onAdded={() => {
                resetPagination()
                void reload()
            }}/>

            {stats && <StatsCard stats={stats}/>}

            <section className="card">
                <div className="filters">
                    <label className="grow">
                        Поиск
                        <input
                            value={search}
                            onChange={(e) => {
                                setSearch(e.target.value)
                                resetPagination()
                            }}
                            placeholder="Название или заметка"
                        />
                    </label>
                    <label>
                        Статус
                        <select
                            value={status}
                            onChange={(e) => {
                                setStatus(e.target.value as '' | WatchStatus)
                                resetPagination()
                            }}
                        >
                            <option value="">Все</option>
                            {watchStatuses.map((value) => (
                                <option key={value} value={value}>{statusLabels[value]}</option>
                            ))}
                        </select>
                    </label>
                    <label>
                        Жанр
                        <input
                            value={genre}
                            onChange={(e) => {
                                setGenre(e.target.value)
                                resetPagination()
                            }}
                            placeholder="драма"
                        />
                    </label>
                    <label>
                        Оценка от
                        <input
                            type="number"
                            min={1}
                            max={10}
                            value={minRating}
                            onChange={(e) => {
                                setMinRating(e.target.value)
                                resetPagination()
                            }}
                        />
                    </label>
                    <label>
                        Сортировка
                        <select value={sort} onChange={(e) => {
                            setSort(e.target.value as typeof sort)
                            resetPagination()
                        }}>
                            <option value="added_at">По дате добавления</option>
                            <option value="title">По названию</option>
                            <option value="rating">По оценке</option>
                        </select>
                    </label>
                    <label>
                        Порядок
                        <select value={order} onChange={(e) => {
                            setOrder(e.target.value as typeof order)
                            resetPagination()
                        }}>
                            <option value="desc">Убывание</option>
                            <option value="asc">Возрастание</option>
                        </select>
                    </label>
                </div>
            </section>

            {loading ? (
                <section className="card"><span className="spinner"/></section>
            ) : error ? (
                <section className="card"><p className="error">{error}</p></section>
            ) : movies.length ? (
                <>
                    <div className="movie-grid">
                        {movies.map((movie) => (
                            <MovieCard key={movie.id} movie={movie}/>
                        ))}
                    </div>
                    <div className="pagination">
                        <span className="muted">
                            {total ? `${offset + 1}–${Math.min(offset + pageSize, total)} из ${total}` : ''}
                        </span>
                        <button
                            className="btn ghost"
                            disabled={offset === 0}
                            onClick={() => setOffset(Math.max(0, offset - pageSize))}
                        >
                            Назад
                        </button>
                        <button
                            className="btn ghost"
                            disabled={offset + pageSize >= total}
                            onClick={() => setOffset(offset + pageSize)}
                        >
                            Вперёд
                        </button>
                    </div>
                </>
            ) : (
                <section className="card">
                    <p className="muted">Фильмов пока нет — добавьте первый выше</p>
                </section>
            )}
        </>
    )
}

// Карточка добавления фильма: название с подсказками из внешнего источника метаданных.
function AddMovieCard({onAdded}: { onAdded: () => Promise<void> | void }) {
    const {token, handleError} = useAuth()
    const {toast} = useToast()

    const [form, setForm] = useState<MovieForm>(emptyForm)
    const [suggestions, setSuggestions] = useState<Suggestion[]>([])
    const [suggestOpen, setSuggestOpen] = useState(false)
    const [creating, setCreating] = useState(false)
    const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null)
    const suggestAbortRef = useRef(false)

    useEffect(() => () => {
        suggestAbortRef.current = true
        if (debounceRef.current) clearTimeout(debounceRef.current)
    }, [])

    function update(field: keyof MovieForm, value: string) {
        setForm((previous) => ({...previous, [field]: value}))
        if (field === 'title') {
            scheduleSuggestions(value)
        }
    }

    // Подсказки появляются по мере набора названия; выбор заполняет поля карточки.
    function scheduleSuggestions(title: string) {
        if (debounceRef.current) clearTimeout(debounceRef.current)
        if (title.trim().length < 2) {
            setSuggestions([])
            setSuggestOpen(false)
            return
        }
        debounceRef.current = setTimeout(() => {
            void fetchSuggestions(title)
        }, 350)
    }

    async function fetchSuggestions(title: string) {
        if (!token) return
        try {
            const list = await api.suggestMovies(token, title.trim())
            if (suggestAbortRef.current) return
            setSuggestions(list.items)
            setSuggestOpen(list.items.length > 0)
        } catch (e) {
            handleError(e)
        }
    }

    function applySuggestion(suggestion: Suggestion) {
        setForm({
            title: suggestion.title,
            originalTitle: suggestion.originalTitle ?? '',
            year: suggestion.year != null ? String(suggestion.year) : '',
            genres: (suggestion.genres ?? []).join(', '),
            director: suggestion.director ?? '',
            description: suggestion.description ?? '',
            posterUrl: suggestion.posterUrl ?? '',
            externalId: suggestion.externalId,
            status: 'planned',
        })
        setSuggestOpen(false)
    }

    function clearSuggestions() {
        setSuggestOpen(false)
    }

    async function create(event: FormEvent) {
        event.preventDefault()
        if (!token || !form.title.trim()) return
        setCreating(true)
        try {
            const payload: MovieCreate = {
                title: form.title.trim(),
                status: form.status,
            }
            if (form.originalTitle.trim()) payload.originalTitle = form.originalTitle.trim()
            if (form.year.trim()) payload.year = Number(form.year)
            const genres = parseGenres(form.genres)
            if (genres.length) payload.genres = genres
            if (form.director.trim()) payload.director = form.director.trim()
            if (form.description.trim()) payload.description = form.description.trim()
            if (form.posterUrl.trim()) payload.posterUrl = form.posterUrl.trim()
            if (form.externalId.trim()) payload.externalId = form.externalId.trim()

            await api.addMovie(token, payload)
            setForm(emptyForm)
            setSuggestions([])
            toast('Фильм добавлен в каталог')
            await onAdded()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setCreating(false)
        }
    }

    return (
        <section className="card">
            <form className="stack" onSubmit={create}>
                <div className="suggest">
                    <label className="grow">
                        Название
                        <input
                            value={form.title}
                            onChange={(e) => update('title', e.target.value)}
                            onBlur={() => setTimeout(clearSuggestions, 150)}
                            required
                            maxLength={255}
                            placeholder="Начните вводить — подскажем метаданные"
                        />
                    </label>
                    {suggestOpen && (
                        <ul className="suggest-list">
                            {suggestions.map((suggestion) => (
                                <li key={suggestion.externalId}>
                                    <button type="button" onMouseDown={() => applySuggestion(suggestion)}>
                                        {suggestion.posterUrl && (
                                            <img src={suggestion.posterUrl} alt="" className="suggest-poster"/>
                                        )}
                                        <span>
                                            {suggestion.title}
                                            {suggestion.year != null ? ` (${suggestion.year})` : ''}
                                        </span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
                <div className="filters">
                    <label>
                        Оригинальное название
                        <input value={form.originalTitle} onChange={(e) => update('originalTitle', e.target.value)}/>
                    </label>
                    <label>
                        Год
                        <input
                            type="number"
                            min={1888}
                            max={2100}
                            value={form.year}
                            onChange={(e) => update('year', e.target.value)}
                        />
                    </label>
                    <label>
                        Жанры
                        <input value={form.genres} onChange={(e) => update('genres', e.target.value)}
                               placeholder="через запятую"/>
                    </label>
                    <label>
                        Режиссёр
                        <input value={form.director} onChange={(e) => update('director', e.target.value)}/>
                    </label>
                    <label>
                        Статус
                        <select value={form.status} onChange={(e) => update('status', e.target.value)}>
                            {watchStatuses.map((value) => (
                                <option key={value} value={value}>{statusLabels[value]}</option>
                            ))}
                        </select>
                    </label>
                </div>
                <label>
                    Описание
                    <textarea
                        value={form.description}
                        onChange={(e) => update('description', e.target.value)}
                        rows={3}
                    />
                </label>
                <label>
                    Постер (ссылка на изображение)
                    <input value={form.posterUrl} onChange={(e) => update('posterUrl', e.target.value)}/>
                </label>
                <div className="row">
                    <button type="submit" className="btn" disabled={creating}>Добавить фильм</button>
                </div>
            </form>
        </section>
    )
}

function StatsCard({stats}: { stats: CatalogStats }) {
    return (
        <section className="card">
            <div className="stats-row">
                <div className="stat">
                    <span className="stat-value">{stats.total}</span>
                    <span className="muted">всего</span>
                </div>
                {watchStatuses.map((value) => (
                    <div className="stat" key={value}>
                        <span className="stat-value">{stats.byStatus[value]}</span>
                        <span className="muted">{statusLabels[value].toLowerCase()}</span>
                    </div>
                ))}
                <div className="stat">
                    <span className="stat-value">{stats.averageRating != null ? stats.averageRating.toFixed(1) : '—'}</span>
                    <span className="muted">средняя оценка</span>
                </div>
            </div>
        </section>
    )
}

function MovieCard({movie}: { movie: Movie }) {
    return (
        <Link to={`/cinemareg/movies/${movie.id}`} className="movie-card">
            <div className="poster">
                {movie.posterUrl
                    ? <img src={movie.posterUrl} alt="" loading="lazy"/>
                    : <span className="poster-empty">🎬</span>}
            </div>
            <div className="movie-info">
                <span className="movie-title">
                    {movie.title}
                    {movie.year != null ? ` (${movie.year})` : ''}
                </span>
                <span className={`status-chip ${statusClasses[movie.status]}`}>{statusLabels[movie.status]}</span>
                {movie.rating != null && <span className="rating">★ {movie.rating}/10</span>}
                {movie.genres?.length ? <span className="muted small">{formatGenres(movie.genres)}</span> : null}
            </div>
        </Link>
    )
}
