import {ReactNode} from 'react'
import {useAdmin} from './admin'
import {ForbiddenCard} from './ForbiddenCard'

// Клиентская защита админ-страниц: серверная — интерцепторы gateway на роуте.
export function AdminRoute({children}: { children: ReactNode }) {
    const {isAdmin} = useAdmin()

    if (isAdmin === null) {
        return (
            <div className="center-page">
                <span className="spinner"/>
            </div>
        )
    }
    if (!isAdmin) {
        return (
            <ForbiddenCard
                description={
                    <>
                        Раздел доступен только администраторам с правом <code>access.admin</code>.
                    </>
                }
            />
        )
    }
    return <>{children}</>
}
