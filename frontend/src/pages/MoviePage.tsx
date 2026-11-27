import {FormEvent, useCallback, useEffect, useState} from 'react'
import {Link, useNavigate, useParams} from 'react-router-dom'
import {api, Movie, MovieUpdate, Note, WatchLink, WatchLinkCreate, WatchLinkUpdate} from '../api'
import {
    formatGenres,
    linkKindLabels,
    linkKinds,
    parseGenres,
    statusLabels,
    watchStatuses,
} from '../cinemareg'
import {useAuth} from '../auth'
import {errorMessage, useToast} from '../toast'

// Карточка фильма: редактирование, оценка, заметки и ссылки на просмотр.
export function MoviePage() {
    const {movieId} = useParams<{ movieId: string }>()
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const navigate = useNavigate()

    const [movie, setMovie] = useState<Movie | null>(null)
    const [error, setError] = useState<string | null>(null)

    const reload = useCallback(async () => {
        if (!token || !movieId) return
        setError(null)
        try {
            setMovie(await api.getMovie(token, movieId))
        } catch (e) {
            handleError(e)
            setError(errorMessage(e))
        }
    }, [token, movieId])

    useEffect(() => {
        setMovie(null)
        void reload()
    }, [reload])

    async function updateMovie(patch: MovieUpdate, message: string) {
        if (!token || !movieId) return
        try {
            setMovie(await api.updateMovie(token, movieId, patch))
            toast(message)
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function removeMovie() {
        if (!token || !movie || !movieId) return
        if (!confirm(`Удалить фильм «${movie.title}» из каталога?`)) return
        try {
            await api.deleteMovie(token, movieId)
            toast('Фильм удалён')
            navigate('/cinemareg')
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    if (error) {
        return (
            <>
                <header className="page-head">
                    <h1>Кинорегистр</h1>
                    <Link className="btn ghost" to="/cinemareg">К каталогу</Link>
                </header>
                <section className="card"><p className="error">{error}</p></section>
            </>
        )
    }
    if (!movie) {
        return <section className="card"><span className="spinner"/></section>
    }

    return (
        <>
            <header className="page-head">
                <h1>{movie.title}</h1>
                <div className="row">
                    <button className="btn danger" onClick={() => void removeMovie()}>Удалить</button>
                    <Link className="btn ghost" to="/cinemareg">К каталогу</Link>
                </div>
            </header>

            <section className="card movie-details">
                <div className="poster large">
                    {movie.posterUrl
                        ? <img src={movie.posterUrl} alt=""/>
                        : <span className="poster-empty">🎬</span>}
                </div>
                <MovieEditForm movie={movie} onSave={updateMovie}/>
            </section>

            <NotesCard movie={movie} onChanged={reload}/>
            <LinksCard movie={movie} onChanged={reload}/>
        </>
    )
}

function MovieEditForm({movie, onSave}: {
    movie: Movie
    onSave: (patch: MovieUpdate, message: string) => Promise<void>
}) {
    const [title, setTitle] = useState(movie.title)
    const [originalTitle, setOriginalTitle] = useState(movie.originalTitle ?? '')
    const [year, setYear] = useState(movie.year != null ? String(movie.year) : '')
    const [genres, setGenres] = useState(formatGenres(movie.genres))
    const [director, setDirector] = useState(movie.director ?? '')
    const [description, setDescription] = useState(movie.description ?? '')
    const [posterUrl, setPosterUrl] = useState(movie.posterUrl ?? '')
    const [status, setStatus] = useState(movie.status)
    const [rating, setRating] = useState(movie.rating != null ? String(movie.rating) : '0')
    const [saving, setSaving] = useState(false)

    async function save(event: FormEvent) {
        event.preventDefault()
        if (!title.trim()) return
        setSaving(true)
        try {
            const patch: MovieUpdate = {
                title: title.trim(),
                originalTitle: originalTitle.trim(),
                status,
                rating: Number(rating),
            }
            if (year.trim()) patch.year = Number(year)
            patch.genres = parseGenres(genres)
            patch.director = director.trim()
            patch.description = description.trim()
            patch.posterUrl = posterUrl.trim()
            await onSave(patch, 'Изменения сохранены')
        } finally {
            setSaving(false)
        }
    }

    return (
        <form className="stack grow" onSubmit={save}>
            <div className="filters">
                <label className="grow">
                    Название
                    <input value={title} onChange={(e) => setTitle(e.target.value)} required maxLength={255}/>
                </label>
                <label>
                    Оригинальное название
                    <input value={originalTitle} onChange={(e) => setOriginalTitle(e.target.value)}/>
                </label>
            </div>
            <div className="filters">
                <label>
                    Год
                    <input
                        type="number"
                        min={1888}
                        max={2100}
                        value={year}
                        onChange={(e) => setYear(e.target.value)}
                    />
                </label>
                <label className="grow">
                    Жанры
                    <input value={genres} onChange={(e) => setGenres(e.target.value)} placeholder="через запятую"/>
                </label>
                <label>
                    Режиссёр
                    <input value={director} onChange={(e) => setDirector(e.target.value)}/>
                </label>
            </div>
            <label>
                Описание
                <textarea value={description} onChange={(e) => setDescription(e.target.value)} rows={4}/>
            </label>
            <label>
                Постер (ссылка на изображение)
                <input value={posterUrl} onChange={(e) => setPosterUrl(e.target.value)}/>
            </label>
            <div className="filters">
                <label>
                    Статус
                    <select value={status} onChange={(e) => setStatus(e.target.value as typeof status)}>
                        {watchStatuses.map((value) => (
                            <option key={value} value={value}>{statusLabels[value]}</option>
                        ))}
                    </select>
                </label>
                <label>
                    Оценка
                    <select value={rating} onChange={(e) => setRating(e.target.value)}>
                        <option value="0">Не оценён</option>
                        {Array.from({length: 10}, (_, index) => index + 1).map((value) => (
                            <option key={value} value={value}>{value}/10</option>
                        ))}
                    </select>
                </label>
            </div>
            <div className="row">
                <button type="submit" className="btn" disabled={saving}>Сохранить</button>
            </div>
        </form>
    )
}

function NotesCard({movie, onChanged}: { movie: Movie; onChanged: () => Promise<void> | void }) {
    const {token, handleError} = useAuth()
    const {toast} = useToast()
    const [body, setBody] = useState('')
    const [editingId, setEditingId] = useState<string | null>(null)
    const [editBody, setEditBody] = useState('')
    const [pending, setPending] = useState(false)

    async function addNote(event: FormEvent) {
        event.preventDefault()
        if (!token || !body.trim()) return
        setPending(true)
        try {
            await api.addNote(token, movie.id, body.trim())
            setBody('')
            toast('Заметка добавлена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setPending(false)
        }
    }

    async function saveNote(note: Note) {
        if (!token || !editBody.trim()) return
        try {
            await api.updateNote(token, movie.id, note.id, editBody.trim())
            setEditingId(null)
            toast('Заметка обновлена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function removeNote(note: Note) {
        if (!token) return
        if (!confirm('Удалить заметку?')) return
        try {
            await api.deleteNote(token, movie.id, note.id)
            toast('Заметка удалена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    return (
        <section className="card">
            <h2>Заметки</h2>
            {movie.notes.length ? (
                <ul className="note-list">
                    {movie.notes.map((note) => (
                        <li key={note.id} className="note-item">
                            {editingId === note.id ? (
                                <>
                                    <textarea
                                        value={editBody}
                                        onChange={(e) => setEditBody(e.target.value)}
                                        rows={3}
                                    />
                                    <div className="row">
                                        <button className="btn small" onClick={() => void saveNote(note)}>Сохранить
                                        </button>
                                        <button className="btn ghost small" onClick={() => setEditingId(null)}>
                                            Отмена
                                        </button>
                                    </div>
                                </>
                            ) : (
                                <>
                                    <p>{note.body}</p>
                                    <div className="row">
                                        <span className="muted small">
                                            {new Date(note.updatedAt).toLocaleString('ru-RU')}
                                        </span>
                                        <button
                                            className="btn ghost small"
                                            onClick={() => {
                                                setEditingId(note.id)
                                                setEditBody(note.body)
                                            }}
                                        >
                                            Изменить
                                        </button>
                                        <button className="btn danger small" onClick={() => void removeNote(note)}>
                                            Удалить
                                        </button>
                                    </div>
                                </>
                            )}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="muted">Заметок пока нет</p>
            )}
            <form className="stack" onSubmit={addNote}>
                <label>
                    Новая заметка
                    <textarea
                        value={body}
                        onChange={(e) => setBody(e.target.value)}
                        rows={2}
                        maxLength={10000}
                        required
                    />
                </label>
                <div className="row">
                    <button type="submit" className="btn" disabled={pending}>Добавить заметку</button>
                </div>
            </form>
        </section>
    )
}

function LinksCard({movie, onChanged}: { movie: Movie; onChanged: () => Promise<void> | void }) {
    const {token, handleError} = useAuth()
    const {toast} = useToast()

    const [url, setUrl] = useState('')
    const [kind, setKind] = useState<WatchLink['kind']>('streaming')
    const [label, setLabel] = useState('')
    const [primary, setPrimary] = useState(false)
    const [pending, setPending] = useState(false)

    const [editingId, setEditingId] = useState<string | null>(null)
    const [editForm, setEditForm] = useState({url: '', kind: 'streaming' as WatchLink['kind'], label: ''})

    async function addLink(event: FormEvent) {
        event.preventDefault()
        if (!token || !url.trim()) return
        setPending(true)
        try {
            const payload: WatchLinkCreate = {url: url.trim(), kind}
            if (label.trim()) payload.label = label.trim()
            if (primary) payload.isPrimary = true
            await api.addWatchLink(token, movie.id, payload)
            setUrl('')
            setLabel('')
            setPrimary(false)
            toast('Ссылка добавлена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        } finally {
            setPending(false)
        }
    }

    async function saveLink(link: WatchLink) {
        if (!token || !editForm.url.trim()) return
        try {
            const patch: WatchLinkUpdate = {
                url: editForm.url.trim(),
                kind: editForm.kind,
                label: editForm.label.trim(),
            }
            await api.updateWatchLink(token, movie.id, link.id, patch)
            setEditingId(null)
            toast('Ссылка обновлена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function makePrimary(link: WatchLink) {
        if (!token) return
        try {
            await api.updateWatchLink(token, movie.id, link.id, {isPrimary: true})
            toast('Основная ссылка обновлена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    async function removeLink(link: WatchLink) {
        if (!token) return
        if (!confirm('Удалить ссылку?')) return
        try {
            await api.deleteWatchLink(token, movie.id, link.id)
            toast('Ссылка удалена')
            await onChanged()
        } catch (e) {
            handleError(e)
            toast(errorMessage(e), 'error')
        }
    }

    function startEdit(link: WatchLink) {
        setEditingId(link.id)
        setEditForm({url: link.url, kind: link.kind, label: link.label ?? ''})
    }

    return (
        <section className="card">
            <h2>Где смотреть</h2>
            {movie.links.length ? (
                <ul className="link-list">
                    {movie.links.map((link) => (
                        <li key={link.id} className="link-item">
                            {editingId === link.id ? (
                                <div className="stack">
                                    <div className="filters">
                                        <label className="grow">
                                            URL
                                            <input
                                                value={editForm.url}
                                                onChange={(e) => setEditForm({...editForm, url: e.target.value})}
                                            />
                                        </label>
                                        <label>
                                            Тип
                                            <select
                                                value={editForm.kind}
                                                onChange={(e) => setEditForm({
                                                    ...editForm,
                                                    kind: e.target.value as WatchLink['kind'],
                                                })}
                                            >
                                                {linkKinds.map((value) => (
                                                    <option key={value} value={value}>{linkKindLabels[value]}</option>
                                                ))}
                                            </select>
                                        </label>
                                        <label>
                                            Источник
                                            <input
                                                value={editForm.label}
                                                onChange={(e) => setEditForm({...editForm, label: e.target.value})}
                                            />
                                        </label>
                                    </div>
                                    <div className="row">
                                        <button className="btn small" onClick={() => void saveLink(link)}>Сохранить
                                        </button>
                                        <button className="btn ghost small" onClick={() => setEditingId(null)}>
                                            Отмена
                                        </button>
                                    </div>
                                </div>
                            ) : (
                                <>
                                    <div className="link-info">
                                        <a href={link.url} target="_blank" rel="noreferrer" className="link-url">
                                            {link.label || link.url}
                                            {link.isPrimary && <span className="badge">основная</span>}
                                        </a>
                                        <span className="muted small">{linkKindLabels[link.kind]}</span>
                                    </div>
                                    <div className="row">
                                        <a className="btn small" href={link.url} target="_blank" rel="noreferrer">
                                            Смотреть
                                        </a>
                                        {!link.isPrimary && (
                                            <button className="btn ghost small" onClick={() => void makePrimary(link)}>
                                                Сделать основной
                                            </button>
                                        )}
                                        <button className="btn ghost small" onClick={() => startEdit(link)}>
                                            Изменить
                                        </button>
                                        <button className="btn danger small" onClick={() => void removeLink(link)}>
                                            Удалить
                                        </button>
                                    </div>
                                </>
                            )}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="muted">Ссылок пока нет</p>
            )}
            <form className="stack" onSubmit={addLink}>
                <div className="filters">
                    <label className="grow">
                        URL
                        <input value={url} onChange={(e) => setUrl(e.target.value)} required maxLength={2048}/>
                    </label>
                    <label>
                        Тип
                        <select value={kind} onChange={(e) => setKind(e.target.value as typeof kind)}>
                            {linkKinds.map((value) => (
                                <option key={value} value={value}>{linkKindLabels[value]}</option>
                            ))}
                        </select>
                    </label>
                    <label>
                        Источник
                        <input value={label} onChange={(e) => setLabel(e.target.value)} maxLength={255}/>
                    </label>
                    <label className="check">
                        Основная
                        <input
                            type="checkbox"
                            checked={primary}
                            onChange={(e) => setPrimary(e.target.checked)}
                        />
                    </label>
                </div>
                <div className="row">
                    <button type="submit" className="btn" disabled={pending}>Добавить ссылку</button>
                </div>
            </form>
        </section>
    )
}
