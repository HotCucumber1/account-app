export type Account = {
    id: string
    email: string
    name: string
    createdAt: string
}

export type Tokens = {
    accessToken: string
    accessTokenExpiresAt: string
    accountID: string
    sessionID: string
}

export type Permission = {
    id: string
    resource: string
    action: string
}

export type Role = {
    id: string
    name: string
    description: string
    permissions: Permission[]
}

export type Group = {
    id: string
    name: string
    createdAt: string
    memberIds: string[]
}

export type SubjectType = 'user' | 'group'

export type WatchStatus = 'planned' | 'watching' | 'watched' | 'dropped'

export type LinkKind = 'streaming' | 'download' | 'trailer' | 'other'

export type Note = {
    id: string
    movieId: string
    body: string
    createdAt: string
    updatedAt: string
}

export type WatchLink = {
    id: string
    movieId: string
    url: string
    kind: LinkKind
    label?: string
    isPrimary: boolean
    createdAt: string
}

export type Movie = {
    id: string
    accountId: string
    title: string
    originalTitle?: string
    year?: number | null
    genres?: string[]
    director?: string
    description?: string
    posterUrl?: string
    externalId?: string
    status: WatchStatus
    rating?: number | null
    notes: Note[]
    links: WatchLink[]
    createdAt: string
    updatedAt: string
}

export type MovieCreate = {
    title: string
    originalTitle?: string
    year?: number
    genres?: string[]
    director?: string
    description?: string
    posterUrl?: string
    externalId?: string
    status?: WatchStatus
}

export type MovieUpdate = {
    title?: string
    originalTitle?: string
    year?: number
    genres?: string[]
    director?: string
    description?: string
    posterUrl?: string
    status?: WatchStatus
    rating?: number
}

export type NoteCreate = {
    body: string
}

export type WatchLinkCreate = {
    url: string
    kind?: LinkKind
    label?: string
    isPrimary?: boolean
}

export type WatchLinkUpdate = {
    url?: string
    kind?: LinkKind
    label?: string
    isPrimary?: boolean
}

export type Suggestion = {
    externalId: string
    title: string
    originalTitle?: string
    year?: number | null
    genres?: string[]
    director?: string
    description?: string
    posterUrl?: string
}

export type CatalogStats = {
    total: number
    byStatus: Record<WatchStatus, number>
    averageRating?: number | null
    averageRatingSince?: number | null
}

export type MovieFilters = {
    status?: WatchStatus
    genre?: string
    q?: string
    minRating?: number
    sort?: 'added_at' | 'title' | 'rating' | 'year'
    order?: 'asc' | 'desc'
    limit?: number
    offset?: number
}

export type MovieList = {
    items: Movie[]
    total: number
}

export type SuggestionList = {
    items: Suggestion[]
}

export type Product = {
    id: string
    name: string
    description: string
    icon?: string
    entrypoint?: string
    resource: string
    actions?: string[]
}

export type ExplorerStats = {
    trackCount: number
    completedTrackCount: number
    totalDistanceMeters: number
    exploredCellCount: number
    totalAreaSquareMeters: number
}

export type OverviewStats = {
    userCount: number
    trackCount: number
    totalDistanceMeters: number
    exploredCellCount: number
    totalAreaSquareMeters: number
}

export type LeaderboardEntry = {
    rank: number
    accountId: string
    trackCount: number
    totalDistanceMeters: number
    exploredCellCount: number
    totalAreaSquareMeters: number
}

export class ApiError extends Error {
    constructor(
        readonly status: number,
        message: string,
    ) {
        super(message)
    }
}

async function request<T>(method: string, path: string, token?: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = {}
    if (body !== undefined) {
        headers['Content-Type'] = 'application/json'
    }
    if (token) {
        headers.Authorization = `Bearer ${token}`
    }
    const response = await fetch(path, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    })
    const text = await response.text()
    const data = text ? safeParse(text) : undefined
    if (!response.ok) {
        const message = (data as { message?: string } | undefined)?.message ?? (text.trim() || response.statusText)
        throw new ApiError(response.status, message)
    }
    return data as T
}

function safeParse(text: string): unknown {
    try {
        return JSON.parse(text)
    } catch {
        return undefined
    }
}

const auth = '/auth/api/public/v1/auth'
const access = '/access/api/public/v1'
const groups = '/group/api/public/v1/groups'
const cinemareg = '/cinemareg/api/public/v1'
const appreg = '/appreg/api/public/v1'
const explorer = '/explorer/api/public/v1'

function query(params: Record<string, string | number | undefined>): string {
    const search = new URLSearchParams()
    for (const [key, value] of Object.entries(params)) {
        if (value !== undefined && value !== '') {
            search.set(key, String(value))
        }
    }
    const text = search.toString()
    return text ? `?${text}` : ''
}

export const api = {
    register: (email: string, password: string, name: string) =>
        request<{ accountID: string }>('POST', `${auth}/register`, undefined, {email, password, name}),
    login: (email: string, password: string) =>
        request<Tokens>('POST', `${auth}/login`, undefined, {email, password}),
    logout: (token: string) => request<void>('POST', `${auth}/logout`, token),
    changePassword: (token: string, oldPassword: string, newPassword: string) =>
        request<void>('POST', `${auth}/password/change`, token, {oldPassword, newPassword}),
    getMe: (token: string) => request<Account>('GET', '/account/api/public/v1/accounts/me', token),
    updateMe: (token: string, name: string) =>
        request<Account>('PATCH', '/account/api/public/v1/accounts/me', token, {name}),
    listAccounts: (token: string) => request<Account[]>('GET', '/account/api/public/v1/accounts', token),

    listRoles: (token: string) => request<Role[]>('GET', `${access}/roles`, token),
    createRole: (token: string, name: string, description: string) =>
        request<Role>('POST', `${access}/roles`, token, {name, description}),
    listPermissions: (token: string) => request<Permission[]>('GET', `${access}/permissions`, token),
    createPermission: (token: string, resource: string, action: string) =>
        request<Permission>('POST', `${access}/permissions`, token, {resource, action}),
    attachPermission: (token: string, roleId: string, permissionId: string) =>
        request<void>('PUT', `${access}/roles/${roleId}/permissions/${permissionId}`, token),
    detachPermission: (token: string, roleId: string, permissionId: string) =>
        request<void>('DELETE', `${access}/roles/${roleId}/permissions/${permissionId}`, token),
    listSubjectRoles: (token: string, subjectType: SubjectType, subjectId: string) =>
        request<Role[]>('GET', `${access}/subjects/${subjectType}/${subjectId}/roles`, token),
    grantRole: (token: string, subjectType: SubjectType, subjectId: string, roleId: string) =>
        request<void>('PUT', `${access}/subjects/${subjectType}/${subjectId}/roles/${roleId}`, token),
    revokeRole: (token: string, subjectType: SubjectType, subjectId: string, roleId: string) =>
        request<void>('DELETE', `${access}/subjects/${subjectType}/${subjectId}/roles/${roleId}`, token),

    listGroups: (token: string) => request<Group[]>('GET', groups, token),
    createGroup: (token: string, name: string) => request<Group>('POST', groups, token, {name}),
    getGroup: (token: string, id: string) => request<Group>('GET', `${groups}/${id}`, token),
    deleteGroup: (token: string, id: string) => request<void>('DELETE', `${groups}/${id}`, token),
    addGroupMember: (token: string, id: string, accountId: string) =>
        request<void>('POST', `${groups}/${id}/members`, token, {accountId}),
    removeGroupMember: (token: string, id: string, memberId: string) =>
        request<void>('DELETE', `${groups}/${id}/members/${memberId}`, token),

    listMovies: (token: string, filters: MovieFilters = {}) =>
        request<MovieList>('GET', `${cinemareg}/movies${query({
            status: filters.status,
            genre: filters.genre,
            q: filters.q,
            min_rating: filters.minRating,
            sort: filters.sort,
            order: filters.order,
            limit: filters.limit,
            offset: filters.offset,
        })}`, token),
    suggestMovies: (token: string, q: string) =>
        request<SuggestionList>('GET', `${cinemareg}/movies/suggest${query({q})}`, token),
    addMovie: (token: string, movie: MovieCreate) => request<Movie>('POST', `${cinemareg}/movies`, token, movie),
    getMovie: (token: string, id: string) => request<Movie>('GET', `${cinemareg}/movies/${id}`, token),
    updateMovie: (token: string, id: string, patch: MovieUpdate) =>
        request<Movie>('PATCH', `${cinemareg}/movies/${id}`, token, patch),
    deleteMovie: (token: string, id: string) => request<void>('DELETE', `${cinemareg}/movies/${id}`, token),
    recommendMovie: (token: string, movieId: string, accountIds: string[]) =>
        request<void>('POST', `${cinemareg}/movies/${movieId}/recommendations`, token, {accountIds}),

    addNote: (token: string, movieId: string, body: string) =>
        request<Note>('POST', `${cinemareg}/movies/${movieId}/notes`, token, {body}),
    updateNote: (token: string, movieId: string, noteId: string, body: string) =>
        request<Note>('PATCH', `${cinemareg}/movies/${movieId}/notes/${noteId}`, token, {body}),
    deleteNote: (token: string, movieId: string, noteId: string) =>
        request<void>('DELETE', `${cinemareg}/movies/${movieId}/notes/${noteId}`, token),

    addWatchLink: (token: string, movieId: string, link: WatchLinkCreate) =>
        request<WatchLink>('POST', `${cinemareg}/movies/${movieId}/links`, token, link),
    updateWatchLink: (token: string, movieId: string, linkId: string, patch: WatchLinkUpdate) =>
        request<WatchLink>('PATCH', `${cinemareg}/movies/${movieId}/links/${linkId}`, token, patch),
    deleteWatchLink: (token: string, movieId: string, linkId: string) =>
        request<void>('DELETE', `${cinemareg}/movies/${movieId}/links/${linkId}`, token),

    getCatalogStats: (token: string) => request<CatalogStats>('GET', `${cinemareg}/stats`, token),

    getExplorerStats: (token: string) => request<ExplorerStats>('GET', `${explorer}/stats/me`, token),
    getExplorerOverview: (token: string) => request<OverviewStats>('GET', `${explorer}/stats/overview`, token),
    getExplorerLeaderboard: (token: string, limit = 20) =>
        request<{ items: LeaderboardEntry[] }>('GET', `${explorer}/leaderboard${query({limit})}`, token),

    listProducts: (token: string) => request<Product[]>('GET', `${appreg}/products`, token),
}
