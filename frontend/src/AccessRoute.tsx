import {ReactNode, useEffect, useState} from 'react'
import {ApiError} from './api'
import {useAuth} from './auth'
import {ForbiddenCard} from './ForbiddenCard'

// Клиентская проверка права для страницы: серверная — интерцепторы gateway на API-роутах.
// Право проверяется пробным запросом к защищённому API: 403 — права нет.
export function AccessRoute({
    check,
    description,
    children,
}: {
    check: (token: string) => Promise<unknown>
    description: ReactNode
    children: ReactNode
}) {
    const {token, handleError} = useAuth()
    const [forbidden, setForbidden] = useState<boolean | null>(null)

    useEffect(() => {
        if (!token) return
        let cancelled = false
        setForbidden(null)
        check(token)
            .then(() => {
                if (!cancelled) setForbidden(false)
            })
            .catch((error: unknown) => {
                if (cancelled) return
                handleError(error)
                if (error instanceof ApiError && error.status === 403) {
                    setForbidden(true)
                } else {
                    // Сеть или сервис недоступны: показываем страницу, ошибку отдаст API.
                    setForbidden(false)
                }
            })
        return () => {
            cancelled = true
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [token])

    if (forbidden === null) {
        return (
            <div className="center-page">
                <span className="spinner"/>
            </div>
        )
    }
    if (forbidden) {
        return <ForbiddenCard description={description}/>
    }
    return <>{children}</>
}
