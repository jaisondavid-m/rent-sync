import * as THREE from 'three'
import { getRoomLocalOffset } from './buildingGeometry.js'

export function buildSpatialMarkers({ maintenance, aiInspections, unitRegistry, interactiveMeshes, visible }) {
  const geometries = []
  const materials = []
  const pulseRings = []
  const markerGroups = []

  if (!visible) {
    return {
      updatePulse() {},
      dispose() {},
    }
  }

  const highGeo = new THREE.OctahedronGeometry(0.22, 0)
  const medGeo = new THREE.SphereGeometry(0.18, 14, 14)
  const lowGeo = new THREE.CylinderGeometry(0.14, 0.14, 0.28, 12)
  const ringGeo = new THREE.RingGeometry(0.24, 0.34, 24)
  const stemGeo = new THREE.CylinderGeometry(0.025, 0.025, 0.55, 6)
  geometries.push(highGeo, medGeo, lowGeo, ringGeo, stemGeo)

  const stemMat = new THREE.MeshBasicMaterial({ color: 0x3b443e })
  materials.push(stemMat)

  const activeRequests = (maintenance || []).filter(
    (m) => m.status === 'OPEN' || m.status === 'IN_PROGRESS',
  )

  const aiByMaintId = new Map()
  for (const ai of aiInspections || []) {
    if (ai.maintenanceRequestId) {
      aiByMaintId.set(ai.maintenanceRequestId, ai)
    }
  }

  const aiRingGeo = new THREE.RingGeometry(0.36, 0.44, 24)
  geometries.push(aiRingGeo)

  const perUnitCount = new Map()

  for (const req of activeRequests) {
    if (!req.unitId || !unitRegistry.has(req.unitId)) continue
    const entry = unitRegistry.get(req.unitId)
    const count = perUnitCount.get(req.unitId) || 0
    perUnitCount.set(req.unitId, count + 1)

    const aiMatch = aiByMaintId.get(req.id) || null
    const offset = getRoomLocalOffset(req.roomLocation)
    offset.x += (count % 2 === 0 ? 1 : -1) * Math.floor(count / 2) * 0.35
    offset.y = 1.65

    const isHigh = req.priority === 'URGENT' || req.priority === 'HIGH'
    const isMed = req.priority === 'MEDIUM'
    const color = isHigh ? 0xc24135 : isMed ? 0xd29d46 : 0x368051

    const markerMat = new THREE.MeshStandardMaterial({
      color,
      emissive: aiMatch ? 0x0ea5e9 : color,
      emissiveIntensity: aiMatch ? 0.42 : 0.32,
      roughness: 0.35,
    })
    materials.push(markerMat)

    const markerGroup = new THREE.Group()
    markerGroup.position.copy(offset)
    entry.unitGroup.add(markerGroup)
    markerGroups.push(markerGroup)

    const stem = new THREE.Mesh(stemGeo, stemMat)
    stem.position.y = -0.3
    markerGroup.add(stem)

    const geo = isHigh ? highGeo : isMed ? medGeo : lowGeo
    const beacon = new THREE.Mesh(geo, markerMat)
    beacon.userData = { kind: 'maintenance', request: req, unitId: req.unitId, aiInspection: aiMatch }
    markerGroup.add(beacon)
    interactiveMeshes.push(beacon)

    if (aiMatch) {
      const aiRingMat = new THREE.MeshBasicMaterial({
        color: 0x0ea5e9,
        side: THREE.DoubleSide,
        transparent: true,
        opacity: 0.85,
      })
      materials.push(aiRingMat)
      const aiRing = new THREE.Mesh(aiRingGeo, aiRingMat)
      aiRing.rotation.x = -Math.PI / 2
      aiRing.position.y = -0.54
      markerGroup.add(aiRing)
      pulseRings.push(aiRing)
    }

    if (isHigh && req.status === 'OPEN') {
      const ringMat = new THREE.MeshBasicMaterial({
        color,
        side: THREE.DoubleSide,
        transparent: true,
        opacity: 0.65,
      })
      materials.push(ringMat)
      const ring = new THREE.Mesh(ringGeo, ringMat)
      ring.rotation.x = -Math.PI / 2
      ring.position.y = -0.55
      markerGroup.add(ring)
      pulseRings.push(ring)
    }
  }

  return {
    updatePulse(elapsedSec, reducedMotion) {
      if (reducedMotion || pulseRings.length === 0) return
      const s = 1 + Math.sin(elapsedSec * 3.2) * 0.22
      for (const ring of pulseRings) {
        ring.scale.set(s, s, 1)
        ring.material.opacity = 0.72 - Math.sin(elapsedSec * 3.2) * 0.28
      }
    },
    dispose() {
      markerGroups.forEach((g) => g.parent?.remove(g))
      geometries.forEach((g) => g.dispose())
      materials.forEach((m) => m.dispose())
    },
  }
}
