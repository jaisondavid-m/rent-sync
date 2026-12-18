import { useCallback, useEffect, useState } from 'react'
import { MessageIcon } from '../../components/icons/Icons.jsx'
import { apiRequest } from '../../shared/api/client.js'

const CATEGORIES = ['PLUMBING', 'ELECTRICAL', 'HVAC', 'APPLIANCE', 'STRUCTURAL', 'GENERAL']
const PRIORITIES = ['LOW', 'MEDIUM', 'HIGH', 'URGENT']
const STATUSES = ['OPEN', 'IN_PROGRESS', 'RESOLVED', 'CANCELLED']
const ROOM_LOCATIONS = ['Kitchen', 'Bathroom', 'Living Room', 'Bedroom', 'HVAC / Utility', 'Exterior / Common']

function MaintenancePage({ user }) {
  const isOwner = user.role === 'OWNER'
  const [requests, setRequests] = useState([])
  const [properties, setProperties] = useState([])
  const [units, setUnits] = useState([])
  const [selectedDetail, setSelectedDetail] = useState(null)
  const [comments, setComments] = useState([])
  const [commentBody, setCommentBody] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [filters, setFilters] = useState({ propertyId: '', status: '', priority: '' })

  const [form, setForm] = useState({
    propertyId: '',
    unitId: '',
    roomLocation: 'Kitchen',
    category: 'PLUMBING',
    priority: 'MEDIUM',
    title: '',
    description: '',
  })

  const [updateForm, setUpdateForm] = useState({
    status: 'IN_PROGRESS',
    assignedTo: '',
    note: '',
    isInternal: false,
  })

  const loadRequests = useCallback(async (f = filters) => {
    setError('')
    const params = new URLSearchParams()
    if (f.propertyId) params.set('propertyId', f.propertyId)
    if (f.status) params.set('status', f.status)
    if (f.priority) params.set('priority', f.priority)
    const qs = params.toString() ? `?${params.toString()}` : ''
    try {
      const data = await apiRequest(`/maintenance${qs}`)
      setRequests(data.requests || [])
    } catch (err) {
      setError(err.message)
    }
  }, [filters])

  useEffect(() => {
    let active = true
    Promise.all([apiRequest('/maintenance'), apiRequest('/properties')])
      .then(([maintData, propData]) => {
        if (!active) return
        setRequests(maintData.requests || [])
        const propList = propData.properties || []
        setProperties(propList)
        if (propList.length > 0) {
          setForm((prev) => ({ ...prev, propertyId: propList[0].id }))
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
  }, [])

  useEffect(() => {
    if (!form.propertyId) return
    let active = true
    apiRequest(`/properties/${form.propertyId}`)
      .then((detail) => {
        if (active) {
          setUnits(detail.units || [])
        }
      })
      .catch(() => {
        if (active) setUnits([])
      })
    return () => {
      active = false
    }
  }, [form.propertyId])

  async function openDetail(requestId) {
    setError('')
    try {
      const [data, commentData] = await Promise.all([
        apiRequest(`/maintenance/${requestId}`),
        apiRequest(`/maintenance/${requestId}/comments`),
      ])
      setSelectedDetail(data)
      setComments(commentData.comments || [])
      if (data?.request) {
        setUpdateForm({
          status: data.request.status,
          assignedTo: data.request.assignedTo || '',
          note: '',
          isInternal: false,
        })
      }
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleAddComment(event) {
    event.preventDefault()
    if (!selectedDetail?.request?.id || !commentBody.trim()) return
    setError('')
    try {
      const res = await apiRequest(`/maintenance/${selectedDetail.request.id}/comments`, {
        method: 'POST',
        body: { body: commentBody },
      })
      if (res?.comment) {
        setComments((prev) => [...prev, res.comment])
      }
      setCommentBody('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleCreate(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest('/maintenance', {
        method: 'POST',
        body: form,
      })
      setShowCreate(false)
      setForm((prev) => ({ ...prev, title: '', description: '' }))
      setNotice('Maintenance request submitted.')
      await loadRequests(filters)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleUpdate(event) {
    event.preventDefault()
    if (!selectedDetail?.request?.id) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}`, {
        method: 'PATCH',
        body: updateForm,
      })
      setNotice('Maintenance request updated.')
      await Promise.all([loadRequests(filters), openDetail(selectedDetail.request.id)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleCancelOwn(requestId) {
    setError('')
    try {
      await apiRequest(`/maintenance/${requestId}`, {
        method: 'PATCH',
        body: { status: 'CANCELLED', note: 'Cancelled by tenant' },
      })
      setNotice('Request cancelled.')
      await Promise.all([loadRequests(filters), openDetail(requestId)])
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">Operations</p>
          <h1>Maintenance</h1>
          <p>{isOwner ? 'Triage, assign, and resolve property issues.' : 'Submit and track maintenance requests for your home.'}</p>
        </div>
        <button className="btn-primary" onClick={() => setShowCreate((v) => !v)} type="button">
          {showCreate ? 'Close form' : '+ New request'}
        </button>
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {showCreate ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Submit maintenance request</h2>
              <p>Specify the exact unit and room location</p>
            </div>
          </div>
          <form className="form-grid" onSubmit={handleCreate}>
            <label className="form-field">
              <span>Property</span>
              <select
                required
                value={form.propertyId}
                onChange={(e) => setForm((f) => ({ ...f, propertyId: e.target.value, unitId: '' }))}
              >
                {properties.map((p) => (
                  <option key={p.id} value={p.id}>{p.name}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Unit (optional)</span>
              <select
                value={form.unitId}
                onChange={(e) => setForm((f) => ({ ...f, unitId: e.target.value }))}
              >
                <option value="">Building / Common area</option>
                {units.map((u) => (
                  <option key={u.id} value={u.id}>Unit {u.unitNumber} (Floor {u.floorNumber})</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Room / Location</span>
              <select
                value={form.roomLocation}
                onChange={(e) => setForm((f) => ({ ...f, roomLocation: e.target.value }))}
              >
                {ROOM_LOCATIONS.map((loc) => (
                  <option key={loc} value={loc}>{loc}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Category</span>
              <select
                value={form.category}
                onChange={(e) => setForm((f) => ({ ...f, category: e.target.value }))}
              >
                {CATEGORIES.map((c) => (
                  <option key={c} value={c}>{c}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Priority</span>
              <select
                value={form.priority}
                onChange={(e) => setForm((f) => ({ ...f, priority: e.target.value }))}
              >
                {PRIORITIES.map((p) => (
                  <option key={p} value={p}>{p}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Issue summary</span>
              <input
                placeholder="e.g. Leaking pipe under kitchen sink"
                required
                value={form.title}
                onChange={(e) => setForm((f) => ({ ...f, title: e.target.value }))}
              />
            </label>
            <label className="form-field form-field-full">
              <span>Description</span>
              <textarea
                placeholder="Describe the issue, when it started, and access notes"
                required
                rows={3}
                value={form.description}
                onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
              />
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setShowCreate(false)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting || !form.propertyId} type="submit">
                {submitting ? 'Submitting…' : 'Submit request'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>Requests ({requests.length})</h2>
            <p>Filter by property, status, or priority</p>
          </div>
          <div className="action-row">
            <select
              aria-label="Filter by property"
              className="inline-select"
              value={filters.propertyId}
              onChange={(e) => {
                const next = { ...filters, propertyId: e.target.value }
                setFilters(next)
                loadRequests(next)
              }}
            >
              <option value="">All properties</option>
              {properties.map((p) => (
                <option key={p.id} value={p.id}>{p.name}</option>
              ))}
            </select>
            <select
              aria-label="Filter by status"
              className="inline-select"
              value={filters.status}
              onChange={(e) => {
                const next = { ...filters, status: e.target.value }
                setFilters(next)
                loadRequests(next)
              }}
            >
              <option value="">All statuses</option>
              {STATUSES.map((s) => (
                <option key={s} value={s}>{s}</option>
              ))}
            </select>
            <select
              aria-label="Filter by priority"
              className="inline-select"
              value={filters.priority}
              onChange={(e) => {
                const next = { ...filters, priority: e.target.value }
                setFilters(next)
                loadRequests(next)
              }}
            >
              <option value="">All priorities</option>
              {PRIORITIES.map((p) => (
                <option key={p} value={p}>{p}</option>
              ))}
            </select>
          </div>
        </div>

        {loading ? (
          <p className="muted-copy">Loading maintenance requests…</p>
        ) : requests.length === 0 ? (
          <div className="empty-state">
            <p>No maintenance requests match your current filters.</p>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">ISSUE</th>
                  <th scope="col">LOCATION</th>
                  <th scope="col">PRIORITY</th>
                  <th scope="col">STATUS</th>
                  <th scope="col">ASSIGNED</th>
                  <th scope="col">DETAILS</th>
                </tr>
              </thead>
              <tbody>
                {requests.map((req) => (
                  <tr key={req.id}>
                    <td>
                      <span className="property-name">{req.title}</span>
                      <br />
                      {req.category} · {req.reporterName}
                    </td>
                    <td>
                      {req.propertyName}
                      <br />
                      {req.unitNumber ? `Unit ${req.unitNumber} · ` : ''}{req.roomLocation}
                    </td>
                    <td>
                      <span className={`status-pill status-${req.priority.toLowerCase()}`}>{req.priority}</span>
                    </td>
                    <td>
                      <span className={`status-pill status-${req.status.toLowerCase()}`}>{req.status}</span>
                    </td>
                    <td>{req.assignedTo || 'Unassigned'}</td>
                    <td>
                      <button className="btn-secondary btn-sm" onClick={() => openDetail(req.id)} type="button">
                        Inspect
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {selectedDetail ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>{selectedDetail.request.title}</h2>
              <p>
                {selectedDetail.request.propertyName}
                {selectedDetail.request.unitNumber ? ` · Unit ${selectedDetail.request.unitNumber}` : ''}
                {` · ${selectedDetail.request.roomLocation}`}
              </p>
            </div>
            <button className="btn-secondary btn-sm" onClick={() => setSelectedDetail(null)} type="button">
              Close
            </button>
          </div>
          <p>{selectedDetail.request.description}</p>

          {isOwner ? (
            <form className="form-grid" onSubmit={handleUpdate}>
              <label className="form-field">
                <span>Status</span>
                <select
                  value={updateForm.status}
                  onChange={(e) => setUpdateForm((f) => ({ ...f, status: e.target.value }))}
                >
                  {STATUSES.map((s) => (
                    <option key={s} value={s}>{s}</option>
                  ))}
                </select>
              </label>
              <label className="form-field">
                <span>Assign contractor / technician</span>
                <input
                  placeholder="e.g. Propcare Plumbing Team"
                  value={updateForm.assignedTo}
                  onChange={(e) => setUpdateForm((f) => ({ ...f, assignedTo: e.target.value }))}
                />
              </label>
              <label className="form-field form-field-full">
                <span>Audit / update note</span>
                <input
                  placeholder="Add status update or resolution note"
                  value={updateForm.note}
                  onChange={(e) => setUpdateForm((f) => ({ ...f, note: e.target.value }))}
                />
              </label>
              <label className="action-row form-field-full">
                <input
                  type="checkbox"
                  checked={updateForm.isInternal}
                  onChange={(e) => setUpdateForm((f) => ({ ...f, isInternal: e.target.checked }))}
                />
                <span className="muted-copy">Internal note (hidden from tenant)</span>
              </label>
              <div className="form-actions form-field-full">
                <button className="btn-primary" disabled={submitting} type="submit">
                  {submitting ? 'Saving…' : 'Update request'}
                </button>
              </div>
            </form>
          ) : selectedDetail.request.status === 'OPEN' ? (
            <div className="action-row">
              <button className="btn-danger btn-sm" onClick={() => handleCancelOwn(selectedDetail.request.id)} type="button">
                Cancel request
              </button>
            </div>
          ) : null}

          <div className="activity-list" style={{ marginTop: 16 }}>
            {(selectedDetail.history || []).map((log) => (
              <div className="activity-item" key={log.id}>
                <span className="activity-marker" aria-hidden="true">•</span>
                <div className="activity-copy">
                  <strong>
                    {log.fromStatus ? `${log.fromStatus} → ${log.toStatus}` : log.toStatus}
                    {log.isInternal ? ' (Internal)' : ''}
                  </strong>
                  <span>{log.note || 'Status updated'} · {log.actorName}</span>
                </div>
              </div>
            ))}
          </div>

          <div style={{ marginTop: 20, paddingTop: 16, borderTop: '1px solid var(--color-border-soft)' }}>
            <h3 style={{ margin: '0 0 10px', fontSize: 13 }}>Owner–Tenant Messages ({comments.length})</h3>
            {comments.length === 0 ? (
              <p className="muted-copy">No messages yet. Start a conversation about this ticket.</p>
            ) : (
              <div className="activity-list" style={{ marginBottom: 12 }}>
                {comments.map((c) => (
                  <div className="activity-item" key={c.id}>
                    <span className="activity-marker" aria-hidden="true"><MessageIcon size={14} /></span>
                    <div className="activity-copy">
                      <strong>{c.authorName} ({c.authorRole})</strong>
                      <span>{c.body}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
            <form className="action-row" onSubmit={handleAddComment}>
              <input
                aria-label="Write a message"
                className="inline-select"
                style={{ flex: 1 }}
                placeholder="Write a message to the tenant/owner…"
                required
                value={commentBody}
                onChange={(e) => setCommentBody(e.target.value)}
              />
              <button className="btn-primary btn-sm" type="submit">Send</button>
            </form>
          </div>
        </section>
      ) : null}
    </div>
  )
}

export default MaintenancePage
