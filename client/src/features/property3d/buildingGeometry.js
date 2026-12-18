import * as THREE from 'three'
import { getStatusColorHex } from './materials.js'

const UNIT_W = 3.4
const UNIT_D = 3.0
const UNIT_H = 1.95
const SLAB_H = 0.2
const FLOOR_STEP = UNIT_H + SLAB_H + 0.08
const CORRIDOR_GAP = 1.15
const UNIT_GAP = 0.28

// Room offsets relative to a unit's local origin (used by both interior partitions and spatial markers)
export const ROOM_OFFSETS = {
  Kitchen: new THREE.Vector3(-0.85, 0.75, -0.7),
  Bathroom: new THREE.Vector3(0.95, 0.75, -0.75),
  'Living Room': new THREE.Vector3(-0.75, 0.75, 0.65),
  Bedroom: new THREE.Vector3(0.85, 0.75, 0.6),
  'HVAC / Utility': new THREE.Vector3(0, 1.1, -0.9),
  'Exterior / Common': new THREE.Vector3(0, 1.0, 1.55),
}

export function getRoomLocalOffset(roomLocation = '') {
  const key = Object.keys(ROOM_OFFSETS).find((k) =>
    roomLocation.toLowerCase().includes(k.split(' ')[0].toLowerCase()),
  )
  return (ROOM_OFFSETS[key] || ROOM_OFFSETS['Living Room']).clone()
}

export function buildArchitecturalScene({
  units,
  materials,
  selectedUnitId,
  filterMode,
  layers,
}) {
  const root = new THREE.Group()
  const geometries = []
  const unitMaterials = []
  const floorGroups = []
  const interactiveMeshes = []
  const unitRegistry = new Map() // unitId -> { group, floorNumber, worldAnchor }

  const trackGeo = (geo) => {
    geometries.push(geo)
    return geo
  }

  // Group units by floor
  const floorsMap = new Map()
  for (const u of units) {
    const fl = u.floorNumber || 1
    if (!floorsMap.has(fl)) floorsMap.set(fl, [])
    floorsMap.get(fl).push(u)
  }
  const sortedFloors = Array.from(floorsMap.keys()).sort((a, b) => a - b)
  if (sortedFloors.length === 0) sortedFloors.push(1)

  const maxPerFloor = Math.max(1, ...Array.from(floorsMap.values()).map((arr) => arr.length))
  const cols = Math.min(2, maxPerFloor)
  const rowsPerSide = Math.ceil(maxPerFloor / cols)

  const buildingW = rowsPerSide * (UNIT_W + UNIT_GAP) + 1.4
  const buildingD = cols * UNIT_D + CORRIDOR_GAP + 1.4

  // 1. Environment & Landscaping
  const envGroup = new THREE.Group()
  envGroup.visible = layers.landscaping !== false
  root.add(envGroup)

  const ground = new THREE.Mesh(trackGeo(new THREE.PlaneGeometry(buildingW + 28, buildingD + 28)), materials.ground)
  ground.rotation.x = -Math.PI / 2
  ground.position.y = -0.22
  envGroup.add(ground)

  // Stone foundation plinth
  const plinth = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 1.8, 0.36, buildingD + 1.8)), materials.plaza)
  plinth.position.set(0, -0.04, 0)
  envGroup.add(plinth)

  // Entrance pedestrian walkway
  const walkway = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.6, 0.06, 6.2)), materials.walkway)
  walkway.position.set(0, -0.18, buildingD / 2 + 3.1)
  envGroup.add(walkway)

  // Entrance canopy + warm bollard lights
  const canopy = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.2, 0.1, 1.5)), materials.steelFrame)
  canopy.position.set(0, 1.85, buildingD / 2 + 0.65)
  envGroup.add(canopy)
  const canopyGlass = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.9, 0.04, 1.25)), materials.glass)
  canopyGlass.position.set(0, 1.86, buildingD / 2 + 0.65)
  envGroup.add(canopyGlass)

  for (const side of [-1.45, 1.45]) {
    const bollard = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.06, 0.06, 0.65, 8)), materials.steelFrame)
    bollard.position.set(side, 0.12, buildingD / 2 + 2.4)
    envGroup.add(bollard)
    const lamp = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.065, 0.065, 0.12, 8)), materials.warmGlow)
    lamp.position.set(side, 0.48, buildingD / 2 + 2.4)
    envGroup.add(lamp)
  }

  // Subtle parking strip on the side
  const parkingLot = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.6, 0.04, buildingD + 1.2)), materials.parking)
  parkingLot.position.set(-buildingW / 2 - 2.9, -0.2, 0)
  envGroup.add(parkingLot)
  for (let i = -1; i <= 1; i++) {
    const stripe = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.6, 0.05, 0.08)), materials.parkingLine)
    stripe.position.set(-buildingW / 2 - 2.9, -0.19, i * 2.4)
    envGroup.add(stripe)
  }

  // Stylized architectural trees around perimeter
  const treePositions = [
    [buildingW / 2 + 2.6, buildingD / 2 + 1.8],
    [buildingW / 2 + 2.8, -buildingD / 2 - 1.2],
    [-buildingW / 2 - 1.2, buildingD / 2 + 3.2],
    [-buildingW / 2 - 4.8, -buildingD / 2 + 1.0],
  ]
  for (const [tx, tz] of treePositions) {
    const tree = new THREE.Group()
    const trunk = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.11, 0.15, 1.1, 8)), materials.trunk)
    trunk.position.y = 0.35
    tree.add(trunk)
    const crown1 = new THREE.Mesh(trackGeo(new THREE.ConeGeometry(0.85, 1.5, 9)), materials.foliageMain)
    crown1.position.y = 1.45
    tree.add(crown1)
    const crown2 = new THREE.Mesh(trackGeo(new THREE.ConeGeometry(0.62, 1.15, 9)), materials.foliageDark)
    crown2.position.y = 2.05
    tree.add(crown2)
    tree.position.set(tx, -0.2, tz)
    envGroup.add(tree)
  }

  // Shared unit geometries
  const unitFloorGeo = trackGeo(new THREE.BoxGeometry(UNIT_W - 0.08, 0.06, UNIT_D - 0.08))
  const sideWallGeo = trackGeo(new THREE.BoxGeometry(0.08, UNIT_H - 0.08, UNIT_D - 0.12))
  const backWallGeo = trackGeo(new THREE.BoxGeometry(UNIT_W - 0.12, UNIT_H - 0.08, 0.08))
  const partitionNSGeo = trackGeo(new THREE.BoxGeometry(0.06, UNIT_H * 0.72, UNIT_D * 0.44))
  const partitionEWGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.44, UNIT_H * 0.72, 0.06))
  const glassPaneGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.78, UNIT_H * 0.72, 0.04))
  const mullionGeo = trackGeo(new THREE.BoxGeometry(0.06, UNIT_H * 0.76, 0.08))
  const balconySlabGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.76, 0.09, 0.72))
  const balconyGlassGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.74, 0.48, 0.04))
  const balconyRailGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.76, 0.04, 0.06))
  const hitboxGeo = trackGeo(new THREE.BoxGeometry(UNIT_W, UNIT_H, UNIT_D))
  const statusStripGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.72, 0.08, 0.1))

  // 2. Floors & Units
  sortedFloors.forEach((floorNum, floorIdx) => {
    const floorGroup = new THREE.Group()
    const baseY = 0.14 + floorIdx * FLOOR_STEP
    floorGroup.position.y = baseY
    floorGroup.userData = { floorNumber: floorNum, floorIndex: floorIdx, baseY }
    root.add(floorGroup)
    floorGroups.push(floorGroup)

    // Floor Slab & architectural fascia
    const slab = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW, SLAB_H, buildingD)), materials.concrete)
    slab.position.set(0, SLAB_H / 2, 0)
    floorGroup.add(slab)

    const fascia = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.18, 0.08, buildingD + 0.18)), materials.concreteDark)
    fascia.position.set(0, 0.04, 0)
    floorGroup.add(fascia)

    // Central elevator/staircase core
    const core = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.5, UNIT_H, CORRIDOR_GAP * 0.88)), materials.coreShaft)
    core.position.set(0, SLAB_H + UNIT_H / 2, 0)
    floorGroup.add(core)

    // Corner structural columns
    for (const cx of [-buildingW / 2 + 0.2, buildingW / 2 - 0.2]) {
      for (const cz of [-buildingD / 2 + 0.2, buildingD / 2 - 0.2]) {
        const col = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.24, UNIT_H, 0.24)), materials.steelFrame)
        col.position.set(cx, SLAB_H + UNIT_H / 2, cz)
        floorGroup.add(col)
      }
    }

    const floorUnits = floorsMap.get(floorNum) || []
    floorUnits.forEach((unit, idx) => {
      const sideIdx = idx % cols // 0 = front (+z), 1 = back (-z)
      const colIdx = Math.floor(idx / cols)
      const x = (colIdx - (rowsPerSide - 1) / 2) * (UNIT_W + UNIT_GAP)
      const zSign = sideIdx === 0 ? 1 : -1
      const z = zSign * (CORRIDOR_GAP / 2 + UNIT_D / 2)

      const unitGroup = new THREE.Group()
      unitGroup.position.set(x, SLAB_H, z)
      floorGroup.add(unitGroup)

      // Timber floor plate
      const floorPlate = new THREE.Mesh(unitFloorGeo, materials.timberFloor)
      floorPlate.position.y = 0.03
      unitGroup.add(floorPlate)

      // Exterior walls (side + interior corridor wall)
      const exteriorGroup = new THREE.Group()
      exteriorGroup.visible = layers.exterior !== false
      unitGroup.add(exteriorGroup)

      const leftWall = new THREE.Mesh(sideWallGeo, materials.exteriorWall)
      leftWall.position.set(-UNIT_W / 2 + 0.05, UNIT_H / 2, 0)
      exteriorGroup.add(leftWall)

      const rightWall = new THREE.Mesh(sideWallGeo, materials.exteriorWall)
      rightWall.position.set(UNIT_W / 2 - 0.05, UNIT_H / 2, 0)
      exteriorGroup.add(rightWall)

      const innerWall = new THREE.Mesh(backWallGeo, materials.concrete)
      innerWall.position.set(0, UNIT_H / 2, -zSign * (UNIT_D / 2 - 0.05))
      exteriorGroup.add(innerWall)

      // Glazed facade with dark steel mullions
      const facadeZ = zSign * (UNIT_D / 2 - 0.05)
      const glassPane = new THREE.Mesh(glassPaneGeo, materials.glass)
      glassPane.position.set(0, UNIT_H * 0.46, facadeZ)
      exteriorGroup.add(glassPane)

      for (const mx of [-UNIT_W * 0.39, 0, UNIT_W * 0.39]) {
        const mullion = new THREE.Mesh(mullionGeo, materials.steelFrame)
        mullion.position.set(mx, UNIT_H * 0.46, facadeZ)
        exteriorGroup.add(mullion)
      }

      // Cantilevered Balcony
      const balconyZ = zSign * (UNIT_D / 2 + 0.36)
      const balconySlab = new THREE.Mesh(balconySlabGeo, materials.concreteDark)
      balconySlab.position.set(0, 0.05, balconyZ)
      unitGroup.add(balconySlab)

      const balconyGlass = new THREE.Mesh(balconyGlassGeo, materials.balconyGlass)
      balconyGlass.position.set(0, 0.3, balconyZ + zSign * 0.32)
      unitGroup.add(balconyGlass)

      const balconyRail = new THREE.Mesh(balconyRailGeo, materials.steelFrame)
      balconyRail.position.set(0, 0.56, balconyZ + zSign * 0.32)
      unitGroup.add(balconyRail)

      // Interior room partitions + subtle furniture silhouettes
      const interiorGroup = new THREE.Group()
      interiorGroup.visible = layers.interiors !== false
      unitGroup.add(interiorGroup)

      const partNS = new THREE.Mesh(partitionNSGeo, materials.interiorWall)
      partNS.position.set(0, UNIT_H * 0.36, -zSign * 0.55)
      interiorGroup.add(partNS)

      const partEW = new THREE.Mesh(partitionEWGeo, materials.interiorWall)
      partEW.position.set(0.75, UNIT_H * 0.36, 0)
      interiorGroup.add(partEW)

      // Sofa silhouette in living area
      const sofa = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.1, 0.32, 0.52)), materials.furnitureSoft)
      sofa.position.set(-0.75, 0.2, zSign * 0.65)
      interiorGroup.add(sofa)

      // Bed silhouette in bedroom
      const bed = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.0, 0.26, 1.1)), materials.furniture)
      bed.position.set(0.85, 0.17, zSign * 0.55)
      interiorGroup.add(bed)

      // Kitchen counter
      const counter = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.1, 0.42, 0.4)), materials.furniture)
      counter.position.set(-0.85, 0.24, -zSign * 1.0)
      interiorGroup.add(counter)

      // Status strip along balcony fascia (reflects real DB status/rent/condition)
      const statusHex = getStatusColorHex(unit, filterMode)
      const statusMat = new THREE.MeshStandardMaterial({ color: statusHex, roughness: 0.4 })
      unitMaterials.push(statusMat)
      const statusStrip = new THREE.Mesh(statusStripGeo, statusMat)
      statusStrip.position.set(0, 0.06, balconyZ + zSign * 0.34)
      unitGroup.add(statusStrip)

      // Selection highlight shell
      if (unit.id === selectedUnitId) {
        const highlight = new THREE.Mesh(hitboxGeo, materials.selectedHighlight)
        highlight.position.y = UNIT_H / 2
        unitGroup.add(highlight)
        const outline = new THREE.LineSegments(trackGeo(new THREE.EdgesGeometry(hitboxGeo)), materials.selectedOutline)
        outline.position.y = UNIT_H / 2
        unitGroup.add(outline)
      }

      // Invisible raycast hitbox for reliable click selection
      const hitboxMat = new THREE.MeshBasicMaterial({ visible: false })
      unitMaterials.push(hitboxMat)
      const hitbox = new THREE.Mesh(hitboxGeo, hitboxMat)
      hitbox.position.y = UNIT_H / 2
      hitbox.userData = { kind: 'unit', unit, unitGroup, floorNumber: floorNum }
      unitGroup.add(hitbox)
      interactiveMeshes.push(hitbox)

      unitRegistry.set(unit.id, { unit, unitGroup, floorGroup, floorNumber: floorNum, zSign })
    })
  })

  // 3. Roof Structure (moves with top floor when exploded)
  const topFloorGroup = floorGroups[floorGroups.length - 1]
  const roofGroup = new THREE.Group()
  roofGroup.position.y = SLAB_H + UNIT_H
  topFloorGroup.add(roofGroup)

  const roofSlab = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.22, 0.22, buildingD + 0.22)), materials.concrete)
  roofSlab.position.y = 0.11
  roofGroup.add(roofSlab)

  // Roof parapet
  const parapetFront = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.22, 0.35, 0.14)), materials.concreteDark)
  parapetFront.position.set(0, 0.35, buildingD / 2 + 0.04)
  roofGroup.add(parapetFront)
  const parapetBack = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.22, 0.35, 0.14)), materials.concreteDark)
  parapetBack.position.set(0, 0.35, -buildingD / 2 - 0.04)
  roofGroup.add(parapetBack)

  // Mechanical penthouse & solar array
  const mechBox = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.4, 0.75, 1.8)), materials.concreteDark)
  mechBox.position.set(0, 0.55, 0)
  roofGroup.add(mechBox)

  for (const sx of [-buildingW * 0.28, buildingW * 0.28]) {
    const solar = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.2, 0.06, 1.4)), materials.solarPanel)
    solar.position.set(sx, 0.34, 0)
    solar.rotation.x = 0.14
    roofGroup.add(solar)
  }

  return {
    root,
    floorGroups,
    interactiveMeshes,
    unitRegistry,
    dimensions: { buildingW, buildingD, floorStep: FLOOR_STEP, floorCount: sortedFloors.length },
    dispose() {
      geometries.forEach((g) => g.dispose())
      unitMaterials.forEach((m) => m.dispose())
    },
  }
}
