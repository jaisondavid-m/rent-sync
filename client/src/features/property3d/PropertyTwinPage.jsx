import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'
import BuildingCanvas from './BuildingCanvas.jsx'

const FLOOR_LABELS = {
  1: 'Ground / 1st Floor',
  2: '2nd Floor',
  3: '3rd Floor',
}

function PropertyTwinPage({ initialPropertyId = null, onClose = null }) {
  const explorerRef = useRef(null)
  const [properties, setProperties] = useState([])
  const [selectedPropertyId, setSelectedPropertyId] = useState(initialPropertyId || '')
  const [twin, setTwin] = useState(null)
  const [selectedFloor, setSelectedFloor] = useState('ALL')
  const [selectedUnitId, setSelectedUnitId] = useState('')
  const [selectedMaintId, setSelectedMaintId] = useState('')
  const [filterMode, setFilterMode] = useState('occupancy')
  const [exploded, setExploded] = useState(false)
  const [renderMode, setRenderMode] = useState('3d')
  const [cameraPreset, setCameraPreset] = useState('isometric')
  const [cameraTrigger, setCameraTrigger] = useState(0)
  const [introActive, setIntroActive] = useState(() => {
    if (typeof window === 'undefined') return false
    return !window.matchMedia('(prefers-reduced-motion: reduce)').matches
  })
  const [layers, setLayers] = useState({
    exterior: true,
    interiors: true,
    markers: true,
    landscaping: true,
  })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [showQuickMaint, setShowQuickMaint] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [maintForm, setMaintForm] = useState({
    roomLocation: 'Bathroom',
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
        setSelectedUnitId('')
        setSelectedMaintId('')
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
    return () => {
      active = false
    }
  }, [selectedPropertyId])

  const floorsSummary = useMemo(() => {
    const map = new Map()
    for (const u of twin?.units || []) {
      const fl = u.floorNumber || 1
      if (!map.has(fl)) map.set(fl, { floor: fl, total: 0, occupied: 0, issues: 0 })
      const entry = map.get(fl)
      entry.total++
      if (u.status === 'OCCUPIED') entry.occupied++
      entry.issues += u.openMaintenanceCount || 0
    }
    return Array.from(map.values()).sort((a, b) => a.floor - b.floor)
  }, [twin])

  const selectedUnit = useMemo(
    () => (twin?.units || []).find((u) => u.id === selectedUnitId) || null,
    [twin, selectedUnitId],
  )

  const unitMaintenance = useMemo(
    () => (twin?.maintenance || []).filter((m) => m.unitId === selectedUnitId),
    [twin, selectedUnitId],
  )

  const unitInspection = useMemo(() => {
    if (!selectedUnitId) return null
    return (twin?.inspections || []).find((ins) => ins.unitId === selectedUnitId) || null
  }, [twin, selectedUnitId])

  const propertyOccupancyPct = useMemo(() => {
    const units = twin?.units || []
    if (units.length === 0) return 0
    const occ = units.filter((u) => u.status === 'OCCUPIED').length
    return Math.round((occ / units.length) * 100)
  }, [twin])

  function triggerCamera(preset) {
    setCameraPreset(preset)
    setCameraTrigger((n) => n + 1)
  }

  function resetOverview() {
    setSelectedUnitId('')
    setSelectedMaintId('')
    setSelectedFloor('ALL')
    triggerCamera('isometric')
  }

  function toggleFullscreen() {
    const el = explorerRef.current
    if (!el) return
    if (document.fullscreenElement) {
      document.exitFullscreen?.()
    } else {
      el.requestFullscreen?.()
    }
  }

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
    <div className="twin-explorer-root" ref={explorerRef}>
      {/* HEADER */}
      <header className="twin-header panel">
        <div className="twin-header-main">
          <div>
            <p className="eyebrow">Spatial Property Intelligence · Procedural Architectural Twin</p>
            <div className="action-row">
              <h1>{twin?.property?.name || '3D Property Twin'}</h1>
              {twin?.property ? (
                <span className="badge-neutral">{twin.property.propertyType.replace('_', ' ')}</span>
              ) : null}
            </div>
            <p className="muted-copy">{twin?.property?.address || 'Select a property to inspect'}</p>
          </div>

          <div className="twin-header-stats">
            {twin?.property ? (
              <>
                <div className="twin-stat-chip">
                  <span>Floors</span>
                  <strong>{twin.property.floors}</strong>
                </div>
                <div className="twin-stat-chip">
                  <span>Units</span>
                  <strong>{twin.units?.length || 0}</strong>
                </div>
                <div className="twin-stat-chip">
                  <span>Occupancy</span>
                  <strong>{propertyOccupancyPct}%</strong>
                </div>
              </>
            ) : null}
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
            {renderMode === '3d' ? (
              <button
                className="btn-secondary btn-sm"
                onClick={() => setIntroActive(true)}
                type="button"
              >
                Replay Intro
              </button>
            ) : null}
            {onClose ? (
              <button className="btn-secondary btn-sm" onClick={onClose} type="button">
                Close
              </button>
            ) : null}
          </div>
        </div>
      </header>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {loading ? (
        <section className="panel"><p className="muted-copy">Loading architectural twin…</p></section>
      ) : !twin ? (
        <section className="panel empty-state">
          <h2>No property available</h2>
          <p>Create or join a property to explore its interactive 3D twin.</p>
        </section>
      ) : (
        <div className="twin-workspace">
          {/* LEFT TOOLBAR: FLOOR EXPLORER, LAYERS, FILTERS */}
          <aside className="panel twin-left-panel" aria-label="Floor and layer controls">
            <div className="twin-sidebar-section">
              <h3>Floor Explorer</h3>
              <div className="floor-nav-list">
                <button
                  className={`floor-nav-item ${selectedFloor === 'ALL' ? 'is-active' : ''}`}
                  onClick={() => {
                    setSelectedFloor('ALL')
                    setSelectedUnitId('')
                    triggerCamera('isometric')
                  }}
                  type="button"
                >
                  <span>Building Overview</span>
                  <span className="muted-copy">{twin.units?.length || 0} units</span>
                </button>
                {floorsSummary.map((fl) => (
                  <button
                    className={`floor-nav-item ${String(selectedFloor) === String(fl.floor) ? 'is-active' : ''}`}
                    key={fl.floor}
                    onClick={() => {
                      setSelectedFloor(String(fl.floor))
                      setSelectedUnitId('')
                    }}
                    type="button"
                  >
                    <span>{FLOOR_LABELS[fl.floor] || `Floor ${fl.floor}`}</span>
                    <span className="muted-copy">
                      {fl.occupied}/{fl.total} occ{fl.issues > 0 ? ` · ${fl.issues} issue` : ''}
                    </span>
                  </button>
                ))}
              </div>
            </div>

            <div className="twin-sidebar-section">
              <h3>Visualization Mode</h3>
              <div className="filter-pill-stack">
                {[
                  { id: 'occupancy', label: 'Occupancy & Rent' },
                  { id: 'maintenance', label: 'Maintenance Load' },
                  { id: 'inspection', label: 'Inspection Condition' },
                ].map((m) => (
                  <button
                    className={`filter-pill ${filterMode === m.id ? 'is-active' : ''}`}
                    key={m.id}
                    onClick={() => setFilterMode(m.id)}
                    type="button"
                  >
                    {m.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="twin-sidebar-section">
              <h3>Architectural Layers</h3>
              <div className="layer-toggle-list">
                {[
                  { key: 'exterior', label: 'Exterior Walls & Glass' },
                  { key: 'interiors', label: 'Room Partitions & Layout' },
                  { key: 'markers', label: 'Maintenance Pins' },
                  { key: 'landscaping', label: 'Site & Landscaping' },
                ].map(({ key, label }) => (
                  <label className="layer-checkbox" key={key}>
                    <input
                      type="checkbox"
                      checked={layers[key]}
                      onChange={(e) => setLayers((prev) => ({ ...prev, [key]: e.target.checked }))}
                    />
                    <span>{label}</span>
                  </label>
                ))}
              </div>
            </div>
          </aside>

          {/* CENTER 3D VIEWPORT */}
          <section className="panel twin-stage-panel" style={{ position: 'relative' }}>
            {renderMode === '3d' && introActive ? (
              <div className="twin-intro-overlay" role="region" aria-label="Cinematic property presentation">
                <div className="twin-intro-card">
                  <p className="eyebrow" style={{ color: '#bedac2', marginBottom: 6 }}>
                    Architectural Digital Twin · Propcare NW
                  </p>
                  <h2>{twin.property.name}</h2>
                  <p>{twin.property.address}</p>
                  <div className="twin-intro-stats">
                    <span><strong>{twin.property.floors}</strong> Floors</span>
                    <span><strong>{twin.units?.length || 0}</strong> Units</span>
                    <span><strong>{propertyOccupancyPct}%</strong> Occupied</span>
                  </div>
                </div>
                <button
                  className="twin-skip-btn"
                  onClick={() => setIntroActive(false)}
                  type="button"
                >
                  Skip intro
                </button>
              </div>
            ) : null}

            {renderMode === '3d' ? (
              <BuildingCanvas
                units={twin.units || []}
                maintenance={twin.maintenance || []}
                aiInspections={twin.aiInspections || []}
                selectedFloor={selectedFloor}
                selectedUnitId={selectedUnitId}
                filterMode={filterMode}
                exploded={exploded}
                layers={layers}
                cameraPreset={cameraPreset}
                cameraTrigger={cameraTrigger}
                introActive={introActive}
                onIntroComplete={() => setIntroActive(false)}
                onSelectUnit={(id) => {
                  setSelectedUnitId(id)
                  setSelectedMaintId('')
                }}
                onInspectUnit={(id) => {
                  setSelectedUnitId(id)
                  setSelectedMaintId('')
                  setLayers((prev) => ({ ...prev, exterior: false, interiors: true }))
                  triggerCamera('interior')
                }}
                onSelectMaintenance={(req) => {
                  setSelectedMaintId(req.id)
                }}
              />
            ) : (
              <div className="floor-grid-fallback">
                {floorsSummary
                  .filter((f) => selectedFloor === 'ALL' || Number(selectedFloor) === f.floor)
                  .map((fl) => (
                    <div className="floor-row" key={fl.floor}>
                      <span className="floor-row-label">{FLOOR_LABELS[fl.floor] || `Floor ${fl.floor}`}</span>
                      <div className="floor-units-row">
                        {(twin.units || [])
                          .filter((u) => u.floorNumber === fl.floor)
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

            {/* FOOTER CONTROLS & LEGEND */}
            <div className="twin-controls-bar">
              <div className="action-row">
                <button className="btn-secondary btn-sm" onClick={() => triggerCamera('aerial')} type="button">
                  Aerial
                </button>
                <button className="btn-secondary btn-sm" onClick={() => triggerCamera('isometric')} type="button">
                  Isometric
                </button>
                <button className="btn-secondary btn-sm" onClick={() => triggerCamera('front')} type="button">
                  Front
                </button>
                <button className="btn-secondary btn-sm" onClick={() => triggerCamera('side')} type="button">
                  Side
                </button>
                <button className="btn-secondary btn-sm" onClick={() => triggerCamera('top')} type="button">
                  Top
                </button>
                <button
                  className="btn-secondary btn-sm"
                  onClick={() => {
                    setLayers((prev) => ({ ...prev, exterior: !prev.exterior, interiors: true }))
                    if (layers.exterior) triggerCamera('interior')
                  }}
                  type="button"
                >
                  {layers.exterior ? 'Cutaway' : 'Exterior'}
                </button>
                <button className="btn-secondary btn-sm" onClick={resetOverview} type="button">
                  Reset
                </button>
              </div>
              <div className="action-row">
                <button
                  aria-pressed={exploded}
                  className={exploded ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'}
                  onClick={() => setExploded((v) => !v)}
                  type="button"
                >
                  {exploded ? 'Assemble Building' : 'Exploded View'}
                </button>
                <button
                  className="btn-secondary btn-sm"
                  onClick={() => setRenderMode((m) => (m === '3d' ? '2d' : '3d'))}
                  type="button"
                >
                  {renderMode === '3d' ? '2D Grid' : '3D View'}
                </button>
                <button className="btn-secondary btn-sm" onClick={toggleFullscreen} type="button">
                  Fullscreen
                </button>
              </div>
            </div>

            <div className="twin-legend" aria-label="Status and marker legend">
              <span><i className="legend-dot" style={{ background: '#368051' }} /> Occupied / Good</span>
              <span><i className="legend-dot" style={{ background: '#d29d46' }} /> Rent Due / Fair</span>
              <span><i className="legend-dot" style={{ background: '#c24135' }} /> Overdue / Needs Repair</span>
              <span><i className="legend-dot" style={{ background: '#8a958d' }} /> Vacant</span>
              <span><i className="legend-diamond" /> High/Urgent Ticket Pin</span>
            </div>
          </section>

          {/* RIGHT CONTEXTUAL DETAIL PANEL */}
          <aside className="panel twin-inspector" aria-label="Unit and property details">
            {selectedUnit ? (
              <div className="page-stack">
                <div className="panel-heading">
                  <div>
                    <p className="eyebrow" style={{ marginBottom: 4 }}>Unit Information</p>
                    <h2>Unit {selectedUnit.unitNumber}</h2>
                    <p>Floor {selectedUnit.floorNumber} · {selectedUnit.bedrooms} bd / {selectedUnit.bathrooms} ba</p>
                  </div>
                  <button className="btn-secondary btn-sm" onClick={resetOverview} type="button">
                    Overview
                  </button>
                </div>

                <dl className="inspector-meta">
                  <div>
                    <dt>Occupancy</dt>
                    <dd>{selectedUnit.status}</dd>
                  </div>
                  <div>
                    <dt>Tenant</dt>
                    <dd>{selectedUnit.tenantName || (selectedUnit.status === 'OCCUPIED' ? 'Authorized only' : 'Vacant')}</dd>
                  </div>
                  <div>
                    <dt>Monthly rent</dt>
                    <dd>{formatCurrencyCents(selectedUnit.monthlyRentCents)}</dd>
                  </div>
                  <div>
                    <dt>Lease / Rent</dt>
                    <dd>{selectedUnit.leaseStatus || '—'} · {selectedUnit.rentStatus}</dd>
                  </div>
                  <div>
                    <dt>Open issues</dt>
                    <dd>{selectedUnit.openMaintenanceCount}</dd>
                  </div>
                  <div>
                    <dt>Condition</dt>
                    <dd>{selectedUnit.conditionRating}</dd>
                  </div>
                </dl>

                {/* MAINTENANCE SECTION */}
                <div className="inspector-section">
                  <div className="panel-heading" style={{ marginBottom: 8 }}>
                    <h3>Maintenance ({unitMaintenance.length})</h3>
                    <button
                      className="btn-primary btn-sm"
                      onClick={() => setShowQuickMaint((v) => !v)}
                      type="button"
                    >
                      {showQuickMaint ? 'Cancel' : '+ Pin issue'}
                    </button>
                  </div>

                  {showQuickMaint ? (
                    <form className="page-stack" onSubmit={handleQuickMaintenance} style={{ marginBottom: 12 }}>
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
                          placeholder="Issue summary"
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
                      {unitMaintenance.map((m) => {
                        const aiMatch = (twin?.aiInspections || []).find((a) => a.maintenanceRequestId === m.id)
                        const isExpanded = selectedMaintId === m.id
                        return (
                          <div
                            className={`activity-item ${isExpanded ? 'is-highlighted-row' : ''}`}
                            key={m.id}
                            onClick={() => setSelectedMaintId(isExpanded ? null : m.id)}
                            style={{ cursor: 'pointer', flexWrap: 'wrap' }}
                          >
                            <span className={`status-pill status-${m.priority.toLowerCase()}`}>{m.priority}</span>
                            <div className="activity-copy" style={{ flex: 1 }}>
                              <div className="row-actions" style={{ justifyContent: 'space-between' }}>
                                <strong>{m.title}</strong>
                                {aiMatch ? (
                                  <span className="ai-badge">
                                    AI · {Math.round(Number(aiMatch.confidence) * 100)}%
                                  </span>
                                ) : null}
                              </div>
                              <span>
                                {m.roomLocation} · {m.status} · {m.updatedAt ? m.updatedAt.slice(0, 10) : ''}
                              </span>
                              {isExpanded ? <span>{m.description}</span> : null}
                              {isExpanded && aiMatch ? (
                                <div className="ai-report-box" style={{ marginTop: 8 }}>
                                  {aiMatch.imageData ? (
                                    <img
                                      alt={aiMatch.detectedDefect}
                                      src={aiMatch.imageData}
                                      style={{ width: '100%', maxHeight: 140, objectFit: 'cover', borderRadius: 6, marginBottom: 8 }}
                                    />
                                  ) : null}
                                  <p className="ai-report-text" style={{ fontSize: 12 }}>
                                    <strong>{aiMatch.detectedDefect.replaceAll('_', ' ')}</strong> · {aiMatch.estimatedSeverity} severity ({aiMatch.inferenceRuntime}, {aiMatch.inferenceMs} ms)
                                    {'\n'}
                                    {aiMatch.aiReport}
                                  </p>
                                  <p className="muted-copy" style={{ margin: 0, fontSize: 12 }}>
                                    <strong>Recommended:</strong> {aiMatch.recommendedAction}
                                  </p>
                                </div>
                              ) : null}
                            </div>
                          </div>
                        )
                      })}
                    </div>
                  )}
                </div>

                {/* INSPECTION SECTION */}
                <div className="inspector-section">
                  <h3>Latest Inspection</h3>
                  {unitInspection ? (
                    <div className="page-stack" style={{ gap: 8 }}>
                      <div className="action-row">
                        <span className={`status-pill status-${unitInspection.overallRating.toLowerCase()}`}>
                          {unitInspection.overallRating}
                        </span>
                        <strong style={{ fontSize: 12 }}>Score: {unitInspection.healthScore}/100</strong>
                        <span className="muted-copy">{unitInspection.inspectedAt?.slice(0, 10)}</span>
                      </div>
                      <p className="muted-copy" style={{ margin: 0 }}>{unitInspection.notes}</p>
                      {(unitInspection.items || []).filter((i) => i.defectDetected).length > 0 ? (
                        <div className="activity-list">
                          {(unitInspection.items || [])
                            .filter((i) => i.defectDetected)
                            .map((def) => (
                              <div className="activity-item" key={def.id}>
                                <span className="status-pill status-needs_repair">DEFECT</span>
                                <div className="activity-copy">
                                  <strong>{def.roomArea}</strong>
                                  <span>{def.notes || 'Follow-up repair recommended'}</span>
                                </div>
                              </div>
                            ))}
                        </div>
                      ) : null}
                    </div>
                  ) : (
                    <p className="muted-copy">No inspection recorded for this unit yet.</p>
                  )}
                </div>
              </div>
            ) : (
              <div className="page-stack">
                <div>
                  <p className="eyebrow" style={{ marginBottom: 4 }}>Building Overview</p>
                  <h2>{twin.property.name}</h2>
                  <p className="muted-copy" style={{ marginTop: 4 }}>
                    Click any apartment unit or maintenance marker in the 3D building to inspect live operational data.
                  </p>
                </div>

                <div className="inspector-section">
                  <h3>Active Maintenance ({(twin.maintenance || []).filter((m) => m.status !== 'RESOLVED' && m.status !== 'CANCELLED').length})</h3>
                  {(twin.maintenance || []).filter((m) => m.status !== 'RESOLVED' && m.status !== 'CANCELLED').length === 0 ? (
                    <p className="muted-copy">No open maintenance requests.</p>
                  ) : (
                    <div className="activity-list">
                      {(twin.maintenance || [])
                        .filter((m) => m.status !== 'RESOLVED' && m.status !== 'CANCELLED')
                        .slice(0, 6)
                        .map((m) => (
                          <button
                            className="notif-item"
                            key={m.id}
                            onClick={() => {
                              if (m.unitId) setSelectedUnitId(m.unitId)
                              setSelectedMaintId(m.id)
                            }}
                            type="button"
                          >
                            <strong>
                              {m.unitNumber ? `Unit ${m.unitNumber} · ` : ''}{m.title}
                            </strong>
                            <span>{m.roomLocation} · {m.priority} · {m.status}</span>
                          </button>
                        ))}
                    </div>
                  )}
                </div>

                <div className="inspector-section">
                  <h3>Recent Inspections ({(twin.inspections || []).length})</h3>
                  {(twin.inspections || []).length === 0 ? (
                    <p className="muted-copy">No inspections recorded yet.</p>
                  ) : (
                    <div className="activity-list">
                      {(twin.inspections || []).slice(0, 4).map((ins) => (
                        <button
                          className="notif-item"
                          key={ins.id}
                          onClick={() => {
                            if (ins.unitId) setSelectedUnitId(ins.unitId)
                          }}
                          type="button"
                        >
                          <strong>
                            {ins.unitNumber ? `Unit ${ins.unitNumber}` : 'Building-wide'} · {ins.healthScore}/100
                          </strong>
                          <span>{ins.overallRating} · {ins.inspectedAt?.slice(0, 10)}</span>
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            )}
          </aside>
        </div>
      )}
    </div>
  )
}

export default PropertyTwinPage
