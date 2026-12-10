function Topbar({ user, onLogout }) {
  const initials = user.fullName
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0])
    .join('')
    .toUpperCase()

  return (
    <header className="topbar">
      <div className="breadcrumbs">
        Workspace <span aria-hidden="true">/</span> <strong>Overview</strong>
      </div>
      <div className="topbar-actions">
        <span className="topbar-user-name">{user.fullName}</span>
        <span aria-label={`Account: ${user.fullName}`} className="avatar" role="img">
          {initials}
        </span>
        <button className="logout-button" onClick={onLogout} type="button">Sign out</button>
      </div>
    </header>
  )
}

export default Topbar
