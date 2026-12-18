function Sidebar({ role, currentView, onNavigate }) {
  const isOwner = role === 'OWNER'
  const items = [
    { id: 'overview', icon: '⌂', label: 'Overview' },
    { id: 'properties', icon: '▦', label: 'Properties' },
    { id: 'tenants', icon: '♙', label: isOwner ? 'Tenants' : 'My Rental' },
    { id: 'maintenance', icon: '⚙', label: 'Maintenance' },
    { id: 'payments', icon: '$', label: 'Payments' },
    { id: 'inspections', icon: '✓', label: 'Inspections' },
    { id: 'twin3d', icon: '❖', label: '3D Twin' },
  ]

  return (
    <aside className="sidebar">
      <button
        className="brand brand-button"
        onClick={() => onNavigate('overview')}
        type="button"
        aria-label="RentSync home"
      >
        <span className="brand-mark" aria-hidden="true">
          r
        </span>
        <span>
          rent<span className="brand-accent">sync</span>
        </span>
      </button>

      <p className="nav-label">Workspace</p>
      <nav className="primary-nav" aria-label="Main navigation">
        {items.map(({ id, icon, label }) => (
          <button
            aria-current={currentView === id ? 'page' : undefined}
            className="nav-item nav-item-button"
            key={id}
            onClick={() => onNavigate(id)}
            type="button"
          >
            <span aria-hidden="true" className="nav-icon">
              {icon}
            </span>
            {label}
          </button>
        ))}
      </nav>

      <div className="sidebar-spacer" />
      <div className="workspace-card">
        <strong>{isOwner ? 'Owner Workspace' : 'Tenant Portal'}</strong>
        <span>Propcare NW · RentSync</span>
      </div>
    </aside>
  )
}

export default Sidebar
