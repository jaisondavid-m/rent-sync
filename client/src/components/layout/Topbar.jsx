import { useEffect, useState } from 'react'
import { apiRequest } from '../../shared/api/client.js'
import { BellIcon, MenuIcon } from '../icons/Icons.jsx'

const VIEW_TITLES = {
  overview: 'Overview',
  properties: 'Properties',
  tenants: 'Tenants',
  maintenance: 'Maintenance',
  payments: 'Payments',
  twin3d: '3D Property Twin',
  inspections: 'Inspections',
}

function Topbar({ user, currentView, onLogout, onToggleMenu, menuOpen }) {
  const [open, setOpen] = useState(false)
  const [notifications, setNotifications] = useState([])
  const [unreadCount, setUnreadCount] = useState(0)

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

  const roleLabel = user.role === 'OWNER' ? 'Owner' : 'Tenant'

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
          <span className="breadcrumbs-root">Workspace <span aria-hidden="true">/</span></span> <strong>{VIEW_TITLES[currentView] || 'Overview'}</strong>
        </div>
      </div>
      <div className="topbar-actions">
        <div className="notif-wrap">
          <button
            aria-label={`Notifications (${unreadCount} unread)`}
            className="notif-button"
            onClick={() => setOpen((v) => !v)}
            type="button"
          >
            <BellIcon size={16} />
            {unreadCount > 0 ? <span className="notif-badge">{unreadCount}</span> : null}
          </button>
          {open ? (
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
                <p className="muted-copy" style={{ padding: 12, margin: 0 }}>You are all caught up.</p>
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
        <span className="role-pill">{roleLabel}</span>
        <span className="topbar-user-name">{user.fullName}</span>
        <span aria-label={`Account: ${user.fullName}`} className="avatar" role="img">
          {initials}
        </span>
        <button className="logout-button" onClick={onLogout} type="button">
          Sign out
        </button>
      </div>
    </header>
  )
}

export default Topbar
