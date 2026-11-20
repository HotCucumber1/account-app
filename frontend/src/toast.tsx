import {createContext, ReactNode, useCallback, useContext, useMemo, useState} from 'react'

type ToastKind = 'success' | 'error'

type ToastItem = {
    id: number
    kind: ToastKind
    text: string
}

type ToastState = {
    toast: (text: string, kind?: ToastKind) => void
}

const ToastContext = createContext<ToastState | null>(null)

let nextId = 0

export function ToastProvider({children}: { children: ReactNode }) {
    const [items, setItems] = useState<ToastItem[]>([])

    const toast = useCallback((text: string, kind: ToastKind = 'success') => {
        const id = nextId++
        setItems((current) => [...current, {id, kind, text}])
        setTimeout(() => {
            setItems((current) => current.filter((item) => item.id !== id))
        }, 4000)
    }, [])

    const value = useMemo(() => ({toast}), [toast])

    return (
        <ToastContext.Provider value={value}>
            {children}
            <div className="toast-stack" aria-live="polite">
                {items.map((item) => (
                    <div key={item.id} className={`toast toast-${item.kind}`}>
                        {item.text}
                    </div>
                ))}
            </div>
        </ToastContext.Provider>
    )
}

export function useToast(): ToastState {
    const context = useContext(ToastContext)
    if (!context) {
        throw new Error('useToast must be used inside ToastProvider')
    }
    return context
}

export function errorMessage(error: unknown): string {
    if (error instanceof Error) {
        return error.message
    }
    return String(error)
}
