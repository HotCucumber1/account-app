import {ReactNode} from 'react'
import {Link, NavLink, useNavigate} from 'react-router-dom'
import {useAuth} from '../auth'
import {useAdmin} from '../admin'
import {errorMessage, useToast} from '../toast'
import {CompassIcon, FilmIcon, GroupsIcon, HomeIcon, LogoutIcon, RolesIcon, UsersIcon} from '../icons'

const nav = [
    {to: '/', label: 'Профиль', icon: HomeIcon, end: true},
    {to: '/groups', label: 'Группы', icon: GroupsIcon},
    {to: '/roles', label: 'Роли и права', icon: RolesIcon},
    {to: '/users', label: 'Пользователи', icon: UsersIcon},
    {to: '/cinemareg', label: 'Кино', icon: FilmIcon},
    {to: '/explorer', label: 'Исследователь', icon: CompassIcon},
    {to: '/product', label: 'Молодец!', icon: FilmIcon, href: true},
]

// Каркас приложения: сайдбар с навигацией и топбар с профилем.
export function Layout({children}: { children: ReactNode }) {
    const {token, account, logout} = useAuth()
    const {isAdmin} = useAdmin()
    const {toast} = useToast()
    const navigate = useNavigate()

    if (!token) {
        return null
    }

    async function signOut() {
        try {
            await logout()
            toast('Вы вышли из аккаунта')
        } catch (error) {
            toast(errorMessage(error), 'error')
        }
        navigate('/login', {replace: true})
    }

    return (
        <div className="shell">
            <aside className="sidebar">
                <Link to="/" className="brand">
                    <span className="brand-mark">A</span>
                    <span className="brand-name">Account Console</span>
                </Link>
                <nav className="side-nav">
                    {nav.map(({to, label, icon: Icon, end, href}) =>
                        href ? (
                            <a key={to} className="nav-link" href={to}>
                                <Icon/>
                                <span>{label}</span>
                            </a>
                        ) : (
                            <NavLink
                                key={to}
                                to={to}
                                end={end}
                                className={({isActive}) => `nav-link${isActive ? ' active' : ''}`}
                            >
                                <Icon/>
                                <span>{label}</span>
                            </NavLink>
                        )
                    )}
                </nav>
                <div className="sidebar-foot">
                    {isAdmin ? <span className="badge">access.admin</span> : null}
                </div>
            </aside>

            <div className="content">
                <header className="topbar">
                    <span className="whoami">
                        {account ? `${account.name} · ${account.email}` : ''}
                    </span>
                    <button className="btn ghost" onClick={() => void signOut()}>
                        <LogoutIcon/>
                        Выйти
                    </button>
                </header>
                <main className="page">{children}</main>
            </div>
        </div>
    )
}
