import { useEffect, useRef, useState } from 'react'
import { apiRequest } from '../../shared/api/client.js'
import { BellIcon, MenuIcon } from '../icons/Icons.jsx'

const VIEW_TITLES = {
  overview: 'Overview',
  properties: 'Properties',
  tenants: 'Tenants',
  maintenance: 'Maintenance',
  vendors: 'Vendors & Contractors',
  payments: 'Payments',
  twin3d: '3D Property Twin',
  inspections: 'Inspections',
  'ai-inspector': 'AI Inspector',
}

function Topbar({ user, currentView, onLogout, onToggleMenu, menuOpen }) {
  const [notifOpen, setNotifOpen] = useState(false)
  const [accountOpen, setAccountOpen] = useState(false)
  const [notifications, setNotifications] = useState([])
  const [unreadCount, setUnreadCount] = useState(0)
  const actionsRef = useRef(null)

  useEffect(() => {
    let active = true
    function fetchNotifications() {
      if (document.visibilityState === 'hidden') return
      apiRequest('/notifications')
        .then((res) => {
          if (!active) return
          setNotifications(res.notifications || [])
          setUnreadCount(res.unreadCount || 0)
        })
        .catch(() => {})
    }
    fetchNotifications()
    const timer = setInterval(fetchNotifications, 30000)
    return () => {
      active = false
      clearInterval(timer)
    }
  }, [])

  useEffect(() => {
    if (!notifOpen && !accountOpen) return
    function onPointerDown(e) {
      if (actionsRef.current && !actionsRef.current.contains(e.target)) {
        setNotifOpen(false)
        setAccountOpen(false)
      }
    }
    function onKeyDown(e) {
      if (e.key === 'Escape') {
        setNotifOpen(false)
        setAccountOpen(false)
      }
    }
    window.addEventListener('pointerdown', onPointerDown)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      window.removeEventListener('pointerdown', onPointerDown)
      window.removeEventListener('keydown', onKeyDown)
    }
  }, [notifOpen, accountOpen])

  async function markRead(id) {
    await apiRequest(`/notifications/${id}/read`, { method: 'PATCH' }).catch(() => {})
    setNotifications((list) => list.map((n) => (n.id === id ? { ...n, isRead: true } : n)))
    setUnreadCount((c) => Math.max(0, c - 1))
  }

  async function markAllRead() {
    await apiRequest('/notifications/read-all', { method: 'POST', body: {} }).catch(() => {})
    setNotifications((list) => list.map((n) => ({ ...n, isRead: true })))
    setUnreadCount(0)
  }

  const initials = user.fullName
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0])
    .join('')
    .toUpperCase()

  const shortName = user.fullName.replace(/\s*\([^)]*\)\s*/g, '').trim()
  const roleLabel =
    user.role === 'OWNER' ? 'Property Owner' : user.role === 'CONTRACTOR' ? 'Contractor' : 'Tenant'

  return (
    <header className="topbar">
      <div className="topbar-left">
        <button
          aria-expanded={menuOpen}
          aria-label="Open navigation menu"
          className="hamburger-button"
          onClick={onToggleMenu}
          type="button"
        >
          <MenuIcon size={18} />
        </button>
        <div className="breadcrumbs">
          <span className="breadcrumbs-root">
            Workspace <span aria-hidden="true">/</span>
          </span>{' '}
          <strong>{VIEW_TITLES[currentView] || 'Overview'}</strong>
        </div>
      </div>

      <div className="topbar-actions" ref={actionsRef}>
        <div className="notif-wrap">
          <button
            aria-expanded={notifOpen}
            aria-label={`Notifications (${unreadCount} unread)`}
            className="notif-button"
            onClick={() => {
              setNotifOpen((v) => !v)
              setAccountOpen(false)
            }}
            type="button"
          >
            <BellIcon size={16} />
            {unreadCount > 0 ? <span className="notif-badge">{unreadCount}</span> : null}
          </button>

          {notifOpen ? (
            <div className="notif-popover" role="region" aria-label="Notifications">
              <div className="notif-popover-head">
                <strong>Notifications</strong>
                {unreadCount > 0 ? (
                  <button className="btn-link" onClick={markAllRead} type="button">
                    Mark all read
                  </button>
                ) : null}
              </div>
              {notifications.length === 0 ? (
                <p className="muted-copy" style={{ padding: 12, margin: 0 }}>
                  You are all caught up.
                </p>
              ) : (
                <div className="notif-list">
                  {notifications.slice(0, 10).map((n) => (
                    <button
                      className={`notif-item ${n.isRead ? '' : 'is-unread'}`}
                      key={n.id}
                      onClick={() => markRead(n.id)}
                      type="button"
                    >
                      <strong>{n.title}</strong>
                      <span>{n.body}</span>
                    </button>
                  ))}
                </div>
              )}
            </div>
          ) : null}
        </div>

        <div className="account-wrap">
          <button
            aria-expanded={accountOpen}
            aria-label="Account menu"
            className="account-trigger"
            onClick={() => {
              setAccountOpen((v) => !v)
              setNotifOpen(false)
            }}
            type="button"
          >
            <span aria-hidden="true" className="avatar">
              {initials}
            </span>
            <span className="account-trigger-name">{shortName}</span>
            <span aria-hidden="true" className="account-caret">
              ▾
            </span>
          </button>

          {accountOpen ? (
            <div className="account-popover" role="menu" aria-label="Account options">
              <div className="account-popover-header">
                <strong>{user.fullName}</strong>
                <span>{user.email}</span>
                <span className="role-pill" style={{ width: 'fit-content', marginTop: 4 }}>
                  {roleLabel}
                </span>
              </div>
              <button className="account-signout-item" onClick={onLogout} role="menuitem" type="button">
                Sign out
              </button>
            </div>
          ) : null}
        </div>
      </div>
    </header>
  )
}

export default Topbar
