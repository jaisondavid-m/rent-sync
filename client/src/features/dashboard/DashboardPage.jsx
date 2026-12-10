const metrics = [
  { label: 'Total properties', value: '—', caption: 'Portfolio overview' },
  { label: 'Occupied units', value: '—', caption: 'Occupancy summary' },
  { label: 'Rent collected', value: '—', caption: 'Current period' },
  { label: 'Open maintenance', value: '—', caption: 'Items needing attention' },
]

const properties = [
  { name: 'Property name', address: 'Street address', units: '—', status: 'Active' },
  { name: 'Property name', address: 'Street address', units: '—', status: 'Active' },
  { name: 'Property name', address: 'Street address', units: '—', status: 'Active' },
]

const activity = [
  { icon: '↗', title: 'Recent activity item', detail: 'Activity details · Just now' },
  { icon: '▤', title: 'Recent activity item', detail: 'Activity details · Earlier today' },
  { icon: '✓', title: 'Recent activity item', detail: 'Activity details · Yesterday' },
]

function DashboardPage() {
  return (
    <>
      <section className="page-heading" aria-labelledby="page-title">
        <div>
          <p className="eyebrow">Portfolio</p>
          <h1 id="page-title">Overview</h1>
          <p>A clear snapshot of your rental portfolio.</p>
        </div>
        <span className="date-label">Dashboard template</span>
      </section>

      <section aria-label="Portfolio summary" className="metric-grid">
        {metrics.map(({ label, value, caption }) => (
          <article className="metric-card" key={label}>
            <span className="metric-label">{label}</span>
            <strong className="metric-value">{value}</strong>
            <span className="metric-caption">{caption}</span>
          </article>
        ))}
      </section>

      <div className="dashboard-grid">
        <section aria-labelledby="properties-title" className="panel" id="properties">
          <div className="panel-heading">
            <div>
              <h2 id="properties-title">Properties</h2>
              <p>Your portfolio at a glance</p>
            </div>
            <a className="text-link" href="#properties">
              View all
            </a>
          </div>
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">PROPERTY</th>
                  <th scope="col">UNITS</th>
                  <th scope="col">STATUS</th>
                </tr>
              </thead>
              <tbody>
                {properties.map(({ name, address, units, status }, index) => (
                  <tr key={`${name}-${index}`}>
                    <td>
                      <span className="property-name">{name}</span>
                      <br />
                      {address}
                    </td>
                    <td>{units}</td>
                    <td>
                      <span className="status-pill">
                        <span aria-hidden="true" className="status-dot" />
                        {status}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section aria-labelledby="activity-title" className="panel">
          <div className="panel-heading">
            <div>
              <h2 id="activity-title">Recent activity</h2>
              <p>Updates from your workspace</p>
            </div>
          </div>
          <div className="activity-list">
            {activity.map(({ icon, title, detail }) => (
              <div className="activity-item" key={`${title}-${detail}`}>
                <span aria-hidden="true" className="activity-marker">
                  {icon}
                </span>
                <div className="activity-copy">
                  <strong>{title}</strong>
                  <span>{detail}</span>
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>
    </>
  )
}

export default DashboardPage
