import {ReactNode} from 'react'
import {Link} from 'react-router-dom'
import {useAdmin} from './admin'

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
            <div className="center-page">
                <div className="card forbidden">
                    <p className="forbidden-code">403</p>
                    <h1>Недостаточно прав</h1>
                    <p className="muted">
                        Раздел доступен только администраторам с правом <code>access.admin</code>.
                    </p>
                    <Link className="btn" to="/">
                        Вернуться в профиль
                    </Link>
                </div>
            </div>
        )
    }
    return <>{children}</>
}
