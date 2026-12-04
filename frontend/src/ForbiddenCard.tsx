import {ReactNode} from 'react'
import {Link} from 'react-router-dom'

// Карточка «недостаточно прав», общий вид для AdminRoute и AccessRoute.
export function ForbiddenCard({description}: { description: ReactNode }) {
    return (
        <div className="center-page">
            <div className="card forbidden">
                <p className="forbidden-code">403</p>
                <h1>Недостаточно прав</h1>
                <p className="muted">{description}</p>
                <Link className="btn" to="/">
                    Вернуться в профиль
                </Link>
            </div>
        </div>
    )
}
