import { useEffect, useState } from 'react'
import { WrenchIcon } from '../../components/icons/Icons.jsx'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

function DashboardPage({ user, onNavigate, onOpenProperty3D }) {
  const isOwner = user.role === 'OWNER'
  const [data, setData] = useState(null)
  const [aiInspections, setAiInspections] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    apiRequest('/dashboard')
      .then((res) => {
        if (active) setData(res)
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    if (isOwner) {
      apiRequest('/ai-inspections')
        .then((res) => {
          if (active) setAiInspections(res.inspections || [])
        })
        .catch(() => {})
    }
    return () => {
      active = false
    }
  }, [isOwner])

  if (loading) {
    return (
      <section className="panel">
        <p className="muted-copy">Loading workspace overview…</p>
      </section>
    )
  }

  if (error) {
    return (
      <section className="panel">
        <p className="alert-banner alert-error" role="alert">{error}</p>
      </section>
    )
  }

  if (isOwner) {
    const owner = data?.owner || {}
    const properties = owner.properties || []
    const activity = owner.recentActivity || []

    return (
      <div className="page-stack">
        <section className="page-heading" aria-labelledby="page-title">
          <div>
            <p className="eyebrow">Propcare NW · Portfolio</p>
            <h1 id="page-title">Owner Overview</h1>
            <p>Live occupancy, rent collection, and maintenance across your properties.</p>
          </div>
          <div className="action-row">
            <button className="btn-secondary" onClick={() => onNavigate('properties')} type="button">
              Manage properties
            </button>
            <button className="btn-primary" onClick={() => onNavigate('maintenance')} type="button">
              Review maintenance
            </button>
          </div>
        </section>

        <section aria-label="Portfolio summary" className="metric-grid">
          <article className="metric-card">
            <span className="metric-label">Total properties</span>
            <strong className="metric-value">{owner.totalProperties ?? 0}</strong>
            <span className="metric-caption">{owner.totalUnits ?? 0} total units</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Occupancy rate</span>
            <strong className="metric-value">{owner.occupancyRate ?? 0}%</strong>
            <span className="metric-caption">
              {owner.occupiedUnits ?? 0} occupied · {owner.vacantUnits ?? 0} vacant
            </span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Rent collected</span>
            <strong className="metric-value">{formatCurrencyCents(owner.collectedCents)}</strong>
            <span className="metric-caption">
              {formatCurrencyCents(owner.outstandingCents)} outstanding
            </span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Open maintenance</span>
            <strong className="metric-value">{owner.openMaintenanceCount ?? 0}</strong>
            <span className="metric-caption">
              {owner.urgentMaintenance ?? 0} urgent priority
            </span>
          </article>
        </section>

        <div className="dashboard-grid">
          <section aria-labelledby="properties-title" className="panel" id="properties">
            <div className="panel-heading">
              <div>
                <h2 id="properties-title">Properties</h2>
                <p>Occupancy and expected monthly rent roll</p>
              </div>
              <button className="btn-link" onClick={() => onNavigate('properties')} type="button">
                View all
              </button>
            </div>
            {properties.length === 0 ? (
              <div className="empty-state">
                <p>No properties yet. Add your first property to start managing units and tenants.</p>
                <button className="btn-primary btn-sm" onClick={() => onNavigate('properties')} type="button">
                  + Add property
                </button>
              </div>
            ) : (
              <div className="table-wrap">
                <table className="property-table">
                  <thead>
                    <tr>
                      <th scope="col">PROPERTY</th>
                      <th scope="col">UNITS</th>
                      <th scope="col">EXPECTED RENT</th>
                      <th scope="col">3D</th>
                    </tr>
                  </thead>
                  <tbody>
                    {properties.slice(0, 6).map((prop) => (
                      <tr key={prop.id}>
                        <td>
                          <span className="property-name">{prop.name}</span>
                          <br />
                          {prop.address}
                        </td>
                        <td>{prop.occupiedUnits}/{prop.totalUnits}</td>
                        <td>{formatCurrencyCents(prop.monthlyExpectedCents)}</td>
                        <td>
                          {onOpenProperty3D ? (
                            <button className="btn-secondary btn-sm" onClick={() => onOpenProperty3D(prop.id)} type="button">
                              3D Twin
                            </button>
                          ) : (
                            <span className="status-pill">Active</span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section aria-labelledby="activity-title" className="panel">
            <div className="panel-heading">
              <div>
                <h2 id="activity-title">Recent operational activity</h2>
                <p>Latest maintenance and property updates</p>
              </div>
            </div>
            {activity.length === 0 ? (
              <p className="muted-copy">No recent maintenance activity recorded yet.</p>
            ) : (
              <div className="activity-list">
                {activity.map((item, idx) => (
                  <div className="activity-item" key={`${item.title}-${idx}`}>
                    <span aria-hidden="true" className="activity-marker"><WrenchIcon size={14} /></span>
                    <div className="activity-copy">
                      <strong>{item.title}</strong>
                      <span>{item.detail}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </section>
        </div>

        <section aria-labelledby="ai-inspector-summary-title" className="panel">
          <div className="panel-heading">
            <div>
              <h2 id="ai-inspector-summary-title">AI Property Inspector</h2>
              <p>Recent computer-vision defect detections, low-confidence reviews, and 3D twin links</p>
            </div>
            <button className="btn-secondary" onClick={() => onNavigate('ai-inspector')} type="button">
              Open AI Inspector
            </button>
          </div>
          {aiInspections.length === 0 ? (
            <p className="muted-copy">No AI defect inspections submitted yet. Tenants and owners can upload photos in AI Inspector.</p>
          ) : (
            <div className="activity-list">
              {aiInspections.slice(0, 5).map((item) => {
                const lowConf = Number(item.confidence) < 0.65
                const pendingReview = item.status === 'ANALYZED' || item.status === 'TICKET_CREATED'
                return (
                  <div className="activity-item" key={item.id}>
                    <span aria-hidden="true" className="activity-marker">
                      <WrenchIcon size={14} />
                    </span>
                    <div className="activity-copy" style={{ flex: 1 }}>
                      <strong>
                        {item.detectedDefect.replaceAll('_', ' ')} · {item.propertyName} ({item.unitNumber}, {item.roomLocation})
                      </strong>
                      <span>
                        {Math.round(Number(item.confidence) * 100)}% confidence · {item.estimatedSeverity} severity · {item.inferenceRuntime}
                        {lowConf ? ' · Needs manual review' : ''}
                        {pendingReview ? ' · Pending owner review' : ''}
                      </span>
                    </div>
                    <div className="row-actions">
                      <button
                        className="btn-ghost"
                        onClick={() => onOpenProperty3D(item.propertyId)}
                        type="button"
                      >
                        3D Twin
                      </button>
                      <button
                        className="btn-secondary"
                        onClick={() => onNavigate('ai-inspector')}
                        type="button"
                      >
                        Review
                      </button>
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </section>
      </div>
    )
  }

  const tenant = data?.tenant || {}
  const leases = tenant.leases || []
  const recentPayments = tenant.recentPayments || []
  const recentMaintenance = tenant.recentMaintenance || []

  return (
    <div className="page-stack">
      <section className="page-heading" aria-labelledby="page-title">
        <div>
          <p className="eyebrow">Tenant Portal</p>
          <h1 id="page-title">My Home Overview</h1>
          <p>Your unit, rent balance, and maintenance requests in one place.</p>
        </div>
        <div className="action-row">
          <button className="btn-secondary" onClick={() => onNavigate('payments')} type="button">
            Payment history
          </button>
          <button className="btn-primary" onClick={() => onNavigate('maintenance')} type="button">
            + Report issue
          </button>
        </div>
      </section>

      <section aria-label="Tenant summary" className="metric-grid">
        <article className="metric-card">
          <span className="metric-label">My unit</span>
          <strong className="metric-value">
            {leases[0]?.unitNumber ? `Unit ${leases[0].unitNumber}` : 'Unassigned'}
          </strong>
          <span className="metric-caption">{leases[0]?.propertyName || 'Link via invitation code'}</span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Rent due</span>
          <strong className="metric-value">{formatCurrencyCents(tenant.rentDueCents)}</strong>
          <span className="metric-caption">
            {tenant.overdueCents > 0 ? `${formatCurrencyCents(tenant.overdueCents)} overdue` : 'All current'}
          </span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Open maintenance</span>
          <strong className="metric-value">{tenant.openMaintenanceCount ?? 0}</strong>
          <span className="metric-caption">Active requests</span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Lease status</span>
          <strong className="metric-value">{leases[0]?.moveInStatus || '—'}</strong>
          <span className="metric-caption">
            {leases[0]?.monthlyRentCents ? `${formatCurrencyCents(leases[0].monthlyRentCents)} / mo` : 'No active lease'}
          </span>
        </article>
      </section>

      <div className="dashboard-grid">
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Recent rent statements</h2>
              <p>Your latest monthly charges and receipts</p>
            </div>
            <button className="btn-link" onClick={() => onNavigate('payments')} type="button">
              View all
            </button>
          </div>
          {recentPayments.length === 0 ? (
            <p className="muted-copy">No rent statements recorded yet.</p>
          ) : (
            <div className="table-wrap">
              <table className="property-table">
                <thead>
                  <tr>
                    <th scope="col">PERIOD</th>
                    <th scope="col">AMOUNT</th>
                    <th scope="col">STATUS</th>
                  </tr>
                </thead>
                <tbody>
                  {recentPayments.map((p) => (
                    <tr key={p.id}>
                      <td><span className="property-name">{p.billingPeriod}</span></td>
                      <td>{formatCurrencyCents(p.expectedCents)}</td>
                      <td><span className={`status-pill status-${p.status.toLowerCase()}`}>{p.status}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>My maintenance requests</h2>
              <p>Recent issue reports</p>
            </div>
            <button className="btn-link" onClick={() => onNavigate('maintenance')} type="button">
              View all
            </button>
          </div>
          {recentMaintenance.length === 0 ? (
            <p className="muted-copy">No maintenance requests submitted.</p>
          ) : (
            <div className="activity-list">
              {recentMaintenance.map((mr) => (
                <div className="activity-item" key={mr.id}>
                  <span aria-hidden="true" className="activity-marker"><WrenchIcon size={14} /></span>
                  <div className="activity-copy">
                    <strong>{mr.title}</strong>
                    <span>{mr.roomLocation} · {mr.status}</span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

export default DashboardPage
