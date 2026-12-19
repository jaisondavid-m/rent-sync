import { useCallback, useEffect, useState } from 'react'
import LoadingSkeleton from '../../components/ui/LoadingSkeleton.jsx'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest } from '../../shared/api/client.js'

const RATINGS = ['GOOD', 'FAIR', 'NEEDS_REPAIR']
const DEFAULT_ROOMS = [
  { roomArea: 'Kitchen', rating: 'GOOD', notes: '' },
  { roomArea: 'Bathroom', rating: 'GOOD', notes: '' },
  { roomArea: 'Living Room', rating: 'GOOD', notes: '' },
  { roomArea: 'HVAC & Plumbing', rating: 'GOOD', notes: '' },
]

function InspectionsPage({ user }) {
  const isOwner = user.role === 'OWNER'
  const { showToast } = useToast()
  const [inspections, setInspections] = useState([])
  const [properties, setProperties] = useState([])
  const [units, setUnits] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [form, setForm] = useState({
    propertyId: '',
    unitId: '',
    notes: '',
    createFollowUp: true,
    items: DEFAULT_ROOMS,
  })

  const refreshInspections = useCallback(async () => {
    try {
      const data = await apiRequest('/inspections')
      setInspections(data.inspections || [])
    } catch (err) {
      setError(err.message)
    }
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([apiRequest('/inspections'), apiRequest('/properties')])
      .then(([insData, propData]) => {
        if (!active) return
        setInspections(insData.inspections || [])
        const propList = propData.properties || []
        setProperties(propList)
        if (propList.length > 0) {
          setForm((f) => ({ ...f, propertyId: propList[0].id }))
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
        if (active) setUnits(detail.units || [])
      })
      .catch(() => {
        if (active) setUnits([])
      })
    return () => {
      active = false
    }
  }, [form.propertyId])

  function updateItem(idx, patch) {
    setForm((f) => ({
      ...f,
      items: f.items.map((item, i) => (i === idx ? { ...item, ...patch } : item)),
    }))
  }

  async function handleCreate(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest('/inspections', {
        method: 'POST',
        body: form,
      })
      setShowCreate(false)
      setForm((f) => ({ ...f, notes: '', items: DEFAULT_ROOMS }))
      setNotice('Inspection recorded and property health score updated.')
      showToast('Inspection recorded and health score updated.')
      await refreshInspections()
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
          <p className="eyebrow">Condition Monitoring</p>
          <h1>Property Inspections</h1>
          <p>Room-by-room condition checklists with transparent health scoring (GOOD=100, FAIR=65, NEEDS_REPAIR=25).</p>
        </div>
        {isOwner ? (
          <button className="btn-primary" onClick={() => setShowCreate((v) => !v)} type="button">
            {showCreate ? 'Close checklist' : '+ New inspection'}
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {showCreate && isOwner ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Log property inspection</h2>
              <p>Any NEEDS_REPAIR item can automatically open a follow-up maintenance ticket</p>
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
                <option value="">Whole building / Common areas</option>
                {units.map((u) => (
                  <option key={u.id} value={u.id}>Unit {u.unitNumber} (Floor {u.floorNumber})</option>
                ))}
              </select>
            </label>

            <div className="form-field form-field-full">
              <span>Room-by-room checklist</span>
              <div className="page-stack">
                {form.items.map((item, idx) => (
                  <div className="action-row" key={item.roomArea}>
                    <strong style={{ minWidth: 130, fontSize: 12 }}>{item.roomArea}</strong>
                    <select
                      aria-label={`Rating for ${item.roomArea}`}
                      className="inline-select"
                      value={item.rating}
                      onChange={(e) => updateItem(idx, { rating: e.target.value })}
                    >
                      {RATINGS.map((r) => (
                        <option key={r} value={r}>{r}</option>
                      ))}
                    </select>
                    <input
                      aria-label={`Notes for ${item.roomArea}`}
                      className="inline-select"
                      style={{ flex: 1 }}
                      placeholder="Condition notes or defect details"
                      value={item.notes}
                      onChange={(e) => updateItem(idx, { notes: e.target.value })}
                    />
                  </div>
                ))}
              </div>
            </div>

            <label className="form-field form-field-full">
              <span>Summary notes</span>
              <textarea
                rows={2}
                placeholder="Overall inspection observations"
                value={form.notes}
                onChange={(e) => setForm((f) => ({ ...f, notes: e.target.value }))}
              />
            </label>
            <label className="action-row form-field-full">
              <input
                type="checkbox"
                checked={form.createFollowUp}
                onChange={(e) => setForm((f) => ({ ...f, createFollowUp: e.target.checked }))}
              />
              <span className="muted-copy">Automatically create maintenance requests for NEEDS_REPAIR defects</span>
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setShowCreate(false)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting || !form.propertyId} type="submit">
                {submitting ? 'Saving…' : 'Submit inspection'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>Inspection history ({inspections.length})</h2>
            <p>Synced with 3D Property Twin condition visualization</p>
          </div>
        </div>
        {loading ? (
          <LoadingSkeleton count={4} variant="table" />
        ) : inspections.length === 0 ? (
          <div className="empty-state">
            <p>No inspections recorded yet.</p>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">PROPERTY / UNIT</th>
                  <th scope="col">HEALTH SCORE</th>
                  <th scope="col">RATING</th>
                  <th scope="col">CHECKLIST</th>
                  <th scope="col">INSPECTED</th>
                </tr>
              </thead>
              <tbody>
                {inspections.map((ins) => (
                  <tr key={ins.id}>
                    <td>
                      <span className="property-name">{ins.propertyName}</span>
                      <br />
                      {ins.unitNumber ? `Unit ${ins.unitNumber}` : 'Building-wide'} · {ins.inspectorName}
                    </td>
                    <td><strong>{ins.healthScore} / 100</strong></td>
                    <td>
                      <span className={`status-pill status-${ins.overallRating.toLowerCase()}`}>
                        {ins.overallRating}
                      </span>
                    </td>
                    <td>{(ins.items || []).map((i) => `${i.roomArea}: ${i.rating}`).join(' · ')}</td>
                    <td>{ins.inspectedAt ? ins.inspectedAt.slice(0, 10) : '—'}</td>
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

export default InspectionsPage
