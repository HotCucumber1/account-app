import {defineConfig} from 'vite'
import react from '@vitejs/plugin-react'

// API доступен только через gateway: все /<module>/api проксируются на него.
const gateway = process.env.GATEWAY_URL ?? 'http://localhost:80'
const proxy = {
    '/auth/api': {target: gateway, changeOrigin: true},
    '/account/api': {target: gateway, changeOrigin: true},
    '/access/api': {target: gateway, changeOrigin: true},
    '/group/api': {target: gateway, changeOrigin: true},
    '/appreg/api': {target: gateway, changeOrigin: true},
    '/cinemareg/api': {target: gateway, changeOrigin: true},
    '/explorer/api': {target: gateway, changeOrigin: true},
}

export default defineConfig({
    plugins: [react()],
    server: {port: 5173, proxy},
    preview: {port: 4173, proxy},
})
