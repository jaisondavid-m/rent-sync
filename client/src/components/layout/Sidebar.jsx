import {
  BuildingIcon,
  ClipboardCheckIcon,
  CloseIcon,
  CubeIcon,
  DashboardIcon,
  RupeeIcon,
  UsersIcon,
  WrenchIcon,
} from '../icons/Icons.jsx'

function Sidebar({ role, currentView, onNavigate, isOpen = false, onClose }) {
  const isOwner = role === 'OWNER'
  const isContractor = role === 'CONTRACTOR'
  const items = isContractor
    ? [
        { id: 'vendors', Icon: DashboardIcon, label: 'Contractor Hub' },
        { id: 'maintenance', Icon: WrenchIcon, label: 'Work Orders' },
      ]
    : [
        { id: 'overview', Icon: DashboardIcon, label: 'Overview' },
        { id: 'properties', Icon: BuildingIcon, label: 'Properties' },
        { id: 'tenants', Icon: UsersIcon, label: isOwner ? 'Tenants' : 'My Rental' },
        { id: 'maintenance', Icon: WrenchIcon, label: 'Maintenance' },
        ...(isOwner ? [{ id: 'vendors', Icon: ClipboardCheckIcon, label: 'Vendors' }] : []),
        { id: 'payments', Icon: RupeeIcon, label: 'Payments' },
        { id: 'inspections', Icon: ClipboardCheckIcon, label: 'Inspections' },
        { id: 'ai-inspector', Icon: CubeIcon, label: 'AI Inspector' },
        { id: 'twin3d', Icon: CubeIcon, label: '3D Twin' },
      ]

  return (
    <>
      {isOpen ? (
        <div
          aria-hidden="true"
          className="sidebar-backdrop"
          onClick={onClose}
        />
      ) : null}
      <aside className={`sidebar ${isOpen ? 'is-open' : ''}`} aria-label="Sidebar navigation">
        <div className="sidebar-top-row">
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
          <button
            aria-label="Close navigation menu"
            className="mobile-close-button"
            onClick={onClose}
            type="button"
          >
            <CloseIcon size={18} />
          </button>
        </div>

      <p className="nav-label">Workspace</p>
      <nav className="primary-nav" aria-label="Main navigation">
        {items.map(({ id, Icon, label }) => (
          <button
            aria-current={currentView === id ? 'page' : undefined}
            className="nav-item nav-item-button"
            key={id}
            onClick={() => onNavigate(id)}
            type="button"
          >
            <span aria-hidden="true" className="nav-icon">
              <Icon size={16} />
            </span>
            {label}
          </button>
        ))}
      </nav>

      <div className="sidebar-spacer" />
      <div className="workspace-card">
        <strong>{isOwner ? 'Owner Workspace' : isContractor ? 'Contractor Portal' : 'Tenant Portal'}</strong>
        <span>Propcare NW · RentSync</span>
      </div>
    </aside>
    </>
  )
}

export default Sidebar
