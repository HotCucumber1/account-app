import {StrictMode} from 'react'
import {createRoot} from 'react-dom/client'
import {BrowserRouter} from 'react-router-dom'
import {AdminProvider} from './admin'
import {App} from './App'
import {AuthProvider} from './auth'
import {ToastProvider} from './toast'
import './styles.css'

createRoot(document.getElementById('root')!).render(
    <StrictMode>
        <BrowserRouter>
            <AuthProvider>
                <AdminProvider>
                    <ToastProvider>
                        <App/>
                    </ToastProvider>
                </AdminProvider>
            </AuthProvider>
        </BrowserRouter>
    </StrictMode>,
)
