import * as THREE from 'three'

export function createArchitecturalMaterials() {
  const materials = {
    ground: new THREE.MeshStandardMaterial({ color: 0xdde2da, roughness: 0.96, metalness: 0.0 }),
    lawn: new THREE.MeshStandardMaterial({ color: 0xc8d4c3, roughness: 0.94, metalness: 0.0 }),
    plaza: new THREE.MeshStandardMaterial({ color: 0xe3dfd6, roughness: 0.84, metalness: 0.02 }),
    walkway: new THREE.MeshStandardMaterial({ color: 0xd1cdc3, roughness: 0.88, metalness: 0.0 }),
    driveway: new THREE.MeshStandardMaterial({ color: 0x525855, roughness: 0.9, metalness: 0.02 }),
    parkingLine: new THREE.MeshBasicMaterial({ color: 0xebede8 }),
    boundaryWall: new THREE.MeshStandardMaterial({ color: 0xd5d0c6, roughness: 0.86, metalness: 0.02 }),
    travertine: new THREE.MeshStandardMaterial({ color: 0xe6e0d4, roughness: 0.78, metalness: 0.02 }),
    concrete: new THREE.MeshStandardMaterial({ color: 0xd0cbc0, roughness: 0.84, metalness: 0.04 }),
    concreteDark: new THREE.MeshStandardMaterial({ color: 0x8f8c84, roughness: 0.82, metalness: 0.06 }),
    bronzeFrame: new THREE.MeshStandardMaterial({ color: 0x292d2b, roughness: 0.34, metalness: 0.58 }),
    teakWood: new THREE.MeshStandardMaterial({ color: 0x9b6f47, roughness: 0.62, metalness: 0.04 }),
    oakFloor: new THREE.MeshStandardMaterial({ color: 0xc9ae8c, roughness: 0.68, metalness: 0.02 }),
    plasterWall: new THREE.MeshStandardMaterial({ color: 0xf6f4ee, roughness: 0.9, metalness: 0.0 }),
    glass: new THREE.MeshPhysicalMaterial({
      color: 0xb7d1d8,
      roughness: 0.07,
      metalness: 0.05,
      reflectivity: 0.9,
      envMapIntensity: 1.45,
      transparent: true,
      opacity: 0.34,
      depthWrite: false,
    }),
    balconyGlass: new THREE.MeshPhysicalMaterial({
      color: 0xc5dbe0,
      roughness: 0.08,
      metalness: 0.05,
      reflectivity: 0.85,
      envMapIntensity: 1.35,
      transparent: true,
      opacity: 0.26,
      depthWrite: false,
    }),
    water: new THREE.MeshPhysicalMaterial({
      color: 0x3b6a6c,
      roughness: 0.05,
      metalness: 0.1,
      reflectivity: 0.95,
      envMapIntensity: 1.5,
      transparent: true,
      opacity: 0.88,
    }),
    furniture: new THREE.MeshStandardMaterial({ color: 0x6e7670, roughness: 0.8, metalness: 0.04 }),
    furnitureSoft: new THREE.MeshStandardMaterial({ color: 0x9ba49c, roughness: 0.88, metalness: 0.0 }),
    foliageMain: new THREE.MeshStandardMaterial({ color: 0x487252, roughness: 0.86, metalness: 0.0 }),
    foliageDark: new THREE.MeshStandardMaterial({ color: 0x34553c, roughness: 0.9, metalness: 0.0 }),
    trunk: new THREE.MeshStandardMaterial({ color: 0x634f3f, roughness: 0.92, metalness: 0.0 }),
    coreShaft: new THREE.MeshStandardMaterial({ color: 0xc2c5be, roughness: 0.75, metalness: 0.08 }),
    solarPanel: new THREE.MeshStandardMaterial({ color: 0x1f2b33, roughness: 0.22, metalness: 0.55, envMapIntensity: 1.3 }),
    warmGlow: new THREE.MeshStandardMaterial({
      color: 0xffe4b5,
      emissive: 0xffc978,
      emissiveIntensity: 0.85,
      roughness: 0.35,
    }),
    selectedHighlight: new THREE.MeshStandardMaterial({
      color: 0x368051,
      transparent: true,
      opacity: 0.18,
      emissive: 0x2a6941,
      emissiveIntensity: 0.4,
      depthWrite: false,
    }),
    selectedOutline: new THREE.LineBasicMaterial({ color: 0x1d4d2f }),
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
  if (unit.status === 'VACANT') return 0x8a958d
  if (unit.status === 'MAINTENANCE') return 0xd97706
  if (unit.rentStatus === 'OVERDUE') return 0xc24135
  if (unit.rentStatus === 'DUE' || unit.rentStatus === 'PARTIALLY_PAID') return 0xd29d46
  return 0x368051
}
