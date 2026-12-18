import { useCallback, useEffect, useMemo, useState } from 'react'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'
import BuildingCanvas from './BuildingCanvas.jsx'

function PropertyTwinPage({ initialPropertyId = null }) {
  const [properties, setProperties] = useState([])
  const [selectedPropertyId, setSelectedPropertyId] = useState(initialPropertyId || '')
  const [twin, setTwin] = useState(null)
  const [selectedFloor, setSelectedFloor] = useState('ALL')
  const [selectedUnitId, setSelectedUnitId] = useState('')
  const [viewMode, setViewMode] = useState('occupancy')
  const [renderMode, setRenderMode] = useState('3d')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [showQuickMaint, setShowQuickMaint] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [maintForm, setMaintForm] = useState({
    roomLocation: 'Kitchen',
    category: 'PLUMBING',
    priority: 'HIGH',
    title: '',
    description: '',
  })

  const refreshTwin = useCallback(async (propId) => {
    if (!propId) return
    try {
      const data = await apiRequest(`/properties/${propId}/twin`)
      setTwin(data)
    } catch (err) {
      setError(err.message)
    }
  }, [])

  useEffect(() => {
    let active = true
    apiRequest('/properties')
      .then((res) => {
        if (!active) return
        const list = res.properties || []
        setProperties(list)
        if (!initialPropertyId && list.length > 0) {
          setSelectedPropertyId(list[0].id)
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
  }, [initialPropertyId])

  useEffect(() => {
    if (!selectedPropertyId) return
    let active = true
    apiRequest(`/properties/${selectedPropertyId}/twin`)
      .then((data) => {
        if (!active) return
        setTwin(data)
        setSelectedFloor('ALL')
        if (data.units?.length > 0) {
          setSelectedUnitId(data.units[0].id)
        } else {
          setSelectedUnitId('')
        }
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
    return () => {
      active = false
    }
  }, [selectedPropertyId])

  const floors = useMemo(() => {
    const set = new Set((twin?.units || []).map((u) => u.floorNumber))
    return Array.from(set).sort((a, b) => a - b)
  }, [twin])

  const selectedUnit = useMemo(
    () => (twin?.units || []).find((u) => u.id === selectedUnitId) || null,
    [twin, selectedUnitId],
  )

  const unitMaintenance = useMemo(
    () => (twin?.maintenance || []).filter((m) => m.unitId === selectedUnitId),
    [twin, selectedUnitId],
  )

  async function handleQuickMaintenance(event) {
    event.preventDefault()
    if (!selectedPropertyId || !selectedUnitId) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest('/maintenance', {
        method: 'POST',
        body: {
          propertyId: selectedPropertyId,
          unitId: selectedUnitId,
          roomLocation: maintForm.roomLocation,
          category: maintForm.category,
          priority: maintForm.priority,
          title: maintForm.title,
          description: maintForm.description,
        },
      })
      setShowQuickMaint(false)
      setMaintForm((f) => ({ ...f, title: '', description: '' }))
      setNotice(`Maintenance pin added to Unit ${selectedUnit?.unitNumber}.`)
      await refreshTwin(selectedPropertyId)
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
          <p className="eyebrow">Spatial Property Intelligence</p>
          <h1>3D Property Twin</h1>
          <p>Procedural architectural twin connected to live unit, rent, and maintenance data.</p>
        </div>
        <div className="action-row">
          <select
            aria-label="Select property"
            className="inline-select"
            value={selectedPropertyId}
            onChange={(e) => setSelectedPropertyId(e.target.value)}
          >
            {properties.map((p) => (
              <option key={p.id} value={p.id}>{p.name}</option>
            ))}
          </select>
          <button
            className="btn-secondary btn-sm"
            onClick={() => setRenderMode((m) => (m === '3d' ? '2d' : '3d'))}
            type="button"
          >
            {renderMode === '3d' ? '2D Floor Grid' : '3D View'}
          </button>
        </div>
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {loading ? (
        <section className="panel"><p className="muted-copy">Loading spatial twin…</p></section>
      ) : !twin ? (
        <section className="panel empty-state">
          <h2>No property available</h2>
          <p>Create or join a property to explore its interactive 3D twin.</p>
        </section>
      ) : (
        <div className="twin-layout">
          <section className="panel twin-stage-panel">
            <div className="panel-heading">
              <div>
                <h2>{twin.property.name}</h2>
                <p>Procedural 3D representation · Drag to orbit, scroll to zoom, click any unit or pin</p>
              </div>
              <div className="action-row">
                <select
                  aria-label="Color mode"
                  className="inline-select"
                  value={viewMode}
                  onChange={(e) => setViewMode(e.target.value)}
                >
                  <option value="occupancy">Occupancy & Rent</option>
                  <option value="condition">Condition & Issues</option>
                </select>
                <select
                  aria-label="Filter by floor"
                  className="inline-select"
                  value={selectedFloor}
                  onChange={(e) => setSelectedFloor(e.target.value)}
                >
                  <option value="ALL">All floors</option>
                  {floors.map((f) => (
                    <option key={f} value={String(f)}>Floor {f}</option>
                  ))}
                </select>
              </div>
            </div>

            {renderMode === '3d' ? (
              <BuildingCanvas
                units={twin.units || []}
                maintenance={twin.maintenance || []}
                selectedFloor={selectedFloor}
                selectedUnitId={selectedUnitId}
                viewMode={viewMode}
                onSelectUnit={(id) => setSelectedUnitId(id)}
              />
            ) : (
              <div className="floor-grid-fallback">
                {floors
                  .filter((f) => selectedFloor === 'ALL' || Number(selectedFloor) === f)
                  .map((floorNum) => (
                    <div className="floor-row" key={floorNum}>
                      <span className="floor-row-label">Floor {floorNum}</span>
                      <div className="floor-units-row">
                        {(twin.units || [])
                          .filter((u) => u.floorNumber === floorNum)
                          .map((u) => (
                            <button
                              key={u.id}
                              type="button"
                              className={`unit-tile ${u.id === selectedUnitId ? 'is-selected' : ''} status-${u.status.toLowerCase()}`}
                              onClick={() => setSelectedUnitId(u.id)}
                            >
                              <strong>Unit {u.unitNumber}</strong>
                              <span>{u.openMaintenanceCount > 0 ? `${u.openMaintenanceCount} issue(s)` : u.status}</span>
                            </button>
                          ))}
                      </div>
                    </div>
                  ))}
              </div>
            )}

            <div className="twin-legend">
              <span><i className="legend-dot" style={{ background: '#368051' }} /> Healthy / Paid</span>
              <span><i className="legend-dot" style={{ background: '#d29d46' }} /> Rent Due / Fair</span>
              <span><i className="legend-dot" style={{ background: '#c24135' }} /> Overdue / Needs Repair</span>
              <span><i className="legend-dot" style={{ background: '#9aa59d' }} /> Vacant</span>
            </div>
          </section>

          <aside className="panel twin-inspector">
            {selectedUnit ? (
              <div className="page-stack">
                <div className="panel-heading">
                  <div>
                    <h2>Unit {selectedUnit.unitNumber}</h2>
                    <p>Floor {selectedUnit.floorNumber} · {selectedUnit.bedrooms} bd / {selectedUnit.bathrooms} ba</p>
                  </div>
                  <span className={`status-pill status-${selectedUnit.status.toLowerCase()}`}>
                    {selectedUnit.status}
                  </span>
                </div>

                <dl className="inspector-meta">
                  <div>
                    <dt>Tenant</dt>
                    <dd>{selectedUnit.tenantName || (selectedUnit.status === 'OCCUPIED' ? 'Private' : 'Vacant')}</dd>
                  </div>
                  <div>
                    <dt>Monthly rent</dt>
                    <dd>{formatCurrencyCents(selectedUnit.monthlyRentCents)}</dd>
                  </div>
                  <div>
                    <dt>Rent status</dt>
                    <dd>{selectedUnit.rentStatus}</dd>
                  </div>
                  <div>
                    <dt>Condition</dt>
                    <dd>{selectedUnit.conditionRating}</dd>
                  </div>
                </dl>

                <div className="panel-heading" style={{ marginBottom: 0 }}>
                  <div>
                    <h2>Unit issues ({unitMaintenance.length})</h2>
                  </div>
                  <button
                    className="btn-primary btn-sm"
                    onClick={() => setShowQuickMaint((v) => !v)}
                    type="button"
                  >
                    {showQuickMaint ? 'Cancel' : '+ Pin issue'}
                  </button>
                </div>

                {showQuickMaint ? (
                  <form className="page-stack" onSubmit={handleQuickMaintenance}>
                    <label className="form-field">
                      <span>Room / Location</span>
                      <input
                        required
                        value={maintForm.roomLocation}
                        onChange={(e) => setMaintForm((f) => ({ ...f, roomLocation: e.target.value }))}
                      />
                    </label>
                    <label className="form-field">
                      <span>Priority</span>
                      <select
                        value={maintForm.priority}
                        onChange={(e) => setMaintForm((f) => ({ ...f, priority: e.target.value }))}
                      >
                        <option value="LOW">LOW</option>
                        <option value="MEDIUM">MEDIUM</option>
                        <option value="HIGH">HIGH</option>
                        <option value="URGENT">URGENT</option>
                      </select>
                    </label>
                    <label className="form-field">
                      <span>Title</span>
                      <input
                        placeholder="Issue title"
                        required
                        value={maintForm.title}
                        onChange={(e) => setMaintForm((f) => ({ ...f, title: e.target.value }))}
                      />
                    </label>
                    <label className="form-field">
                      <span>Description</span>
                      <textarea
                        rows={2}
                        required
                        value={maintForm.description}
                        onChange={(e) => setMaintForm((f) => ({ ...f, description: e.target.value }))}
                      />
                    </label>
                    <button className="btn-primary btn-sm" disabled={submitting} type="submit">
                      {submitting ? 'Pinning…' : 'Create maintenance pin'}
                    </button>
                  </form>
                ) : null}

                {unitMaintenance.length === 0 ? (
                  <p className="muted-copy">No maintenance issues for this unit.</p>
                ) : (
                  <div className="activity-list">
                    {unitMaintenance.map((m) => (
                      <div className="activity-item" key={m.id}>
                        <span className="activity-marker" aria-hidden="true">!</span>
                        <div className="activity-copy">
                          <strong>{m.title}</strong>
                          <span>{m.roomLocation} · {m.priority} · {m.status}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            ) : (
              <p className="muted-copy">Click any unit in the 3D building to inspect its live operational data.</p>
            )}
          </aside>
        </div>
      )}
    </div>
  )
}

export default PropertyTwinPage
