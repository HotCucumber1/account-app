import {Navigate, Route, Routes} from 'react-router-dom'
import {AdminRoute} from './AdminRoute'
import {Layout} from './components/Layout'
import {ProtectedRoute} from './ProtectedRoute'
import {CabinetPage} from './pages/CabinetPage'
import {GroupsPage} from './pages/GroupsPage'
import {LoginPage} from './pages/LoginPage'
import {MoviePage} from './pages/MoviePage'
import {MoviesPage} from './pages/MoviesPage'
import {ProductPage} from './pages/ProductPage'
import {RegisterPage} from './pages/RegisterPage'
import {RolesPage} from './pages/RolesPage'
import {SharePage} from './pages/SharePage'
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

export function App() {
    return (
        <Routes>
            <Route path="/login" element={<div className="container"><LoginPage/></div>}/>
            <Route path="/register" element={<div className="container"><RegisterPage/></div>}/>
            <Route path="/" element={guarded(<Layout><CabinetPage/></Layout>)}/>
            <Route path="/product" element={guarded(<ProductPage/>)}/>
            <Route path="/cinemareg" element={guarded(<Layout><MoviesPage/></Layout>)}/>
            <Route path="/cinemareg/movies/:movieId" element={guarded(<Layout><MoviePage/></Layout>)}/>
            <Route path="/users" element={adminGuarded(<UsersPage/>)}/>
            <Route path="/groups" element={adminGuarded(<GroupsPage/>)}/>
            <Route path="/roles" element={adminGuarded(<RolesPage/>)}/>
            <Route path="/share" element={adminGuarded(<SharePage/>)}/>
            <Route path="*" element={<Navigate to="/" replace/>}/>
        </Routes>
    )
}
