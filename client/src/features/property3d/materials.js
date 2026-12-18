import * as THREE from 'three'

export function createArchitecturalMaterials() {
  const materials = {
    ground: new THREE.MeshStandardMaterial({ color: 0xe3e7e0, roughness: 0.96, metalness: 0.0 }),
    plaza: new THREE.MeshStandardMaterial({ color: 0xd9d7cf, roughness: 0.88, metalness: 0.02 }),
    walkway: new THREE.MeshStandardMaterial({ color: 0xc9c8c0, roughness: 0.9, metalness: 0.0 }),
    parking: new THREE.MeshStandardMaterial({ color: 0x5c6460, roughness: 0.92, metalness: 0.0 }),
    parkingLine: new THREE.MeshBasicMaterial({ color: 0xeaece7 }),
    concrete: new THREE.MeshStandardMaterial({ color: 0xdcd9d0, roughness: 0.82, metalness: 0.04 }),
    concreteDark: new THREE.MeshStandardMaterial({ color: 0xbcb8ae, roughness: 0.84, metalness: 0.05 }),
    exteriorWall: new THREE.MeshStandardMaterial({ color: 0xf1efe9, roughness: 0.85, metalness: 0.02 }),
    interiorWall: new THREE.MeshStandardMaterial({ color: 0xf7f5f0, roughness: 0.9, metalness: 0.0 }),
    timberFloor: new THREE.MeshStandardMaterial({ color: 0xcfb89b, roughness: 0.78, metalness: 0.02 }),
    steelFrame: new THREE.MeshStandardMaterial({ color: 0x2d3532, roughness: 0.42, metalness: 0.35 }),
    glass: new THREE.MeshStandardMaterial({
      color: 0xb8cfd6,
      roughness: 0.14,
      metalness: 0.08,
      transparent: true,
      opacity: 0.34,
      depthWrite: false,
    }),
    balconyGlass: new THREE.MeshStandardMaterial({
      color: 0xc4d8de,
      roughness: 0.16,
      metalness: 0.06,
      transparent: true,
      opacity: 0.28,
      depthWrite: false,
    }),
    furniture: new THREE.MeshStandardMaterial({ color: 0x7a837c, roughness: 0.82, metalness: 0.02 }),
    furnitureSoft: new THREE.MeshStandardMaterial({ color: 0x9aa39b, roughness: 0.88, metalness: 0.0 }),
    foliageMain: new THREE.MeshStandardMaterial({ color: 0x4b7455, roughness: 0.88, metalness: 0.0 }),
    foliageDark: new THREE.MeshStandardMaterial({ color: 0x385a41, roughness: 0.9, metalness: 0.0 }),
    trunk: new THREE.MeshStandardMaterial({ color: 0x6b5645, roughness: 0.92, metalness: 0.0 }),
    coreShaft: new THREE.MeshStandardMaterial({ color: 0xc8cbc4, roughness: 0.78, metalness: 0.06 }),
    solarPanel: new THREE.MeshStandardMaterial({ color: 0x25323a, roughness: 0.3, metalness: 0.45 }),
    warmGlow: new THREE.MeshStandardMaterial({
      color: 0xffe4b5,
      emissive: 0xffcf87,
      emissiveIntensity: 0.55,
      roughness: 0.4,
    }),
    statusOccupied: new THREE.MeshStandardMaterial({ color: 0x368051, roughness: 0.45 }),
    statusVacant: new THREE.MeshStandardMaterial({ color: 0x8a958d, roughness: 0.5 }),
    statusWarning: new THREE.MeshStandardMaterial({ color: 0xd29d46, roughness: 0.4 }),
    statusDanger: new THREE.MeshStandardMaterial({ color: 0xc24135, roughness: 0.38 }),
    selectedHighlight: new THREE.MeshStandardMaterial({
      color: 0x368051,
      transparent: true,
      opacity: 0.22,
      emissive: 0x2a6941,
      emissiveIntensity: 0.45,
      depthWrite: false,
    }),
    selectedOutline: new THREE.LineBasicMaterial({ color: 0x1c4b2d }),
  }

  return {
    materials,
    dispose() {
      Object.values(materials).forEach((mat) => mat.dispose())
    },
  }
}

export function getStatusColorHex(unit, filterMode) {
  if (filterMode === 'condition' || filterMode === 'inspection') {
    if (unit.conditionRating === 'NEEDS_REPAIR') return 0xc24135
    if (unit.conditionRating === 'FAIR') return 0xd29d46
    return 0x368051
  }
  if (filterMode === 'maintenance') {
    if (unit.openMaintenanceCount >= 2) return 0xc24135
    if (unit.openMaintenanceCount === 1) return 0xd29d46
    return 0x368051
  }
  // Default: occupancy & rent health
  if (unit.status === 'VACANT') return 0x8a958d
  if (unit.status === 'MAINTENANCE') return 0xd97706
  if (unit.rentStatus === 'OVERDUE') return 0xc24135
  if (unit.rentStatus === 'DUE' || unit.rentStatus === 'PARTIALLY_PAID') return 0xd29d46
  return 0x368051
}
