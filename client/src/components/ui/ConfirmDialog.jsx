import { useEffect } from 'react'

function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  destructive = false,
  busy = false,
  onConfirm,
  onCancel,
}) {
  useEffect(() => {
    if (!open) return
    function onKeyDown(event) {
      if (event.key === 'Escape' && !busy) {
        onCancel?.()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [open, busy, onCancel])

  if (!open) return null

  return (
    <div
      className="modal-backdrop"
      onClick={() => {
        if (!busy) onCancel?.()
      }}
    >
      <div
        aria-describedby="confirm-dialog-message"
        aria-labelledby="confirm-dialog-title"
        aria-modal="true"
        className="modal-dialog"
        onClick={(e) => e.stopPropagation()}
        role="dialog"
      >
        <h3 id="confirm-dialog-title">{title}</h3>
        <p className="muted-copy" id="confirm-dialog-message">
          {message}
        </p>
        <div className="form-actions" style={{ marginTop: 18 }}>
          <button className="btn-secondary" disabled={busy} onClick={onCancel} type="button">
            {cancelLabel}
          </button>
          <button
            autoFocus
            className={destructive ? 'btn-danger' : 'btn-primary'}
            disabled={busy}
            onClick={onConfirm}
            type="button"
          >
            {busy ? 'Working…' : confirmLabel}
          </button>
        </div>
      </div>
    </div>
  )
}

export default ConfirmDialog
