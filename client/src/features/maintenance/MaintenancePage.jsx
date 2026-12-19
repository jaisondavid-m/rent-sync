import { useCallback, useEffect, useRef, useState } from 'react'
import { MessageIcon } from '../../components/icons/Icons.jsx'
import LoadingSkeleton from '../../components/ui/LoadingSkeleton.jsx'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

const CATEGORIES = ['PLUMBING', 'ELECTRICAL', 'HVAC', 'APPLIANCE', 'STRUCTURAL', 'GENERAL']
const PRIORITIES = ['LOW', 'MEDIUM', 'HIGH', 'URGENT']
const STATUSES = ['OPEN', 'IN_PROGRESS', 'RESOLVED', 'CANCELLED']
const ROOM_LOCATIONS = ['Kitchen', 'Bathroom', 'Living Room', 'Bedroom', 'HVAC / Utility', 'Exterior / Common']

function resizeImageFile(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('Unable to read image file.'))
    reader.onload = () => {
      const img = new Image()
      img.onerror = () => reject(new Error('Invalid image file.'))
      img.onload = () => {
        const maxDim = 800
        const scale = Math.min(1, maxDim / Math.max(img.width, img.height))
        const canvas = document.createElement('canvas')
        canvas.width = Math.max(1, Math.round(img.width * scale))
        canvas.height = Math.max(1, Math.round(img.height * scale))
        const ctx = canvas.getContext('2d')
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
        resolve(canvas.toDataURL('image/jpeg', 0.78))
      }
      img.src = reader.result
    }
    reader.readAsDataURL(file)
  })
}

function MaintenancePage({ user, onOpenAIInspector }) {
  const isOwner = user.role === 'OWNER'
  const isContractor = user.role === 'CONTRACTOR'
  const [requests, setRequests] = useState([])
  const [properties, setProperties] = useState([])
  const [vendors, setVendors] = useState([])
  const [units, setUnits] = useState([])
  const [selectedDetail, setSelectedDetail] = useState(null)
  const [comments, setComments] = useState([])
  const [quotations, setQuotations] = useState([])
  const [photos, setPhotos] = useState([])
  const [commentBody, setCommentBody] = useState('')
  const [assignVendorId, setAssignVendorId] = useState('')
  const [quoteForm, setQuoteForm] = useState({ amountDollars: 2500, estimatedDays: 1, scopeNotes: '' })
  const [photoForm, setPhotoForm] = useState({ stage: 'BEFORE', caption: '', imageData: '' })
  const { showToast } = useToast()
  const detailRef = useRef(null)
  const [loading, setLoading] = useState(true)
  const [loadingDetailId, setLoadingDetailId] = useState(null)
  const [highlightDetail, setHighlightDetail] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [filters, setFilters] = useState({ propertyId: '', status: '', priority: '' })
  const [searchQuery, setSearchQuery] = useState('')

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
    Promise.all([
      apiRequest('/maintenance'),
      isContractor ? Promise.resolve({ properties: [] }) : apiRequest('/properties'),
      isOwner ? apiRequest('/vendors') : Promise.resolve({ vendors: [] }),
    ])
      .then(([maintData, propData, vendorData]) => {
        if (!active) return
        setRequests(maintData.requests || [])
        const propList = propData.properties || []
        setProperties(propList)
        if (propList.length > 0) {
          setForm((prev) => ({ ...prev, propertyId: propList[0].id }))
        }
        const vendorList = vendorData.vendors || []
        setVendors(vendorList)
        if (vendorList.length > 0) {
          setAssignVendorId(vendorList[0].userId)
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
  }, [isContractor, isOwner])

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

  useEffect(() => {
    if (!highlightDetail) return
    detailRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    const timer = window.setTimeout(() => setHighlightDetail(false), 1600)
    return () => window.clearTimeout(timer)
  }, [highlightDetail])

  async function openDetail(requestId, shouldScroll = true) {
    setError('')
    setLoadingDetailId(requestId)
    try {
      const [data, commentData, quoteData, photoData] = await Promise.all([
        apiRequest(`/maintenance/${requestId}`),
        apiRequest(`/maintenance/${requestId}/comments`),
        apiRequest(`/maintenance/${requestId}/quotations`),
        apiRequest(`/maintenance/${requestId}/photos`),
      ])
      setSelectedDetail(data)
      setComments(commentData.comments || [])
      setQuotations(quoteData.quotations || [])
      setPhotos(photoData.photos || [])
      if (data?.request) {
        setUpdateForm({
          status: data.request.status,
          assignedTo: data.request.assignedTo || '',
          note: '',
          isInternal: false,
        })
      }
      if (shouldScroll) {
        setHighlightDetail(true)
      }
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
    } finally {
      setLoadingDetailId(null)
    }
  }

  async function handleAssignVendor(event) {
    event.preventDefault()
    if (!selectedDetail?.request?.id || !assignVendorId) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}/assign-vendor`, {
        method: 'POST',
        body: { vendorUserId: assignVendorId },
      })
      setNotice('Vendor assigned to ticket.')
      showToast('Contractor assigned to ticket.')
      await Promise.all([loadRequests(filters), openDetail(selectedDetail.request.id, false)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleSubmitQuote(event) {
    event.preventDefault()
    if (!selectedDetail?.request?.id) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}/quotations`, {
        method: 'POST',
        body: {
          amountCents: Math.round(Number(quoteForm.amountDollars || 0) * 100),
          estimatedDays: Number(quoteForm.estimatedDays || 1),
          scopeNotes: quoteForm.scopeNotes,
        },
      })
      setQuoteForm({ amountDollars: 2500, estimatedDays: 1, scopeNotes: '' })
      setNotice('Repair quotation submitted for owner approval.')
      showToast('Repair quotation submitted.')
      await openDetail(selectedDetail.request.id, false)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleReviewQuote(quotationId, status) {
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/quotations/${quotationId}/review`, {
        method: 'PATCH',
        body: { status, reviewNote: status === 'APPROVED' ? 'Approved by property owner' : 'Declined by property owner' },
      })
      setNotice(`Quotation ${status.toLowerCase()}.`)
      showToast(`Quotation ${status.toLowerCase()}.`)
      await Promise.all([loadRequests(filters), openDetail(selectedDetail.request.id, false)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handlePhotoFile(event) {
    const file = event.target.files?.[0]
    if (!file) return
    try {
      const dataUrl = await resizeImageFile(file)
      setPhotoForm((f) => ({ ...f, imageData: dataUrl }))
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleUploadPhoto(event) {
    event.preventDefault()
    if (!selectedDetail?.request?.id || !photoForm.imageData) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}/photos`, {
        method: 'POST',
        body: photoForm,
      })
      setPhotoForm((f) => ({ ...f, caption: '', imageData: '' }))
      setNotice(`${photoForm.stage} photo uploaded.`)
      showToast(`${photoForm.stage} photo uploaded.`)
      await openDetail(selectedDetail.request.id, false)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleContractorStatus(nextStatus) {
    if (!selectedDetail?.request?.id) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}`, {
        method: 'PATCH',
        body: { status: nextStatus, note: `Contractor updated status to ${nextStatus}` },
      })
      setNotice(`Work order marked ${nextStatus}.`)
      showToast(`Work order marked ${nextStatus}.`)
      await Promise.all([loadRequests(filters), openDetail(selectedDetail.request.id, false)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleVerifyCompletion() {
    if (!selectedDetail?.request?.id) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/maintenance/${selectedDetail.request.id}/verify`, {
        method: 'POST',
        body: { note: 'Verified repair quality and completion.' },
      })
      setNotice('Repair completion verified.')
      showToast('Repair completion verified.')
      await Promise.all([loadRequests(filters), openDetail(selectedDetail.request.id, false)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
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
      showToast('Comment posted.')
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
          <h1>{isContractor ? 'Work Orders & Quotations' : 'Maintenance'}</h1>
          <p>
            {isOwner
              ? 'Triage issues, compare vendor quotations, approve expenses, and verify repairs.'
              : isContractor
                ? 'Submit repair quotations, upload before/after photos, and update job progress.'
                : 'Submit and track maintenance requests for your home.'}
          </p>
        </div>
        {!isContractor ? (
          <div className="row-actions">
            {onOpenAIInspector ? (
              <button className="btn-secondary" onClick={onOpenAIInspector} type="button">
                Analyze with AI Inspector
              </button>
            ) : null}
            <button className="btn-primary" onClick={() => setShowCreate((v) => !v)} type="button">
              {showCreate ? 'Close form' : '+ New request'}
            </button>
          </div>
        ) : null}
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
            <input
              aria-label="Search maintenance requests"
              className="input-sm search-input"
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search issue, unit, room…"
              type="search"
              value={searchQuery}
            />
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
          <LoadingSkeleton count={5} variant="table" />
        ) : (() => {
          const q = searchQuery.trim().toLowerCase()
          const filteredRequests = q
            ? requests.filter((r) =>
                [r.title, r.propertyName, r.unitNumber, r.roomLocation, r.reporterName, r.assignedTo]
                  .filter(Boolean)
                  .some((val) => val.toLowerCase().includes(q)),
              )
            : requests
          if (filteredRequests.length === 0) {
            return (
              <div className="empty-state">
                <p>No maintenance requests match your current filters.</p>
              </div>
            )
          }
          return (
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
                  {filteredRequests.map((req) => {
                    const isActive = selectedDetail?.request?.id === req.id
                    const isOpening = loadingDetailId === req.id
                    return (
                      <tr className={isActive ? 'is-highlighted-row' : ''} key={req.id}>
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
                          <button
                            className={isActive ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                            disabled={isOpening}
                            onClick={() => openDetail(req.id)}
                            type="button"
                          >
                            {isOpening ? 'Opening…' : isActive ? 'Viewing' : 'Inspect'}
                          </button>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )
        })()}
      </section>

      {selectedDetail ? (
        <section
          aria-label="Maintenance request details"
          className={`panel ${highlightDetail ? 'panel-highlight' : ''}`}
          ref={detailRef}
        >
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

          {/* 5-Step Lifecycle Stepper: Report -> Quotation -> Approval -> Repair -> Verified */}
          {(() => {
            const req = selectedDetail.request
            const hasQuote = quotations.length > 0
            const hasApproval = quotations.some((q) => q.status === 'APPROVED') || Boolean(req.assignedVendorId)
            const isRepaired = req.status === 'RESOLVED'
            const isVerified = Boolean(req.verifiedAt)
            const steps = [
              { label: '1. Report', done: true },
              { label: '2. Quotation', done: hasQuote },
              { label: '3. Approval', done: hasApproval },
              { label: '4. Repair', done: isRepaired },
              { label: '5. Verified', done: isVerified },
            ]
            return (
              <div className="lifecycle-stepper" aria-label="Repair lifecycle progress">
                {steps.map((st) => (
                  <span className={`lifecycle-step ${st.done ? 'is-done' : ''}`} key={st.label}>
                    {st.done ? '✓ ' : ''}{st.label}
                  </span>
                ))}
              </div>
            )
          })()}

          {/* Owner: Assign Vendor & Verify Completion */}
          {isOwner ? (
            <div className="action-row" style={{ marginBottom: 14 }}>
              {vendors.length > 0 ? (
                <form className="action-row" onSubmit={handleAssignVendor}>
                  <select
                    aria-label="Select contractor"
                    className="inline-select"
                    value={assignVendorId}
                    onChange={(e) => setAssignVendorId(e.target.value)}
                  >
                    {vendors.map((v) => (
                      <option key={v.userId} value={v.userId}>
                        {v.companyName} ({v.specialty})
                      </option>
                    ))}
                  </select>
                  <button className="btn-secondary btn-sm" disabled={submitting} type="submit">
                    Assign Vendor
                  </button>
                </form>
              ) : null}
              {selectedDetail.request.status === 'RESOLVED' && !selectedDetail.request.verifiedAt ? (
                <button className="btn-primary btn-sm" disabled={submitting} onClick={handleVerifyCompletion} type="button">
                  ✓ Verify Completion
                </button>
              ) : null}
            </div>
          ) : null}

          {/* Contractor: Status progression */}
          {isContractor && selectedDetail.request.assignedVendorId === user.id ? (
            <div className="action-row" style={{ marginBottom: 14 }}>
              {selectedDetail.request.status === 'OPEN' ? (
                <button className="btn-primary btn-sm" disabled={submitting} onClick={() => handleContractorStatus('IN_PROGRESS')} type="button">
                  Start Repair (In Progress)
                </button>
              ) : null}
              {selectedDetail.request.status === 'IN_PROGRESS' ? (
                <button className="btn-primary btn-sm" disabled={submitting} onClick={() => handleContractorStatus('RESOLVED')} type="button">
                  Mark Repaired (Resolved)
                </button>
              ) : null}
            </div>
          ) : null}

          {/* Quotations Comparison & Submission */}
          <div style={{ marginTop: 14, paddingTop: 14, borderTop: '1px solid var(--color-border-soft)' }}>
            <h3 style={{ margin: '0 0 10px', fontSize: 13 }}>Repair Quotations ({quotations.length})</h3>
            {quotations.length === 0 ? (
              <p className="muted-copy">No repair quotations submitted yet.</p>
            ) : (
              <div className="table-wrap" style={{ marginBottom: 12 }}>
                <table className="property-table">
                  <thead>
                    <tr>
                      <th scope="col">VENDOR</th>
                      <th scope="col">AMOUNT</th>
                      <th scope="col">ETA</th>
                      <th scope="col">SCOPE</th>
                      <th scope="col">STATUS</th>
                      {isOwner ? <th scope="col">EXPENSE APPROVAL</th> : null}
                    </tr>
                  </thead>
                  <tbody>
                    {quotations.map((q) => (
                      <tr key={q.id}>
                        <td>
                          <span className="property-name">{q.companyName}</span>
                          <br />
                          {q.vendorName} · {q.specialty}
                        </td>
                        <td><strong>{formatCurrencyCents(q.amountCents)}</strong></td>
                        <td>{q.estimatedDays}d</td>
                        <td style={{ whiteSpace: 'normal', minWidth: 180 }}>{q.scopeNotes}</td>
                        <td>
                          <span className={`status-pill status-${q.status.toLowerCase()}`}>{q.status}</span>
                        </td>
                        {isOwner ? (
                          <td>
                            {q.status === 'PENDING' ? (
                              <div className="action-row">
                                <button className="btn-primary btn-sm" disabled={submitting} onClick={() => handleReviewQuote(q.id, 'APPROVED')} type="button">
                                  Approve
                                </button>
                                <button className="btn-danger btn-sm" disabled={submitting} onClick={() => handleReviewQuote(q.id, 'REJECTED')} type="button">
                                  Reject
                                </button>
                              </div>
                            ) : (
                              <span className="muted-copy">{q.reviewNote || 'Reviewed'}</span>
                            )}
                          </td>
                        ) : null}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            {isContractor ? (
              <form className="form-grid" onSubmit={handleSubmitQuote} style={{ marginTop: 10 }}>
                <label className="form-field">
                  <span>Quote amount (INR)</span>
                  <input
                    type="number"
                    min={100}
                    required
                    value={quoteForm.amountDollars}
                    onChange={(e) => setQuoteForm((f) => ({ ...f, amountDollars: e.target.value }))}
                  />
                </label>
                <label className="form-field">
                  <span>Estimated days</span>
                  <input
                    type="number"
                    min={1}
                    max={180}
                    required
                    value={quoteForm.estimatedDays}
                    onChange={(e) => setQuoteForm((f) => ({ ...f, estimatedDays: e.target.value }))}
                  />
                </label>
                <label className="form-field form-field-full">
                  <span>Scope of work & parts</span>
                  <input
                    placeholder="Describe parts, labor, and repair plan"
                    required
                    value={quoteForm.scopeNotes}
                    onChange={(e) => setQuoteForm((f) => ({ ...f, scopeNotes: e.target.value }))}
                  />
                </label>
                <div className="form-actions form-field-full">
                  <button className="btn-primary btn-sm" disabled={submitting} type="submit">
                    Submit Quotation
                  </button>
                </div>
              </form>
            ) : null}
          </div>

          {/* Before / After Repair Photos */}
          <div style={{ marginTop: 16, paddingTop: 14, borderTop: '1px solid var(--color-border-soft)' }}>
            <h3 style={{ margin: '0 0 10px', fontSize: 13 }}>Before & After Repair Photos ({photos.length})</h3>
            {photos.length > 0 ? (
              <div className="photo-grid" style={{ marginBottom: 12 }}>
                {photos.map((ph) => (
                  <figure className="photo-card" key={ph.id}>
                    <img alt={`${ph.stage} repair: ${ph.caption || 'evidence'}`} src={ph.imageData} />
                    <figcaption>
                      <span className="badge-neutral">{ph.stage}</span>
                      <span>{ph.caption || ph.uploaderName}</span>
                    </figcaption>
                  </figure>
                ))}
              </div>
            ) : (
              <p className="muted-copy">No before/after photos uploaded yet.</p>
            )}

            <form className="action-row" onSubmit={handleUploadPhoto}>
              <select
                aria-label="Photo stage"
                className="inline-select"
                value={photoForm.stage}
                onChange={(e) => setPhotoForm((f) => ({ ...f, stage: e.target.value }))}
              >
                <option value="BEFORE">BEFORE</option>
                <option value="AFTER">AFTER</option>
              </select>
              <input
                aria-label="Photo caption"
                className="inline-select"
                placeholder="Caption (optional)"
                value={photoForm.caption}
                onChange={(e) => setPhotoForm((f) => ({ ...f, caption: e.target.value }))}
              />
              <input
                accept="image/png,image/jpeg,image/webp"
                aria-label="Choose repair photo"
                onChange={handlePhotoFile}
                type="file"
              />
              <button className="btn-secondary btn-sm" disabled={submitting || !photoForm.imageData} type="submit">
                Upload Photo
              </button>
            </form>
          </div>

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
