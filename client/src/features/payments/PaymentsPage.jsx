import { useCallback, useEffect, useRef, useState } from 'react'
import LoadingSkeleton from '../../components/ui/LoadingSkeleton.jsx'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

const PAYMENT_STATUSES = ['DUE', 'PAID', 'OVERDUE', 'PARTIALLY_PAID']
const PAYMENT_METHODS = ['ACH', 'BANK_TRANSFER', 'CHECK', 'CASH']

function PaymentsPage({ user }) {
  const isOwner = user.role === 'OWNER'
  const [payments, setPayments] = useState([])
  const [summary, setSummary] = useState({ expectedCents: 0, collectedCents: 0, outstandingCents: 0, overdueCents: 0 })
  const [leases, setLeases] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const { showToast } = useToast()
  const recordRef = useRef(null)
  const [highlightRecord, setHighlightRecord] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [showChargeForm, setShowChargeForm] = useState(false)
  const [recordingPayment, setRecordingPayment] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  const [chargeForm, setChargeForm] = useState({
    leaseId: '',
    billingPeriod: new Date().toISOString().slice(0, 7),
    dueDate: new Date().toISOString().slice(0, 10),
    expectedDollars: 1850,
  })

  const [recordForm, setRecordForm] = useState({
    paidDollars: 0,
    paymentMethod: 'ACH',
    referenceCode: '',
    notes: '',
  })

  const loadPayments = useCallback(async (status = statusFilter) => {
    setError('')
    const qs = status ? `?status=${encodeURIComponent(status)}` : ''
    try {
      const data = await apiRequest(`/payments${qs}`)
      setPayments(data.payments || [])
      setSummary(data.summary || { expectedCents: 0, collectedCents: 0, outstandingCents: 0, overdueCents: 0 })
    } catch (err) {
      setError(err.message)
    }
  }, [statusFilter])

  useEffect(() => {
    let active = true
    Promise.all([
      apiRequest('/payments'),
      isOwner ? apiRequest('/tenants') : Promise.resolve({ tenants: [] }),
    ])
      .then(([payData, tenantData]) => {
        if (!active) return
        setPayments(payData.payments || [])
        setSummary(payData.summary || { expectedCents: 0, collectedCents: 0, outstandingCents: 0, overdueCents: 0 })
        const activeLeases = (tenantData.tenants || []).filter((t) => t.leaseId && t.moveInStatus !== 'MOVED_OUT')
        setLeases(activeLeases)
        if (activeLeases.length > 0) {
          setChargeForm((f) => ({
            ...f,
            leaseId: activeLeases[0].leaseId,
            expectedDollars: Math.round((activeLeases[0].monthlyRentCents || 0) / 100),
          }))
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

  async function handleCreateCharge(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest('/payments', {
        method: 'POST',
        body: {
          leaseId: chargeForm.leaseId,
          billingPeriod: chargeForm.billingPeriod,
          dueDate: chargeForm.dueDate,
          expectedCents: Math.round(Number(chargeForm.expectedDollars || 0) * 100),
        },
      })
      setShowChargeForm(false)
      setNotice('Monthly rent charge created.')
      await loadPayments(statusFilter)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  useEffect(() => {
    if (!highlightRecord) return
    recordRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    const timer = window.setTimeout(() => setHighlightRecord(false), 1600)
    return () => window.clearTimeout(timer)
  }, [highlightRecord])

  function startRecordPayment(payment) {
    setRecordingPayment(payment)
    setRecordForm({
      paidDollars: Math.round((payment.expectedCents || 0) / 100),
      paymentMethod: payment.paymentMethod || 'ACH',
      referenceCode: payment.referenceCode || `REC-${payment.billingPeriod}-${payment.unitNumber}`,
      notes: payment.notes || '',
    })
    setHighlightRecord(true)
  }

  async function handleRecordPayment(event) {
    event.preventDefault()
    if (!recordingPayment) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/payments/${recordingPayment.id}`, {
        method: 'PATCH',
        body: {
          paidCents: Math.round(Number(recordForm.paidDollars || 0) * 100),
          paymentMethod: recordForm.paymentMethod,
          referenceCode: recordForm.referenceCode,
          notes: recordForm.notes,
        },
      })
      setRecordingPayment(null)
      setNotice('Payment record updated.')
      showToast('Payment record updated.')
      await loadPayments(statusFilter)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">Financial Ledger</p>
          <h1>Rent & Payments</h1>
          <p>{isOwner ? 'Track rent charges, collections, and overdue balances.' : 'View your rent schedule and payment receipts.'}</p>
        </div>
        {isOwner ? (
          <button className="btn-primary" onClick={() => setShowChargeForm((v) => !v)} type="button">
            {showChargeForm ? 'Close form' : '+ Create rent charge'}
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      <section className="metric-grid" aria-label="Rent summary">
        <article className="metric-card">
          <span className="metric-label">Expected rent</span>
          <strong className="metric-value">{formatCurrencyCents(summary.expectedCents)}</strong>
          <span className="metric-caption">Total billed</span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Collected</span>
          <strong className="metric-value">{formatCurrencyCents(summary.collectedCents)}</strong>
          <span className="metric-caption">Verified receipts</span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Outstanding</span>
          <strong className="metric-value">{formatCurrencyCents(summary.outstandingCents)}</strong>
          <span className="metric-caption">Remaining balance</span>
        </article>
        <article className="metric-card">
          <span className="metric-label">Overdue</span>
          <strong className="metric-value">{formatCurrencyCents(summary.overdueCents)}</strong>
          <span className="metric-caption">Past due date</span>
        </article>
      </section>

      {showChargeForm && isOwner ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Create monthly rent charge</h2>
              <p>Bill an active tenant lease for a monthly period</p>
            </div>
          </div>
          <form className="form-grid" onSubmit={handleCreateCharge}>
            <label className="form-field">
              <span>Tenant & Unit</span>
              <select
                required
                value={chargeForm.leaseId}
                onChange={(e) => {
                  const found = leases.find((l) => l.leaseId === e.target.value)
                  setChargeForm((f) => ({
                    ...f,
                    leaseId: e.target.value,
                    expectedDollars: found ? Math.round(found.monthlyRentCents / 100) : f.expectedDollars,
                  }))
                }}
              >
                {leases.length === 0 ? (
                  <option value="">No active leases found</option>
                ) : (
                  leases.map((l) => (
                    <option key={l.leaseId} value={l.leaseId}>
                      {l.fullName} — {l.propertyName} Unit {l.unitNumber}
                    </option>
                  ))
                )}
              </select>
            </label>
            <label className="form-field">
              <span>Billing period (YYYY-MM)</span>
              <input
                pattern="\d{4}-(0[1-9]|1[0-2])"
                required
                value={chargeForm.billingPeriod}
                onChange={(e) => setChargeForm((f) => ({ ...f, billingPeriod: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Due date</span>
              <input
                type="date"
                required
                value={chargeForm.dueDate}
                onChange={(e) => setChargeForm((f) => ({ ...f, dueDate: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Amount (INR)</span>
              <input
                type="number"
                min={1}
                required
                value={chargeForm.expectedDollars}
                onChange={(e) => setChargeForm((f) => ({ ...f, expectedDollars: e.target.value }))}
              />
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setShowChargeForm(false)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting || !chargeForm.leaseId} type="submit">
                {submitting ? 'Creating…' : 'Create charge'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      {recordingPayment && isOwner ? (
        <section className={`panel ${highlightRecord ? 'panel-highlight' : ''}`} ref={recordRef}>
          <div className="panel-heading">
            <div>
              <h2>Record payment — {recordingPayment.tenantName} (Unit {recordingPayment.unitNumber})</h2>
              <p>Period {recordingPayment.billingPeriod} · Expected {formatCurrencyCents(recordingPayment.expectedCents)}</p>
            </div>
          </div>
          <form className="form-grid" onSubmit={handleRecordPayment}>
            <label className="form-field">
              <span>Amount paid (INR)</span>
              <input
                type="number"
                min={0}
                required
                value={recordForm.paidDollars}
                onChange={(e) => setRecordForm((f) => ({ ...f, paidDollars: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Payment method</span>
              <select
                value={recordForm.paymentMethod}
                onChange={(e) => setRecordForm((f) => ({ ...f, paymentMethod: e.target.value }))}
              >
                {PAYMENT_METHODS.map((m) => (
                  <option key={m} value={m}>{m}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Receipt / reference code</span>
              <input
                placeholder="e.g. ACH-202612-101"
                value={recordForm.referenceCode}
                onChange={(e) => setRecordForm((f) => ({ ...f, referenceCode: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Notes</span>
              <input
                placeholder="Optional memo"
                value={recordForm.notes}
                onChange={(e) => setRecordForm((f) => ({ ...f, notes: e.target.value }))}
              />
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setRecordingPayment(null)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting} type="submit">
                {submitting ? 'Saving…' : 'Save payment record'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>Rent ledger ({payments.length})</h2>
            <p>Payment tracking and receipt references (no card details stored)</p>
          </div>
          <div className="row-actions">
            <input
              aria-label="Search rent ledger"
              className="input-sm search-input"
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search tenant, unit, ref…"
              type="search"
              value={searchQuery}
            />
            <select
              aria-label="Filter payments by status"
              className="inline-select"
              value={statusFilter}
              onChange={(e) => {
                setStatusFilter(e.target.value)
                loadPayments(e.target.value)
              }}
            >
              <option value="">All statuses</option>
              {PAYMENT_STATUSES.map((s) => (
                <option key={s} value={s}>{s}</option>
              ))}
            </select>
          </div>
        </div>

        {loading ? (
          <LoadingSkeleton count={5} variant="table" />
        ) : (() => {
          const q = searchQuery.trim().toLowerCase()
          const filteredPayments = q
            ? payments.filter((p) =>
                [p.tenantName, p.propertyName, p.unitNumber, p.billingPeriod, p.referenceCode]
                  .filter(Boolean)
                  .some((val) => val.toLowerCase().includes(q)),
              )
            : payments
          if (filteredPayments.length === 0) {
            return (
              <div className="empty-state">
                <p>No rent records match your search or filter.</p>
              </div>
            )
          }
          return (
            <div className="table-wrap">
              <table className="property-table">
                <thead>
                  <tr>
                    <th scope="col">PERIOD</th>
                    <th scope="col">TENANT / UNIT</th>
                    <th scope="col">DUE DATE</th>
                    <th scope="col">EXPECTED</th>
                    <th scope="col">PAID</th>
                    <th scope="col">STATUS</th>
                    <th scope="col">REFERENCE</th>
                    {isOwner ? <th scope="col">ACTION</th> : null}
                  </tr>
                </thead>
                <tbody>
                  {filteredPayments.map((p) => (
                    <tr className={recordingPayment?.id === p.id ? 'is-highlighted-row' : ''} key={p.id}>
                      <td><span className="property-name">{p.billingPeriod}</span></td>
                      <td>
                        {p.tenantName}
                        <br />
                        {p.propertyName} · Unit {p.unitNumber}
                      </td>
                      <td>{p.dueDate ? p.dueDate.slice(0, 10) : '—'}</td>
                      <td>{formatCurrencyCents(p.expectedCents)}</td>
                      <td>{formatCurrencyCents(p.paidCents)}</td>
                      <td>
                        <span className={`status-pill status-${p.status.toLowerCase()}`}>{p.status}</span>
                      </td>
                      <td>{p.referenceCode || '—'}</td>
                      {isOwner ? (
                        <td>
                          <button
                            className={recordingPayment?.id === p.id ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                            onClick={() => startRecordPayment(p)}
                            type="button"
                          >
                            {recordingPayment?.id === p.id ? 'Recording' : 'Record'}
                          </button>
                        </td>
                      ) : null}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )
        })()}
      </section>
    </div>
  )
}

export default PaymentsPage
