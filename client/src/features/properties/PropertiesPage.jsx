import { useCallback, useEffect, useState } from 'react'
import ConfirmDialog from '../../components/ui/ConfirmDialog.jsx'
import LoadingSkeleton from '../../components/ui/LoadingSkeleton.jsx'
import { useToast } from '../../components/ui/toast.js'
import { apiRequest, formatCurrencyCents } from '../../shared/api/client.js'

const PROPERTY_TYPES = [
  { value: 'APARTMENT', label: 'Apartment' },
  { value: 'TOWNHOUSE', label: 'Townhouse' },
  { value: 'SINGLE_FAMILY', label: 'Single Family' },
  { value: 'COMMERCIAL', label: 'Commercial' },
  { value: 'MIXED_USE', label: 'Mixed Use' },
]

const UNIT_STATUSES = ['VACANT', 'OCCUPIED', 'MAINTENANCE']

function PropertiesPage({ user, initialPropertyId = null, onOpenProperty3D }) {
  const isOwner = user.role === 'OWNER'
  const [properties, setProperties] = useState([])
  const [selectedId, setSelectedId] = useState(initialPropertyId)
  const [detail, setDetail] = useState(null)
  const [loading, setLoading] = useState(true)
  const [detailLoading, setDetailLoading] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const { showToast } = useToast()
  const [confirmState, setConfirmState] = useState(null)
  const [showCreate, setShowCreate] = useState(false)
  const [editingProperty, setEditingProperty] = useState(false)
  const [showAddUnit, setShowAddUnit] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [createForm, setCreateForm] = useState({
    name: '',
    address: '',
    propertyType: 'APARTMENT',
    floors: 3,
    unitsPerFloor: 4,
    defaultRentDollars: 1850,
    description: '',
  })

  const [editForm, setEditForm] = useState({
    name: '',
    address: '',
    propertyType: 'APARTMENT',
    floors: 1,
    description: '',
  })

  const [unitForm, setUnitForm] = useState({
    unitNumber: '',
    floorNumber: 1,
    bedrooms: 1,
    bathrooms: 1,
    monthlyRentDollars: 1800,
    status: 'VACANT',
  })

  const loadProperties = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await apiRequest('/properties')
      setProperties(data.properties || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  const loadDetail = useCallback(async (propertyId) => {
    if (!propertyId) {
      setDetail(null)
      return
    }
    setDetailLoading(true)
    setError('')
    try {
      const data = await apiRequest(`/properties/${propertyId}`)
      setDetail(data)
      if (data?.property) {
        setEditForm({
          name: data.property.name,
          address: data.property.address,
          propertyType: data.property.propertyType,
          floors: data.property.floors,
          description: data.property.description || '',
        })
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setDetailLoading(false)
    }
  }, [])

  useEffect(() => {
    let active = true
    apiRequest('/properties')
      .then((data) => {
        if (active) setProperties(data.properties || [])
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
    if (!selectedId) {
      return
    }
    let active = true
    apiRequest(`/properties/${selectedId}`)
      .then((data) => {
        if (!active) return
        setDetail(data)
        if (data?.property) {
          setEditForm({
            name: data.property.name,
            address: data.property.address,
            propertyType: data.property.propertyType,
            floors: data.property.floors,
            description: data.property.description || '',
          })
        }
      })
      .catch((err) => {
        if (active) setError(err.message)
      })
      .finally(() => {
        if (active) setDetailLoading(false)
      })
    return () => {
      active = false
    }
  }, [selectedId])

  async function handleCreateProperty(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      const result = await apiRequest('/properties', {
        method: 'POST',
        body: {
          name: createForm.name,
          address: createForm.address,
          propertyType: createForm.propertyType,
          floors: Number(createForm.floors),
          unitsPerFloor: Number(createForm.unitsPerFloor),
          defaultRentCents: Math.round(Number(createForm.defaultRentDollars || 0) * 100),
          description: createForm.description,
        },
      })
      setShowCreate(false)
      setCreateForm({
        name: '',
        address: '',
        propertyType: 'APARTMENT',
        floors: 3,
        unitsPerFloor: 4,
        defaultRentDollars: 1850,
        description: '',
      })
      setNotice('Property created successfully.')
      await loadProperties()
      if (result?.property?.id) {
        setSelectedId(result.property.id)
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleUpdateProperty(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/properties/${selectedId}`, {
        method: 'PATCH',
        body: {
          name: editForm.name,
          address: editForm.address,
          propertyType: editForm.propertyType,
          floors: Number(editForm.floors),
          description: editForm.description,
        },
      })
      setEditingProperty(false)
      setNotice('Property updated.')
      await Promise.all([loadProperties(), loadDetail(selectedId)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  function requestDeleteProperty(propertyId, propertyName) {
    setConfirmState({
      title: 'Delete property',
      message: `Delete "${propertyName || 'this property'}" and all its vacant units? This action cannot be undone.`,
      confirmLabel: 'Delete property',
      onConfirm: () => handleDeleteProperty(propertyId),
    })
  }

  async function handleDeleteProperty(propertyId) {
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/properties/${propertyId}`, { method: 'DELETE' })
      setConfirmState(null)
      setSelectedId(null)
      setDetail(null)
      setNotice('Property deleted.')
      showToast('Property deleted.')
      await loadProperties()
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
      setConfirmState(null)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleAddUnit(event) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/properties/${selectedId}/units`, {
        method: 'POST',
        body: {
          unitNumber: unitForm.unitNumber,
          floorNumber: Number(unitForm.floorNumber),
          bedrooms: Number(unitForm.bedrooms),
          bathrooms: Number(unitForm.bathrooms),
          monthlyRentCents: Math.round(Number(unitForm.monthlyRentDollars || 0) * 100),
          status: unitForm.status,
        },
      })
      setShowAddUnit(false)
      setUnitForm({ unitNumber: '', floorNumber: 1, bedrooms: 1, bathrooms: 1, monthlyRentDollars: 1800, status: 'VACANT' })
      setNotice('Unit added.')
      await Promise.all([loadProperties(), loadDetail(selectedId)])
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  async function handleUnitStatusChange(unit, nextStatus) {
    setError('')
    try {
      await apiRequest(`/properties/${selectedId}/units/${unit.id}`, {
        method: 'PATCH',
        body: {
          unitNumber: unit.unitNumber,
          floorNumber: unit.floorNumber,
          bedrooms: unit.bedrooms,
          bathrooms: unit.bathrooms,
          monthlyRentCents: unit.monthlyRentCents,
          status: nextStatus,
        },
      })
      await Promise.all([loadProperties(), loadDetail(selectedId)])
    } catch (err) {
      setError(err.message)
    }
  }

  function requestDeleteUnit(unitId, unitNumber) {
    setConfirmState({
      title: 'Delete unit',
      message: `Remove Unit ${unitNumber || ''} from this property? Only vacant units can be removed.`,
      confirmLabel: 'Remove unit',
      onConfirm: () => handleDeleteUnit(unitId),
    })
  }

  async function handleDeleteUnit(unitId) {
    setSubmitting(true)
    setError('')
    try {
      await apiRequest(`/properties/${selectedId}/units/${unitId}`, { method: 'DELETE' })
      setConfirmState(null)
      showToast('Unit removed.')
      await Promise.all([loadProperties(), loadDetail(selectedId)])
    } catch (err) {
      setError(err.message)
      showToast(err.message, 'error')
      setConfirmState(null)
    } finally {
      setSubmitting(false)
    }
  }

  if (selectedId && detail) {
    const prop = detail.property
    const units = detail.units || []
    const occupancyPct = prop.totalUnits > 0 ? Math.round((prop.occupiedUnits / prop.totalUnits) * 100) : 0

    return (
      <div className="page-stack">
        <div className="page-heading">
          <div>
            <button
              className="btn-link"
              onClick={() => {
                setSelectedId(null)
                window.scrollTo({ top: 0, behavior: 'smooth' })
              }}
              type="button"
            >
              ← Back to properties
            </button>
            <p className="eyebrow">{prop.propertyType.replace('_', ' ')}</p>
            <h1>{prop.name}</h1>
            <p>{prop.address}</p>
          </div>
          <div className="action-row">
            {onOpenProperty3D ? (
              <button className="btn-secondary" onClick={() => onOpenProperty3D(prop.id)} type="button">
                Open 3D Twin
              </button>
            ) : null}
            {isOwner ? (
              <>
                <button className="btn-secondary" onClick={() => setEditingProperty((v) => !v)} type="button">
                  {editingProperty ? 'Cancel edit' : 'Edit property'}
                </button>
                <button className="btn-primary" onClick={() => setShowAddUnit((v) => !v)} type="button">
                  + Add unit
                </button>
              </>
            ) : null}
          </div>
        </div>

        {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
        {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

        <section className="metric-grid" aria-label="Property metrics">
          <article className="metric-card">
            <span className="metric-label">Floors</span>
            <strong className="metric-value">{prop.floors}</strong>
            <span className="metric-caption">Building levels</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Units</span>
            <strong className="metric-value">{prop.totalUnits}</strong>
            <span className="metric-caption">{prop.occupiedUnits} occupied · {prop.vacantUnits} vacant</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Occupancy</span>
            <strong className="metric-value">{occupancyPct}%</strong>
            <span className="metric-caption">Current utilization</span>
          </article>
          <article className="metric-card">
            <span className="metric-label">Monthly rent roll</span>
            <strong className="metric-value">{formatCurrencyCents(prop.monthlyExpectedCents)}</strong>
            <span className="metric-caption">Expected across units</span>
          </article>
        </section>

        {editingProperty && isOwner ? (
          <section className="panel">
            <div className="panel-heading">
              <div>
                <h2>Edit property</h2>
                <p>Update building metadata</p>
              </div>
            </div>
            <form className="form-grid" onSubmit={handleUpdateProperty}>
              <label className="form-field">
                <span>Property name</span>
                <input
                  required
                  value={editForm.name}
                  onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Address</span>
                <input
                  required
                  value={editForm.address}
                  onChange={(e) => setEditForm((f) => ({ ...f, address: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Property type</span>
                <select
                  value={editForm.propertyType}
                  onChange={(e) => setEditForm((f) => ({ ...f, propertyType: e.target.value }))}
                >
                  {PROPERTY_TYPES.map((t) => (
                    <option key={t.value} value={t.value}>{t.label}</option>
                  ))}
                </select>
              </label>
              <label className="form-field">
                <span>Floors</span>
                <input
                  type="number"
                  min={1}
                  max={100}
                  required
                  value={editForm.floors}
                  onChange={(e) => setEditForm((f) => ({ ...f, floors: e.target.value }))}
                />
              </label>
              <label className="form-field form-field-full">
                <span>Description</span>
                <textarea
                  rows={2}
                  value={editForm.description}
                  onChange={(e) => setEditForm((f) => ({ ...f, description: e.target.value }))}
                />
              </label>
              <div className="form-actions form-field-full">
                <button className="btn-danger" disabled={submitting} onClick={() => requestDeleteProperty(prop.id, prop.name)} type="button">
                  Delete property
                </button>
                <button className="btn-primary" disabled={submitting} type="submit">
                  {submitting ? 'Saving…' : 'Save changes'}
                </button>
              </div>
            </form>
          </section>
        ) : null}

        {showAddUnit && isOwner ? (
          <section className="panel">
            <div className="panel-heading">
              <div>
                <h2>Add unit</h2>
                <p>Create a rentable unit on any floor</p>
              </div>
            </div>
            <form className="form-grid" onSubmit={handleAddUnit}>
              <label className="form-field">
                <span>Unit number</span>
                <input
                  placeholder="e.g. 204"
                  required
                  value={unitForm.unitNumber}
                  onChange={(e) => setUnitForm((f) => ({ ...f, unitNumber: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Floor</span>
                <input
                  type="number"
                  min={0}
                  max={100}
                  required
                  value={unitForm.floorNumber}
                  onChange={(e) => setUnitForm((f) => ({ ...f, floorNumber: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Bedrooms</span>
                <input
                  type="number"
                  min={0}
                  max={20}
                  value={unitForm.bedrooms}
                  onChange={(e) => setUnitForm((f) => ({ ...f, bedrooms: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Bathrooms</span>
                <input
                  type="number"
                  step="0.5"
                  min={0}
                  max={20}
                  value={unitForm.bathrooms}
                  onChange={(e) => setUnitForm((f) => ({ ...f, bathrooms: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Monthly rent (INR)</span>
                <input
                  type="number"
                  min={0}
                  value={unitForm.monthlyRentDollars}
                  onChange={(e) => setUnitForm((f) => ({ ...f, monthlyRentDollars: e.target.value }))}
                />
              </label>
              <label className="form-field">
                <span>Status</span>
                <select
                  value={unitForm.status}
                  onChange={(e) => setUnitForm((f) => ({ ...f, status: e.target.value }))}
                >
                  {UNIT_STATUSES.map((s) => (
                    <option key={s} value={s}>{s}</option>
                  ))}
                </select>
              </label>
              <div className="form-actions form-field-full">
                <button className="btn-secondary" onClick={() => setShowAddUnit(false)} type="button">
                  Cancel
                </button>
                <button className="btn-primary" disabled={submitting} type="submit">
                  {submitting ? 'Adding…' : 'Create unit'}
                </button>
              </div>
            </form>
          </section>
        ) : null}

        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Units ({units.length})</h2>
              <p>{prop.description || 'Units organized by floor'}</p>
            </div>
          </div>
          {detailLoading ? (
            <p className="muted-copy">Loading units…</p>
          ) : units.length === 0 ? (
            <div className="empty-state">
              <p>No units configured for this property yet.</p>
              {isOwner ? (
                <button className="btn-primary" onClick={() => setShowAddUnit(true)} type="button">
                  Add first unit
                </button>
              ) : null}
            </div>
          ) : (
            <div className="table-wrap">
              <table className="property-table">
                <thead>
                  <tr>
                    <th scope="col">UNIT</th>
                    <th scope="col">FLOOR</th>
                    <th scope="col">LAYOUT</th>
                    <th scope="col">MONTHLY RENT</th>
                    <th scope="col">STATUS</th>
                    {isOwner ? <th scope="col">ACTIONS</th> : null}
                  </tr>
                </thead>
                <tbody>
                  {units.map((unit) => (
                    <tr key={unit.id}>
                      <td><span className="property-name">Unit {unit.unitNumber}</span></td>
                      <td>Floor {unit.floorNumber}</td>
                      <td>{unit.bedrooms} bd · {unit.bathrooms} ba</td>
                      <td>{formatCurrencyCents(unit.monthlyRentCents)}</td>
                      <td>
                        {isOwner ? (
                          <select
                            aria-label={`Status for unit ${unit.unitNumber}`}
                            className="inline-select"
                            value={unit.status}
                            onChange={(e) => handleUnitStatusChange(unit, e.target.value)}
                          >
                            {UNIT_STATUSES.map((s) => (
                              <option key={s} value={s}>{s}</option>
                            ))}
                          </select>
                        ) : (
                          <span className={`status-pill status-${unit.status.toLowerCase()}`}>{unit.status}</span>
                        )}
                      </td>
                      {isOwner ? (
                        <td>
                          <button
                            className="btn-link btn-link-danger"
                            disabled={unit.status === 'OCCUPIED'}
                            onClick={() => requestDeleteUnit(unit.id, unit.unitNumber)}
                            title={unit.status === 'OCCUPIED' ? 'Cannot delete an occupied unit' : 'Delete unit'}
                            type="button"
                          >
                            Remove
                          </button>
                        </td>
                      ) : null}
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

  return (
    <div className="page-stack">
      <section className="page-heading" aria-labelledby="properties-page-title">
        <div>
          <p className="eyebrow">Portfolio</p>
          <h1 id="properties-page-title">Properties</h1>
          <p>{isOwner ? 'Manage buildings, floors, and rentable units.' : 'Properties you are assigned to.'}</p>
        </div>
        {isOwner ? (
          <button className="btn-primary" onClick={() => setShowCreate((v) => !v)} type="button">
            {showCreate ? 'Close form' : '+ New property'}
          </button>
        ) : null}
      </section>

      {error ? <p className="alert-banner alert-error" role="alert">{error}</p> : null}
      {notice ? <p className="alert-banner alert-success" role="status">{notice}</p> : null}

      {showCreate && isOwner ? (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Create property</h2>
              <p>Configure building floors and auto-generate units</p>
            </div>
          </div>
          <form className="form-grid" onSubmit={handleCreateProperty}>
            <label className="form-field">
              <span>Property name</span>
              <input
                placeholder="e.g. Alderwood Commons"
                required
                value={createForm.name}
                onChange={(e) => setCreateForm((f) => ({ ...f, name: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Street address</span>
              <input
                placeholder="e.g. 420 Cedar Way, Seattle, WA"
                required
                value={createForm.address}
                onChange={(e) => setCreateForm((f) => ({ ...f, address: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Property type</span>
              <select
                value={createForm.propertyType}
                onChange={(e) => setCreateForm((f) => ({ ...f, propertyType: e.target.value }))}
              >
                {PROPERTY_TYPES.map((t) => (
                  <option key={t.value} value={t.value}>{t.label}</option>
                ))}
              </select>
            </label>
            <label className="form-field">
              <span>Floors</span>
              <input
                type="number"
                min={1}
                max={100}
                required
                value={createForm.floors}
                onChange={(e) => setCreateForm((f) => ({ ...f, floors: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Units per floor (auto-generate)</span>
              <input
                type="number"
                min={0}
                max={50}
                value={createForm.unitsPerFloor}
                onChange={(e) => setCreateForm((f) => ({ ...f, unitsPerFloor: e.target.value }))}
              />
            </label>
            <label className="form-field">
              <span>Default monthly rent (INR)</span>
              <input
                type="number"
                min={0}
                value={createForm.defaultRentDollars}
                onChange={(e) => setCreateForm((f) => ({ ...f, defaultRentDollars: e.target.value }))}
              />
            </label>
            <label className="form-field form-field-full">
              <span>Description</span>
              <textarea
                placeholder="Optional notes about amenities, access, or building profile"
                rows={2}
                value={createForm.description}
                onChange={(e) => setCreateForm((f) => ({ ...f, description: e.target.value }))}
              />
            </label>
            <div className="form-actions form-field-full">
              <button className="btn-secondary" onClick={() => setShowCreate(false)} type="button">
                Cancel
              </button>
              <button className="btn-primary" disabled={submitting} type="submit">
                {submitting ? 'Creating…' : 'Create property'}
              </button>
            </div>
          </form>
        </section>
      ) : null}

      {loading ? (
        <LoadingSkeleton count={4} variant="cards" />
      ) : properties.length === 0 ? (
        <section className="panel empty-state">
          <h2>No properties yet</h2>
          <p>
            {isOwner
              ? 'Create your first property to configure floors, units, and invite tenants.'
              : 'You are not linked to a property yet. Redeem an invitation code from your property manager.'}
          </p>
          {isOwner ? (
            <button className="btn-primary" onClick={() => setShowCreate(true)} type="button">
              + New property
            </button>
          ) : null}
        </section>
      ) : (
        <div className="property-card-grid">
          {properties.map((prop) => {
            const pct = prop.totalUnits > 0 ? Math.round((prop.occupiedUnits / prop.totalUnits) * 100) : 0
            return (
              <article className="panel property-card" key={prop.id}>
                <div className="property-card-header">
                  <span className="badge-neutral">{prop.propertyType.replace('_', ' ')}</span>
                  <span className="muted-copy">{prop.floors} {prop.floors === 1 ? 'floor' : 'floors'}</span>
                </div>
                <h2 className="property-card-title">{prop.name}</h2>
                <p className="property-card-address">{prop.address}</p>

                <div className="occupancy-bar-wrap">
                  <div className="occupancy-bar-labels">
                    <span>{prop.occupiedUnits}/{prop.totalUnits} occupied</span>
                    <span>{pct}%</span>
                  </div>
                  <div className="occupancy-track">
                    <div className="occupancy-fill" style={{ width: `${pct}%` }} />
                  </div>
                </div>

                <div className="property-card-footer">
                  <div>
                    <span className="metric-caption">Monthly roll</span>
                    <strong>{formatCurrencyCents(prop.monthlyExpectedCents)}</strong>
                  </div>
                  <div className="action-row">
                    {onOpenProperty3D ? (
                      <button className="btn-secondary btn-sm" onClick={() => onOpenProperty3D(prop.id)} type="button">
                        3D Twin
                      </button>
                    ) : null}
                    <button
                      className="btn-primary btn-sm"
                      onClick={() => {
                        setSelectedId(prop.id)
                        window.scrollTo({ top: 0, behavior: 'smooth' })
                      }}
                      type="button"
                    >
                      Manage
                    </button>
                  </div>
                </div>
              </article>
            )
          })}
        </div>
      )}
      <ConfirmDialog
        busy={submitting}
        confirmLabel={confirmState?.confirmLabel || 'Confirm'}
        destructive
        message={confirmState?.message || ''}
        onCancel={() => setConfirmState(null)}
        onConfirm={() => confirmState?.onConfirm?.()}
        open={Boolean(confirmState)}
        title={confirmState?.title || 'Confirm action'}
      />
    </div>
  )
}

export default PropertiesPage
