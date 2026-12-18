const VIEW_TITLES = {
  overview: 'Overview',
  properties: 'Properties',
  tenants: 'Tenants',
  maintenance: 'Maintenance',
  payments: 'Payments',
  twin3d: '3D Property Twin',
  inspections: 'Inspections',
}

function Topbar({ user, currentView, onLogout }) {
  const initials = user.fullName
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0])
    .join('')
    .toUpperCase()

  const roleLabel = user.role === 'OWNER' ? 'Owner' : 'Tenant'

  return (
    <header className="topbar">
      <div className="breadcrumbs">
        Workspace <span aria-hidden="true">/</span> <strong>{VIEW_TITLES[currentView] || 'Overview'}</strong>
      </div>
      <div className="topbar-actions">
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
