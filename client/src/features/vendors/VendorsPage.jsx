import { useEffect, useState } from 'react'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

function VendorsPage({ user, onNavigate }) {
  const isContractor = user.role === 'CONTRACTOR'
  const [vendors, setVendors] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    apiRequest('/vendors')
      .then((res) => {
        if (active) setVendors(res.vendors || [])
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const myProfile = isContractor ? vendors[0] : null

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">{isContractor ? 'Contractor Portal' : 'Vendor Intelligence'}</p>
          <h1>{isContractor ? myProfile?.companyName || 'My Contractor Hub' : 'Contractors & Vendors'}</h1>
          <p>
            {isContractor
              ? 'Track your repair performance, approved quotations, and assigned work orders.'
              : 'Compare registered contractors, approved repair expenses, and verified completion performance.'}
          </p>
        </div>
        {isContractor && onNavigate ? (
          <button className="btn-primary" onClick={() => onNavigate('maintenance')} type="button">
            View Work Orders
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}

      {isContractor && myProfile ? (
        <section className="metric-grid" aria-label="Contractor performance">
          <article className="metric-card">
            <span className="metric-label">Assigned jobs</span>
            <strong className="metric-value">{myProfile.totalAssigned}</strong>
            <span className="metric-caption">{myProfile.specialty} · {myProfile.serviceArea}</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Completed jobs</span>
            <strong className="metric-value">{myProfile.completedJobs}</strong>
            <span className="metric-caption">Resolved work orders</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Verified completions</span>
            <strong className="metric-value">{myProfile.verifiedJobs}</strong>
            <span className="metric-caption">Owner-verified repairs</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Avg quotation</span>
            <strong className="metric-value">{formatCurrencyCents(myProfile.avgQuoteCents)}</strong>
            <span className="metric-caption">{myProfile.approvedQuotes} approved quotes</span>
          </article>
        </section>
      ) : null}

      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>{isContractor ? 'My Vendor Profile' : `Registered Vendors (${vendors.length})`}</h2>
            <p>Performance metrics calculated from verified maintenance completions and approved quotations</p>
          </div>
        </div>
        {loading ? (
          <p className="muted-copy">Loading vendor directory…</p>
        ) : vendors.length === 0 ? (
          <div className="empty-state">
            <p>No active contractors registered yet.</p>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">COMPANY / CONTRACTOR</th>
                  <th scope="col">SPECIALTY</th>
                  <th scope="col">SERVICE AREA</th>
                  <th scope="col">HOURLY RATE</th>
                  <th scope="col">COMPLETED / VERIFIED</th>
                  <th scope="col">AVG QUOTE</th>
                </tr>
              </thead>
              <tbody>
                {vendors.map((v) => {
                  const verifiedPct =
                    v.completedJobs > 0 ? Math.round((v.verifiedJobs / v.completedJobs) * 100) : 0
                  return (
                    <tr key={v.userId}>
                      <td>
                        <span className="property-name">{v.companyName}</span>
                        <br />
                        {v.fullName} · {v.phone}
                      </td>
                      <td>
                        <span className="badge-neutral">{v.specialty}</span>
                      </td>
                      <td>{v.serviceArea || '—'}</td>
                      <td>{formatCurrencyCents(v.hourlyRateCents)} / hr</td>
                      <td>
                        {v.completedJobs} completed · <strong>{v.verifiedJobs} verified</strong> ({verifiedPct}%)
                      </td>
                      <td>{v.avgQuoteCents ? formatCurrencyCents(v.avgQuoteCents) : '—'}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  )
}

export default VendorsPage
