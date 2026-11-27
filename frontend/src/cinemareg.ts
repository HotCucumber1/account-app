import {LinkKind, WatchStatus} from './api'

// Подписи и стили статусов просмотра, общие для страниц кинорегистра.
export const watchStatuses: WatchStatus[] = ['planned', 'watching', 'watched', 'dropped']

export const statusLabels: Record<WatchStatus, string> = {
    planned: 'Запланирован',
    watching: 'Смотрю',
    watched: 'Просмотрен',
    dropped: 'Брошен',
}

export const statusClasses: Record<WatchStatus, string> = {
    planned: 'planned',
    watching: 'watching',
    watched: 'watched',
    dropped: 'dropped',
}

export const linkKinds: LinkKind[] = ['streaming', 'download', 'trailer', 'other']

export const linkKindLabels: Record<LinkKind, string> = {
    streaming: 'Стриминг',
    download: 'Загрузка',
    trailer: 'Трейлер',
    other: 'Другое',
}

export function parseGenres(text: string): string[] {
    return text
        .split(',')
        .map((genre) => genre.trim())
        .filter(Boolean)
}

export function formatGenres(genres: string[] | undefined): string {
    return (genres ?? []).join(', ')
}
