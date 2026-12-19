import { useCallback, useEffect, useState } from 'react'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest } from '../../shared/api/client.js'
import { resizeImageForAI, runDefectInference } from './visionEngine.js'

const ROOM_LOCATIONS = ['Bathroom', 'Kitchen', 'Living Room', 'Bedroom', 'HVAC / Utility', 'Exterior / Common']
const CATEGORIES = ['PLUMBING', 'ELECTRICAL', 'HVAC', 'APPLIANCE', 'STRUCTURAL', 'GENERAL']
const SEVERITIES = ['LOW', 'MEDIUM', 'HIGH', 'URGENT']

function AIInspectorPage({ user, onOpenProperty3D, onOpenMaintenance }) {
  const isOwner = user.role === 'OWNER'
  const { showToast } = useToast()
  const [properties, setProperties] = useState([])
  const [units, setUnits] = useState([])
  const [inspections, setInspections] = useState([])
  const [selectedPropertyId, setSelectedPropertyId] = useState('')
  const [selectedUnitId, setSelectedUnitId] = useState('')
  const [roomLocation, setRoomLocation] = useState('Bathroom')
  const [previewUrl, setPreviewUrl] = useState('')
  const [stageText, setStageText] = useState('')
  const [analyzing, setAnalyzing] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [activeResult, setActiveResult] = useState(null)
  const [confirmForm, setConfirmForm] = useState({
    roomLocation: 'Bathroom',
    category: 'PLUMBING',
    severity: 'HIGH',
    title: '',
    description: '',
  })
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const loadHistory = useCallback(async () => {
    try {
      const res = await apiRequest('/ai-inspections')
      setInspections(res.inspections || [])
    } catch (err) {
      setError(err.message)
    }
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([
      apiRequest('/properties'),
      apiRequest('/ai-inspections'),
      !isOwner ? apiRequest('/tenants') : Promise.resolve({ tenants: [] }),
    ])
      .then(([propRes, aiRes, tenantRes]) => {
        if (!active) return
        const propList = propRes.properties || []
        setProperties(propList)
        setInspections(aiRes.inspections || [])
        const myLease = (tenantRes.tenants || []).find((t) => t.unitId)
        if (myLease) {
          setSelectedPropertyId(myLease.propertyId)
          setSelectedUnitId(myLease.unitId)
        } else if (propList.length > 0) {
          setSelectedPropertyId(propList[0].id)
        }
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
    return () => {
      active = false
    }
  }, [isOwner])

  useEffect(() => {
    if (!selectedPropertyId) return
    let active = true
    apiRequest(`/properties/${selectedPropertyId}`)
      .then((detail) => {
        if (!active) return
        const list = detail.units || []
        setUnits(list)
        if (!selectedUnitId && list.length > 0) {
          setSelectedUnitId(list[0].id)
        }
      })
      .catch(() => {
        if (active) setUnits([])
      })
    return () => {
      active = false
    }
  }, [selectedPropertyId, selectedUnitId])

  async function handleFileSelect(event) {
    const file = event.target.files?.[0]
    if (!file) return
    setError('')
    setNotice('')
    setActiveResult(null)
    try {
      const resized = await resizeImageForAI(file)
      setPreviewUrl(resized)
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleAnalyze(event) {
    event.preventDefault()
    if (!previewUrl || !selectedPropertyId) return
    setAnalyzing(true)
    setError('')
    setNotice('')
    try {
      const cv = await runDefectInference(previewUrl, setStageText)
      setStageText('Retrieving unit history & generating report…')
      const res = await apiRequest('/ai-inspections/analyze', {
        method: 'POST',
        body: {
          propertyId: selectedPropertyId,
          unitId: selectedUnitId,
          roomLocation,
          detectedDefect: cv.detectedDefect,
          recommendedCategory: '',
          estimatedSeverity: cv.estimatedSeverity,
          confidenceScore: cv.confidenceScore,
          detections: cv.detections,
          modelName: cv.modelName,
          modelVersion: cv.modelVersion,
          inferenceRuntime: cv.inferenceRuntime,
          inferenceLatencyMs: cv.inferenceLatencyMs,
          imageData: previewUrl,
        },
      })
      const saved = res.inspection
      setActiveResult(saved)
      setConfirmForm({
        roomLocation: saved.roomLocation,
        category: saved.recommendedCategory,
        severity: saved.estimatedSeverity,
        title: `AI Detected: ${saved.detectedDefect.replace(/_/g, ' ')} (${saved.roomLocation})`,
        description: saved.aiReport,
      })
      await loadHistory()
      showToast(`Analysis complete (${saved.inferenceRuntime}, ${saved.inferenceLatencyMs} ms).`)
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
    } finally {
      setAnalyzing(false)
      setStageText('')
    }
  }

  async function handleConfirmTicket(event) {
    event.preventDefault()
    if (!activeResult) return
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      const res = await apiRequest(`/ai-inspections/${activeResult.id}/confirm`, {
        method: 'POST',
        body: confirmForm,
      })
      setActiveResult(res.inspection)
      setNotice('Maintenance request created and pinned to the 3D Digital Twin.')
      showToast('Maintenance request created and pinned to 3D Twin.')
      await loadHistory()
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
    } finally {
      setSubmitting(false)
    }
  }

  async function handleOwnerReview(id, status) {
    setSubmitting(true)
    setError('')
    try {
      await apiRequest(`/ai-inspections/${id}/review`, {
        method: 'PATCH',
        body: {
          status,
          reviewNote: status === 'APPROVED' ? 'Verified by property owner' : 'Dismissed after manual review',
        },
      })
      setNotice(`AI inspection ${status.toLowerCase()}.`)
      showToast(`AI inspection ${status.toLowerCase()}.`)
      await loadHistory()
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">Edge Computer Vision · Spatial Automation</p>
          <h1>AI Property Inspector</h1>
          <p>
            Upload a property defect photo for on-device ONNX inference, historical unit context, and 3D Digital Twin mapping.
          </p>
        </div>
        {onOpenProperty3D && selectedPropertyId ? (
          <button className="btn-secondary" onClick={() => onOpenProperty3D(selectedPropertyId)} type="button">
            Open 3D Twin
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      <div className="dashboard-grid">
        {/* UPLOAD & INFERENCE PANEL */}
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>1. Capture or Upload Defect Photo</h2>
              <p>Runs locally in your browser via ONNX Runtime Web (WebGPU / WASM)</p>
            </div>
          </div>

          <form className="form-grid" onSubmit={handleAnalyze}>
            <label className="form-field">
              <span>Property</span>
              <select
                required
                value={selectedPropertyId}
                onChange={(e) => {
                  setSelectedPropertyId(e.target.value)
                  setSelectedUnitId('')
                }}
              >
                {properties.map((p) => (
                  <option key={p.id} value={p.id}>{p.name}</option>
                ))}
              </select>
            </label>

            <label className="form-field">
              <span>Unit</span>
              <select value={selectedUnitId} onChange={(e) => setSelectedUnitId(e.target.value)}>
                <option value="">Building / Common area</option>
                {units.map((u) => (
                  <option key={u.id} value={u.id}>Unit {u.unitNumber} (Floor {u.floorNumber})</option>
                ))}
              </select>
            </label>

            <label className="form-field">
              <span>Affected Room</span>
              <select value={roomLocation} onChange={(e) => setRoomLocation(e.target.value)}>
                {ROOM_LOCATIONS.map((r) => (
                  <option key={r} value={r}>{r}</option>
                ))}
              </select>
            </label>

            <label className="form-field">
              <span>Defect Photograph</span>
              <input
                accept="image/jpeg,image/png,image/webp"
                capture="environment"
                onChange={handleFileSelect}
                type="file"
              />
            </label>

            {previewUrl ? (
              <div className="form-field form-field-full">
                <div className="ai-preview-wrap">
                  <img alt="Defect preview" src={previewUrl} />
                  {activeResult?.detections?.length ? (
                    <svg className="ai-bbox-overlay" viewBox="0 0 100 100" preserveAspectRatio="none">
                      {activeResult.detections.map((d, i) => {
                        const [x, y, w, h] = d.bbox || [0.25, 0.25, 0.3, 0.3]
                        return (
                          <g key={`${d.label}-${i}`}>
                            <rect
                              x={x * 100}
                              y={y * 100}
                              width={w * 100}
                              height={h * 100}
                              fill="none"
                              stroke={i === 0 ? '#c24135' : '#d29d46'}
                              strokeWidth="0.9"
                            />
                            <text
                              x={x * 100 + 1}
                              y={Math.max(4, y * 100 + 4)}
                              fill="#ffffff"
                              fontSize="3.4"
                              fontWeight="700"
                            >
                              {d.label.replace(/_/g, ' ')} {Math.round(d.confidence * 100)}%
                            </text>
                          </g>
                        )
                      })}
                    </svg>
                  ) : null}
                </div>
              </div>
            ) : null}

            <div className="form-actions form-field-full">
              <button
                className="btn-primary"
                disabled={analyzing || !previewUrl || !selectedPropertyId}
                type="submit"
              >
                {analyzing ? stageText || 'Analyzing…' : 'Analyze with AI Inspector'}
              </button>
            </div>
          </form>
        </section>

        {/* DETECTION RESULT & CONFIRMATION PANEL */}
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>2. Inspection Findings & Ticket Confirmation</h2>
              <p>Review AI findings and confirm before creating a maintenance request</p>
            </div>
          </div>

          {!activeResult ? (
            <div className="empty-state">
              <p>Upload a defect image and click <strong>Analyze with AI Inspector</strong> to inspect results and unit history.</p>
            </div>
          ) : (
            <div className="page-stack" style={{ gap: 12 }}>
              <div className="action-row">
                <span className={`status-pill status-${activeResult.estimatedSeverity.toLowerCase()}`}>
                  {activeResult.estimatedSeverity} SEVERITY
                </span>
                <span className="badge-neutral">
                  {activeResult.detectedDefect.replace(/_/g, ' ')} · {Math.round(activeResult.confidenceScore * 100)}% CONFIDENCE
                </span>
                <span className="badge-neutral">
                  {activeResult.inferenceRuntime} · {activeResult.inferenceLatencyMs} ms
                </span>
              </div>

              {activeResult.lowConfidence ? (
                <p className="alert-banner alert-error" role="alert">
                  Low confidence (&lt;65%). Manual verification is required—please review or adjust fields below.
                </p>
              ) : null}

              <div className="ai-report-box">
                <strong>Intelligent Property Report</strong>
                <p>{activeResult.aiReport}</p>
                <span><strong>Recommended Action:</strong> {activeResult.recommendedAction}</span>
                <span className="muted-copy">
                  Model: {activeResult.modelName} v{activeResult.modelVersion} · Estimates only, not a certified structural or electrical safety inspection.
                </span>
              </div>

              {activeResult.status === 'ANALYZED' ? (
                <form className="form-grid" onSubmit={handleConfirmTicket}>
                  <label className="form-field">
                    <span>Confirm Room</span>
                    <select
                      value={confirmForm.roomLocation}
                      onChange={(e) => setConfirmForm((f) => ({ ...f, roomLocation: e.target.value }))}
                    >
                      {ROOM_LOCATIONS.map((r) => (
                        <option key={r} value={r}>{r}</option>
                      ))}
                    </select>
                  </label>
                  <label className="form-field">
                    <span>Confirm Category</span>
                    <select
                      value={confirmForm.category}
                      onChange={(e) => setConfirmForm((f) => ({ ...f, category: e.target.value }))}
                    >
                      {CATEGORIES.map((c) => (
                        <option key={c} value={c}>{c}</option>
                      ))}
                    </select>
                  </label>
                  <label className="form-field">
                    <span>Confirm Severity</span>
                    <select
                      value={confirmForm.severity}
                      onChange={(e) => setConfirmForm((f) => ({ ...f, severity: e.target.value }))}
                    >
                      {SEVERITIES.map((s) => (
                        <option key={s} value={s}>{s}</option>
                      ))}
                    </select>
                  </label>
                  <label className="form-field">
                    <span>Ticket Title</span>
                    <input
                      required
                      value={confirmForm.title}
                      onChange={(e) => setConfirmForm((f) => ({ ...f, title: e.target.value }))}
                    />
                  </label>
                  <div className="form-actions form-field-full">
                    <button
                      className="btn-secondary"
                      onClick={() => setActiveResult(null)}
                      type="button"
                    >
                      Analyze Again
                    </button>
                    <button className="btn-primary" disabled={submitting} type="submit">
                      {submitting ? 'Creating…' : 'Confirm & Create Maintenance Request'}
                    </button>
                  </div>
                </form>
              ) : (
                <div className="action-row">
                  <span className="status-pill status-occupied">Ticket Linked ({activeResult.status})</span>
                  {onOpenProperty3D ? (
                    <button className="btn-secondary btn-sm" onClick={() => onOpenProperty3D(activeResult.propertyId)} type="button">
                      View Pin in 3D Twin
                    </button>
                  ) : null}
                  {onOpenMaintenance ? (
                    <button className="btn-primary btn-sm" onClick={onOpenMaintenance} type="button">
                      Open Maintenance Workflow
                    </button>
                  ) : null}
                </div>
              )}
            </div>
          )}
        </section>
      </div>

      {/* RECENT AI INSPECTIONS & OWNER REVIEW */}
      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>{isOwner ? `AI Inspection Review Queue (${inspections.length})` : `My AI Inspections (${inspections.length})`}</h2>
            <p>All AI-analyzed property defects with confidence, runtime, and ticket linkage</p>
          </div>
        </div>

        {inspections.length === 0 ? (
          <p className="muted-copy">No AI property inspections recorded yet.</p>
        ) : (
          <div className="table-wrap">
            <table className="property-table">
              <thead>
                <tr>
                  <th scope="col">PHOTO</th>
                  <th scope="col">LOCATION</th>
                  <th scope="col">DEFECT & CONFIDENCE</th>
                  <th scope="col">RUNTIME</th>
                  <th scope="col">STATUS</th>
                  <th scope="col">ACTIONS</th>
                </tr>
              </thead>
              <tbody>
                {inspections.map((ins) => (
                  <tr key={ins.id}>
                    <td>
                      {ins.imageData ? (
                        <img alt={ins.detectedDefect} className="ai-thumb" src={ins.imageData} />
                      ) : (
                        '—'
                      )}
                    </td>
                    <td>
                      <span className="property-name">{ins.propertyName}</span>
                      <br />
                      {ins.unitNumber ? `Unit ${ins.unitNumber} · ` : ''}{ins.roomLocation}
                    </td>
                    <td>
                      <strong>{ins.detectedDefect.replace(/_/g, ' ')}</strong>
                      <br />
                      {Math.round(ins.confidenceScore * 100)}% · {ins.estimatedSeverity}
                      {ins.lowConfidence ? ' (Review)' : ''}
                    </td>
                    <td>{ins.inferenceRuntime} · {ins.inferenceLatencyMs}ms</td>
                    <td>
                      <span className={`status-pill status-${ins.status.toLowerCase()}`}>{ins.status}</span>
                    </td>
                    <td>
                      <div className="action-row">
                        <button
                          className="btn-secondary btn-sm"
                          onClick={() => setActiveResult(ins)}
                          type="button"
                        >
                          View
                        </button>
                        {isOwner && ins.status !== 'APPROVED' && ins.status !== 'REJECTED' ? (
                          <>
                            <button
                              className="btn-primary btn-sm"
                              disabled={submitting}
                              onClick={() => handleOwnerReview(ins.id, 'APPROVED')}
                              type="button"
                            >
                              Approve
                            </button>
                            <button
                              className="btn-danger btn-sm"
                              disabled={submitting}
                              onClick={() => handleOwnerReview(ins.id, 'REJECTED')}
                              type="button"
                            >
                              Reject
                            </button>
                          </>
                        ) : null}
                      </div>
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

export default AIInspectorPage
