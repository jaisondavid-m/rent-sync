function Topbar() {
  return (
    <header className="topbar">
      <div className="breadcrumbs">
        Workspace <span aria-hidden="true">/</span> <strong>Overview</strong>
      </div>
      <div className="topbar-actions">
        <button aria-label="Notifications" className="icon-button" type="button">
          ♧
        </button>
        <span aria-label="Account: Alex Morgan" className="avatar" role="img">
          AM
        </span>
      </div>
    </header>
  )
}

export default Topbar
