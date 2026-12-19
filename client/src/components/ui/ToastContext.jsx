import { useCallback, useState } from 'react'
import { CloseIcon } from '../icons/Icons.jsx'
import { ToastContext } from './toast.js'

let toastSeq = 0

export function ToastProvider({ children }) {
  const [toasts, setToasts] = useState([])

  const dismiss = useCallback((id) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const showToast = useCallback((message, type = 'success') => {
    if (!message) return
    const id = ++toastSeq
    setToasts((prev) => [...prev.slice(-3), { id, message, type }])
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 4200)
  }, [])

  return (
    <ToastContext.Provider value={{ showToast }}>
      {children}
      <div aria-live="polite" aria-label="Status notifications" className="toast-stack" role="region">
        {toasts.map((t) => (
          <div className={`toast toast-${t.type}`} key={t.id} role="status">
            <span>{t.message}</span>
            <button
              aria-label="Dismiss notification"
              className="toast-close"
              onClick={() => dismiss(t.id)}
              type="button"
            >
              <CloseIcon size={14} />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}
