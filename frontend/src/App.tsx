import {Navigate, Route, Routes} from 'react-router-dom'
import {AccessRoute} from './AccessRoute'
import {AdminRoute} from './AdminRoute'
import {api} from './api'
import {Layout} from './components/Layout'
import {ProtectedRoute} from './ProtectedRoute'
import {CabinetPage} from './pages/CabinetPage'
import {ExplorerPage} from './pages/ExplorerPage'
import {GroupsPage} from './pages/GroupsPage'
import {LoginPage} from './pages/LoginPage'
import {MoviePage} from './pages/MoviePage'
import {MoviesPage} from './pages/MoviesPage'
import {ProductPage} from './pages/ProductPage'
import {RegisterPage} from './pages/RegisterPage'
import {RolesPage} from './pages/RolesPage'
import {UsersPage} from './pages/UsersPage'

function guarded(element: React.ReactElement) {
    return <ProtectedRoute>{element}</ProtectedRoute>
}

function adminGuarded(element: React.ReactElement) {
    return guarded(
        <AdminRoute>
            <Layout>{element}</Layout>
        </AdminRoute>,
    )
}

const cinemaregAccess = (
    <>
        Раздел доступен пользователям с правом <code>module.cinemareg:access</code>.
    </>
)

const explorerAccess = (
    <>
        Раздел доступен пользователям с правом <code>module.explorer:access</code>.
    </>
)

export function App() {
    return (
        <Routes>
            <Route path="/login" element={<div className="container"><LoginPage/></div>}/>
            <Route path="/register" element={<div className="container"><RegisterPage/></div>}/>
            <Route path="/" element={guarded(<Layout><CabinetPage/></Layout>)}/>
            <Route path="/product" element={guarded(<ProductPage/>)}/>
            <Route
                path="/cinemareg"
                element={guarded(
                    <Layout>
                        <AccessRoute check={(token) => api.getCatalogStats(token)} description={cinemaregAccess}>
                            <MoviesPage/>
                        </AccessRoute>
                    </Layout>,
                )}
            />
            <Route
                path="/cinemareg/movies/:movieId"
                element={guarded(
                    <Layout>
                        <AccessRoute check={(token) => api.getCatalogStats(token)} description={cinemaregAccess}>
                            <MoviePage/>
                        </AccessRoute>
                    </Layout>,
                )}
            />
            <Route
                path="/explorer"
                element={guarded(
                    <Layout>
                        <AccessRoute check={(token) => api.getExplorerOverview(token)} description={explorerAccess}>
                            <ExplorerPage/>
                        </AccessRoute>
                    </Layout>,
                )}
            />
            <Route path="/users" element={adminGuarded(<UsersPage/>)}/>
            <Route path="/groups" element={adminGuarded(<GroupsPage/>)}/>
            <Route path="/roles" element={adminGuarded(<RolesPage/>)}/>
            <Route path="*" element={<Navigate to="/" replace/>}/>
        </Routes>
    )
}
