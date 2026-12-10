const navigationItems = [
  { icon: '⌂', label: 'Overview', href: '#overview', current: true },
  { icon: '▦', label: 'Properties', href: '#properties' },
  { icon: '♙', label: 'Tenants' },
  { icon: '$', label: 'Payments' },
]

function Sidebar() {
  return (
    <aside className="sidebar">
      <a className="brand" href="#overview" aria-label="RentSync home">
        <span className="brand-mark" aria-hidden="true">
          r
        </span>
        <span>
          rent<span className="brand-accent">sync</span>
        </span>
      </a>

      <p className="nav-label">Workspace</p>
      <nav className="primary-nav" aria-label="Main navigation">
        {navigationItems.map(({ icon, label, href, current }) => (
          href ? (
            <a
              aria-current={current ? 'page' : undefined}
              className="nav-item"
              href={href}
              key={label}
            >
              <span aria-hidden="true" className="nav-icon">
                {icon}
              </span>
              {label}
            </a>
          ) : (
            <span aria-disabled="true" className="nav-item nav-item-disabled" key={label}>
              <span aria-hidden="true" className="nav-icon">
                {icon}
              </span>
              {label}
            </span>
          )
        ))}
      </nav>

      <div className="sidebar-spacer" />
      <div className="workspace-card">
        <strong>Workspace</strong>
        <span>Property management</span>
      </div>
    </aside>
  )
}

export default Sidebar
