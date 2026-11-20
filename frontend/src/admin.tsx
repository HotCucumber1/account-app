import {createContext, ReactNode, useContext, useEffect, useMemo, useState} from 'react'
import {api, ApiError} from './api'
import {useAuth} from './auth'

type AdminState = {
    // null: право ещё проверяется, false: права access.admin нет, true: админ.
    isAdmin: boolean | null
}

const AdminContext = createContext<AdminState | null>(null)

// Право access.admin проверяется запросом списка ролей: access-интерцептор
// на этом эндпоинте отвечает 403 всем, у кого права нет.
export function AdminProvider({children}: { children: ReactNode }) {
    const {token, handleError} = useAuth()
    const [isAdmin, setIsAdmin] = useState<boolean | null>(null)

    useEffect(() => {
        if (!token) {
            setIsAdmin(null)
            return
        }
        let cancelled = false
        api
            .listRoles(token)
            .then(() => {
                if (!cancelled) setIsAdmin(true)
            })
            .catch((error: unknown) => {
                if (cancelled) return
                handleError(error)
                if (error instanceof ApiError && error.status === 403) {
                    setIsAdmin(false)
                } else {
                    // Сеть или сервис недоступны: считаем, что прав нет, страницы всё равно защищены gateway.
                    setIsAdmin(false)
                }
            })
        return () => {
            cancelled = true
        }
    }, [token, handleError])

    const value = useMemo(() => ({isAdmin}), [isAdmin])
    return <AdminContext.Provider value={value}>{children}</AdminContext.Provider>
}

export function useAdmin(): AdminState {
    const context = useContext(AdminContext)
    if (!context) {
        throw new Error('useAdmin must be used inside AdminProvider')
    }
    return context
}
