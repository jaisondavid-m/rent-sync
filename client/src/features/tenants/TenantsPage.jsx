import { useCallback, useEffect, useState } from 'react'
import LoadingSkeleton from '../../components/ui/LoadingSkeleton.jsx'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

const MOVE_STATUSES = ['PENDING_MOVE_IN', 'ACTIVE', 'MOVED_OUT']

function TenantsPage({ user }) {
  const isOwner = user.role === 'OWNER'
  const { showToast } = useToast()
  const [tenants, setTenants] = useState([])
  const [properties, setProperties] = useState([])
  const [units, setUnits] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [inviteCode, setInviteCode] = useState('')
  const [invitePropId, setInvitePropId] = useState('')
  const [redeemCode, setRedeemCode] = useState('')
  const [showAssign, setShowAssign] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [assignForm, setAssignForm] = useState({
    propertyId: '',
    unitId: '',
    tenantEmail: '',
    monthlyRentDollars: 1850,
    leaseStart: new Date().toISOString().slice(0, 10),
    leaseEnd: '',
    moveInStatus: 'ACTIVE',
  })

  const refreshTenants = useCallback(async () => {
    setError('')
    try {
      const data = await apiRequest('/tenants')
      setTenants(data.tenants || [])
    } catch (err) {
      setError(err.message)
    }
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([
      apiRequest('/tenants'),
      isOwner ? apiRequest('/properties') : Promise.resolve({ properties: [] }),
    ])
      .then(([tenantData, propData]) => {
        if (!active) return
        setTenants(tenantData.tenants || [])
        const propList = propData.properties || []
        setProperties(propList)
        if (propList.length > 0) {
          setInvitePropId(propList[0].id)
          setAssignForm((f) => ({ ...f, propertyId: propList[0].id }))
        }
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
  }, [isOwner])

  useEffect(() => {
    if (!isOwner || !assignForm.propertyId) return
    let active = true
    apiRequest(`/properties/${assignForm.propertyId}`)
      .then((detail) => {
        if (!active) return
        const vacant = (detail.units || []).filter((u) => u.status !== 'OCCUPIED')
        setUnits(vacant)
        setAssignForm((f) => ({
          ...f,
          unitId: vacant[0]?.id || '',
          monthlyRentDollars: vacant[0] ? Math.round(vacant[0].monthlyRentCents / 100) : f.monthlyRentDollars,
        }))
      })
      .catch(() => {
        if (active) setUnits([])
      })
    return () => {
      active = false
    }
  }, [isOwner, assignForm.propertyId])

  async function handleGenerateInvite(event) {
    event.preventDefault()
    if (!invitePropId) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      const data = await apiRequest(`/properties/${invitePropId}/invitations`, {
        method: 'POST',
        body: {},
      })
      setInviteCode(data.code)
      setNotice('Single-use invitation code generated (expires in 7 days).')
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleRedeemInvite(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      const data = await apiRequest('/invitations/redeem', {
        method: 'POST',
        body: { code: redeemCode },
      })
      setRedeemCode('')
      setNotice(data.message || 'Property linked.')
      await refreshTenants()
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleAssignTenant(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest('/tenants/assign', {
        method: 'POST',
        body: {
          propertyId: assignForm.propertyId,
          unitId: assignForm.unitId,
          tenantEmail: assignForm.tenantEmail,
          monthlyRentCents: Math.round(Number(assignForm.monthlyRentDollars || 0) * 100),
          leaseStart: assignForm.leaseStart,
          leaseEnd: assignForm.leaseEnd || '',
          moveInStatus: assignForm.moveInStatus,
        },
      })
      setShowAssign(false)
      setNotice('Tenant assigned to unit and lease activated.')
      await refreshTenants()
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleLeaseStatusChange(record, nextStatus) {
    if (!record.leaseId) return
    setError('')
    try {
      await apiRequest(`/leases/${record.leaseId}`, {
        method: 'PATCH',
        body: {
          monthlyRentCents: record.monthlyRentCents,
          leaseEnd: record.leaseEnd ? record.leaseEnd.slice(0, 10) : '',
          moveInStatus: nextStatus,
        },
      })
      await refreshTenants()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">{isOwner ? 'Occupancy & Leases' : 'My Tenancy'}</p>
          <h1>{isOwner ? 'Tenants' : 'My Rental'}</h1>
          <p>
            {isOwner
              ? 'Invite tenants, assign units, and track lease move-in/move-out status.'
              : 'View your assigned property, unit, and lease terms.'}
          </p>
        </div>
        {isOwner ? (
          <button className="btn-primary" onClick={() => setShowAssign((v) => !v)} type="button">
            {showAssign ? 'Close assignment' : '+ Assign tenant to unit'}
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {isOwner ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Invite a tenant</h2>
              <p>Generate a single-use code for a tenant to link their account</p>
            </div>
          </div>
          <form className="action-row" onSubmit={handleGenerateInvite}>
            <select
              aria-label="Select property for invitation"
              className="inline-select"
              value={invitePropId}
              onChange={(e) => setInvitePropId(e.target.value)}
            >
              {properties.map((p) => (
                <option key={p.id} value={p.id}>{p.name}</option>
              ))}
            </select>
            <button className="btn-secondary" disabled={submitting || !invitePropId} type="submit">
              Generate invitation code
            </button>
            {inviteCode ? (
              <div className="action-row">
                <code className="badge-neutral">{inviteCode}</code>
                <button
                  className="btn-link"
                  onClick={() => {
                    navigator.clipboard?.writeText(inviteCode)
                    showToast('Invitation code copied to clipboard.')
                  }}
                  type="button"
                >
                  Copy
                </button>
              </div>
            ) : null}
          </form>
        </section>
      ) : (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Join a property</h2>
              <p>Have an invitation code from your property manager? Redeem it here.</p>
            </div>
          </div>
          <form className="action-row" onSubmit={handleRedeemInvite}>
            <input
              aria-label="Invitation code"
              className="inline-select"
              placeholder="Paste invitation code"
              required
              value={redeemCode}
              onChange={(e) => setRedeemCode(e.target.value)}
            />
            <button className="btn-primary" disabled={submitting} type="submit">
              Redeem code
            </button>
          </form>
        </section>
      )}

      {showAssign && isOwner ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Assign tenant to unit</h2>
              <p>Create an active lease and mark the unit occupied</p>
            </div>
          </div>
          <form className="form-grid" onSubmit={handleAssignTenant}>
            <label className="form-field">
              <span>Property</span>
              <select
                required
                value={assignForm.propertyId}
                onChange={(e) => setAssignForm((f) => ({ ...f, propertyId: e.target.value }))}
              >
                {properties.map((p) => (
                  <option key={p.id} value={p.id}>{p.name}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Vacant unit</span>
              <select
                required
                value={assignForm.unitId}
                onChange={(e) => setAssignForm((f) => ({ ...f, unitId: e.target.value }))}
              >
                {units.length === 0 ? (
                  <option value="">No vacant units available</option>
                ) : (
                  units.map((u) => (
                    <option key={u.id} value={u.id}>
                      Unit {u.unitNumber} (Floor {u.floorNumber})
                    </option>
                  ))
                )}
              </select>
            </label>
            <label className="form-field">
              <span>Tenant email</span>
              <input
                type="email"
                placeholder="tenant@rentsync.demo"
                required
                value={assignForm.tenantEmail}
                onChange={(e) => setAssignForm((f) => ({ ...f, tenantEmail: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Monthly rent (INR)</span>
              <input
                type="number"
                min={0}
                required
                value={assignForm.monthlyRentDollars}
                onChange={(e) => setAssignForm((f) => ({ ...f, monthlyRentDollars: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Lease start</span>
              <input
                type="date"
                required
                value={assignForm.leaseStart}
                onChange={(e) => setAssignForm((f) => ({ ...f, leaseStart: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Lease end (optional)</span>
              <input
                type="date"
                value={assignForm.leaseEnd}
                onChange={(e) => setAssignForm((f) => ({ ...f, leaseEnd: e.target.value }))}
              />
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setShowAssign(false)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting || !assignForm.unitId} type="submit">
                {submitting ? 'Assigning…' : 'Assign tenant'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>{isOwner ? `Tenants & Leases (${tenants.length})` : 'Assigned Properties & Leases'}</h2>
            <p>Active and pending rental relationships</p>
          </div>
        </div>
        {loading ? (
          <LoadingSkeleton count={4} variant="table" />
        ) : tenants.length === 0 ? (
          <div className="empty-state">
            <p>{isOwner ? 'No tenants linked yet. Generate an invitation code or assign a tenant by email.' : 'No assigned properties yet.'}</p>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">TENANT</th>
                  <th scope="col">PROPERTY</th>
                  <th scope="col">UNIT</th>
                  <th scope="col">RENT</th>
                  <th scope="col">LEASE STATUS</th>
                </tr>
              </thead>
              <tbody>
                {tenants.map((rec, idx) => (
                  <tr key={`${rec.tenantId}-${rec.propertyId}-${rec.leaseId || idx}`}>
                    <td>
                      <span className="property-name">{rec.fullName}</span>
                      <br />
                      {rec.email}
                    </td>
                    <td>{rec.propertyName}</td>
                    <td>{rec.unitNumber ? `Unit ${rec.unitNumber}` : 'Unassigned'}</td>
                    <td>{rec.monthlyRentCents ? formatCurrencyCents(rec.monthlyRentCents) : '—'}</td>
                    <td>
                      {isOwner && rec.leaseId ? (
                        <select
                          aria-label={`Lease status for ${rec.fullName}`}
                          className="inline-select"
                          value={rec.moveInStatus}
                          onChange={(e) => handleLeaseStatusChange(rec, e.target.value)}
                        >
                          {MOVE_STATUSES.map((s) => (
                            <option key={s} value={s}>{s}</option>
                          ))}
                        </select>
                      ) : (
                        <span className={`status-pill status-${rec.moveInStatus.toLowerCase()}`}>
                          {rec.moveInStatus}
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  )
}

export default TenantsPage
