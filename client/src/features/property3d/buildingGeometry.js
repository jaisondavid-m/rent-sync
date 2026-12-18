import * as THREE from 'three'
import { getStatusColorHex } from './materials.js'
import { buildSiteEnvironment } from './siteEnvironment.js'

const UNIT_W = 3.5
const UNIT_D = 3.1
const UNIT_H = 2.05
const SLAB_H = 0.22
const FLOOR_STEP = UNIT_H + SLAB_H + 0.06
const CORRIDOR_GAP = 1.25
const UNIT_GAP = 0.32

export const ROOM_OFFSETS = {
  Kitchen: new THREE.Vector3(-0.9, 0.75, -0.75),
  Bathroom: new THREE.Vector3(0.95, 0.75, -0.75),
  'Living Room': new THREE.Vector3(-0.8, 0.75, 0.68),
  Bedroom: new THREE.Vector3(0.85, 0.75, 0.62),
  'HVAC / Utility': new THREE.Vector3(0, 1.15, -0.95),
  'Exterior / Common': new THREE.Vector3(0, 1.0, 1.6),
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
  const unitRegistry = new Map()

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

  const buildingW = rowsPerSide * (UNIT_W + UNIT_GAP) + 1.6
  const buildingD = cols * UNIT_D + CORRIDOR_GAP + 1.5

  // 1. Site Environment & Landscaping
  const site = buildSiteEnvironment({ buildingW, buildingD, materials, trackGeo })
  site.envGroup.visible = layers.landscaping !== false
  root.add(site.envGroup)

  // Grand entrance canopy & timber soffit at ground level
  const entranceGroup = new THREE.Group()
  const canopyFrame = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.8, 0.12, 1.85)), materials.bronzeFrame)
  canopyFrame.position.set(0, 2.05, buildingD / 2 + 0.85)
  canopyFrame.castShadow = true
  entranceGroup.add(canopyFrame)
  const canopySoffit = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.5, 0.05, 1.6)), materials.teakWood)
  canopySoffit.position.set(0, 1.98, buildingD / 2 + 0.85)
  entranceGroup.add(canopySoffit)
  const portalLeft = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.32, 2.05, 0.35)), materials.travertine)
  portalLeft.position.set(-1.65, 1.02, buildingD / 2 + 0.1)
  portalLeft.castShadow = true
  entranceGroup.add(portalLeft)
  const portalRight = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.32, 2.05, 0.35)), materials.travertine)
  portalRight.position.set(1.65, 1.02, buildingD / 2 + 0.1)
  portalRight.castShadow = true
  entranceGroup.add(portalRight)
  root.add(entranceGroup)

  // Shared unit geometries
  const unitFloorGeo = trackGeo(new THREE.BoxGeometry(UNIT_W - 0.06, 0.06, UNIT_D - 0.06))
  const sideWallGeo = trackGeo(new THREE.BoxGeometry(0.09, UNIT_H - 0.08, UNIT_D - 0.1))
  const backWallGeo = trackGeo(new THREE.BoxGeometry(UNIT_W - 0.1, UNIT_H - 0.08, 0.09))
  const partNSGeo = trackGeo(new THREE.BoxGeometry(0.06, UNIT_H * 0.72, UNIT_D * 0.46))
  const partEWGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.46, UNIT_H * 0.72, 0.06))
  const glassPaneGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.8, UNIT_H * 0.76, 0.04))
  const mullionGeo = trackGeo(new THREE.BoxGeometry(0.06, UNIT_H * 0.8, 0.09))
  const transomGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.82, 0.05, 0.08))
  const louverGeo = trackGeo(new THREE.BoxGeometry(0.04, UNIT_H * 0.78, 0.2))
  const balconySlabGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.76, 0.09, 0.78))
  const balconyDeckGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.72, 0.03, 0.7))
  const balconyGlassGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.74, 0.52, 0.035))
  const balconyRailGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.76, 0.045, 0.055))
  const hitboxGeo = trackGeo(new THREE.BoxGeometry(UNIT_W, UNIT_H, UNIT_D))
  const statusStripGeo = trackGeo(new THREE.BoxGeometry(UNIT_W * 0.68, 0.075, 0.08))

  // 2. Floors & Apartments
  sortedFloors.forEach((floorNum, floorIdx) => {
    const floorGroup = new THREE.Group()
    const baseY = 0.14 + floorIdx * FLOOR_STEP
    floorGroup.position.y = baseY
    floorGroup.userData = { floorNumber: floorNum, floorIndex: floorIdx, baseY }
    root.add(floorGroup)
    floorGroups.push(floorGroup)

    // Architectural concrete floor slab + dark bronze edge trim
    const slab = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW, SLAB_H, buildingD)), materials.travertine)
    slab.position.set(0, SLAB_H / 2, 0)
    slab.castShadow = true
    slab.receiveShadow = true
    floorGroup.add(slab)

    const trim = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.16, 0.06, buildingD + 0.16)), materials.bronzeFrame)
    trim.position.set(0, 0.03, 0)
    floorGroup.add(trim)

    // Central elevator & staircase glass-backed core
    const core = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.65, UNIT_H, CORRIDOR_GAP * 0.85)), materials.coreShaft)
    core.position.set(0, SLAB_H + UNIT_H / 2, 0)
    core.castShadow = true
    floorGroup.add(core)

    // Structural perimeter piloti/columns
    for (const cx of [-buildingW / 2 + 0.2, 0, buildingW / 2 - 0.2]) {
      for (const cz of [-buildingD / 2 + 0.2, buildingD / 2 - 0.2]) {
        const col = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.24, UNIT_H, 0.24)), materials.bronzeFrame)
        col.position.set(cx, SLAB_H + UNIT_H / 2, cz)
        col.castShadow = true
        floorGroup.add(col)
      }
    }

    const floorUnits = floorsMap.get(floorNum) || []
    floorUnits.forEach((unit, idx) => {
      const sideIdx = idx % cols
      const colIdx = Math.floor(idx / cols)
      const x = (colIdx - (rowsPerSide - 1) / 2) * (UNIT_W + UNIT_GAP)
      const zSign = sideIdx === 0 ? 1 : -1
      const z = zSign * (CORRIDOR_GAP / 2 + UNIT_D / 2)

      const unitGroup = new THREE.Group()
      unitGroup.position.set(x, SLAB_H, z)
      floorGroup.add(unitGroup)

      // Oak interior floor plate
      const floorPlate = new THREE.Mesh(unitFloorGeo, materials.oakFloor)
      floorPlate.position.y = 0.03
      floorPlate.receiveShadow = true
      unitGroup.add(floorPlate)

      // Exterior Curtain Wall, Mullions, & Cedar Louvers
      const exteriorGroup = new THREE.Group()
      exteriorGroup.visible = layers.exterior !== false
      unitGroup.add(exteriorGroup)

      const leftWall = new THREE.Mesh(sideWallGeo, materials.travertine)
      leftWall.position.set(-UNIT_W / 2 + 0.05, UNIT_H / 2, 0)
      leftWall.castShadow = true
      exteriorGroup.add(leftWall)

      const rightWall = new THREE.Mesh(sideWallGeo, materials.travertine)
      rightWall.position.set(UNIT_W / 2 - 0.05, UNIT_H / 2, 0)
      rightWall.castShadow = true
      exteriorGroup.add(rightWall)

      const innerWall = new THREE.Mesh(backWallGeo, materials.concrete)
      innerWall.position.set(0, UNIT_H / 2, -zSign * (UNIT_D / 2 - 0.05))
      exteriorGroup.add(innerWall)

      const facadeZ = zSign * (UNIT_D / 2 - 0.05)
      const glassPane = new THREE.Mesh(glassPaneGeo, materials.glass)
      glassPane.position.set(0, UNIT_H * 0.48, facadeZ)
      exteriorGroup.add(glassPane)

      for (const mx of [-UNIT_W * 0.4, -UNIT_W * 0.13, UNIT_W * 0.13, UNIT_W * 0.4]) {
        const mullion = new THREE.Mesh(mullionGeo, materials.bronzeFrame)
        mullion.position.set(mx, UNIT_H * 0.48, facadeZ)
        exteriorGroup.add(mullion)
      }

      const transom = new THREE.Mesh(transomGeo, materials.bronzeFrame)
      transom.position.set(0, UNIT_H * 0.82, facadeZ)
      exteriorGroup.add(transom)

      // Architectural Cedar Sun-Shading Louvers on one side bay
      for (let li = 0; li < 3; li++) {
        const louver = new THREE.Mesh(louverGeo, materials.teakWood)
        louver.position.set(UNIT_W * 0.25 + li * 0.16, UNIT_H * 0.48, facadeZ + zSign * 0.08)
        louver.castShadow = true
        exteriorGroup.add(louver)
      }

      // Cantilevered Balcony with Teak Deck + Glass Balustrade
      const balconyZ = zSign * (UNIT_D / 2 + 0.39)
      const balconySlab = new THREE.Mesh(balconySlabGeo, materials.concreteDark)
      balconySlab.position.set(0, 0.05, balconyZ)
      balconySlab.castShadow = true
      unitGroup.add(balconySlab)

      const balconyDeck = new THREE.Mesh(balconyDeckGeo, materials.teakWood)
      balconyDeck.position.set(0, 0.105, balconyZ)
      unitGroup.add(balconyDeck)

      const balconyGlass = new THREE.Mesh(balconyGlassGeo, materials.balconyGlass)
      balconyGlass.position.set(0, 0.35, balconyZ + zSign * 0.35)
      unitGroup.add(balconyGlass)

      const balconyRail = new THREE.Mesh(balconyRailGeo, materials.bronzeFrame)
      balconyRail.position.set(0, 0.62, balconyZ + zSign * 0.35)
      unitGroup.add(balconyRail)

      // Detailed 4-Zone Apartment Interior (Living, Kitchen, Bedroom, Bathroom)
      const interiorGroup = new THREE.Group()
      interiorGroup.visible = layers.interiors !== false
      unitGroup.add(interiorGroup)

      const partNS = new THREE.Mesh(partNSGeo, materials.plasterWall)
      partNS.position.set(0, UNIT_H * 0.36, -zSign * 0.55)
      interiorGroup.add(partNS)

      const partEW = new THREE.Mesh(partEWGeo, materials.plasterWall)
      partEW.position.set(0.75, UNIT_H * 0.36, 0)
      interiorGroup.add(partEW)

      // Living Room: Sofa + coffee table
      const sofa = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.18, 0.32, 0.54)), materials.furnitureSoft)
      sofa.position.set(-0.8, 0.2, zSign * 0.68)
      interiorGroup.add(sofa)
      const table = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.65, 0.18, 0.36)), materials.teakWood)
      table.position.set(-0.8, 0.13, zSign * 0.18)
      interiorGroup.add(table)

      // Bedroom: Queen bed + headboard
      const bed = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.05, 0.26, 1.12)), materials.furniture)
      bed.position.set(0.85, 0.17, zSign * 0.55)
      interiorGroup.add(bed)

      // Kitchen: L-counter
      const counter = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.15, 0.44, 0.42)), materials.concreteDark)
      counter.position.set(-0.88, 0.26, -zSign * 1.02)
      interiorGroup.add(counter)

      // Bathroom: Vanity + shower enclosure
      const vanity = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.68, 0.42, 0.38)), materials.travertine)
      vanity.position.set(0.95, 0.25, -zSign * 1.02)
      interiorGroup.add(vanity)

      // Status indicator fascia strip
      const statusHex = getStatusColorHex(unit, filterMode)
      const statusMat = new THREE.MeshStandardMaterial({ color: statusHex, roughness: 0.38 })
      unitMaterials.push(statusMat)
      const statusStrip = new THREE.Mesh(statusStripGeo, statusMat)
      statusStrip.position.set(0, 0.06, balconyZ + zSign * 0.38)
      unitGroup.add(statusStrip)

      // Selection highlight
      if (unit.id === selectedUnitId) {
        const highlight = new THREE.Mesh(hitboxGeo, materials.selectedHighlight)
        highlight.position.y = UNIT_H / 2
        unitGroup.add(highlight)
        const outline = new THREE.LineSegments(trackGeo(new THREE.EdgesGeometry(hitboxGeo)), materials.selectedOutline)
        outline.position.y = UNIT_H / 2
        unitGroup.add(outline)
      }

      // Raycast hitbox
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

  // 3. Sculpted Rooftop Sky Terrace & Solar Array
  const topFloorGroup = floorGroups[floorGroups.length - 1]
  const roofGroup = new THREE.Group()
  roofGroup.position.y = SLAB_H + UNIT_H
  topFloorGroup.add(roofGroup)

  const roofSlab = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.24, 0.24, buildingD + 0.24)), materials.travertine)
  roofSlab.position.y = 0.12
  roofSlab.castShadow = true
  roofSlab.receiveShadow = true
  roofGroup.add(roofSlab)

  // Glass rooftop terrace railing
  for (const rz of [buildingD / 2 + 0.08, -buildingD / 2 - 0.08]) {
    const railGlass = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.1, 0.45, 0.04)), materials.balconyGlass)
    railGlass.position.set(0, 0.46, rz)
    roofGroup.add(railGlass)
    const railCap = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 0.16, 0.05, 0.07)), materials.bronzeFrame)
    railCap.position.set(0, 0.7, rz)
    roofGroup.add(railCap)
  }

  // Timber rooftop pergola + architectural penthouse core
  const mechBox = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.6, 0.85, 1.9)), materials.concrete)
  mechBox.position.set(0, 0.66, 0)
  mechBox.castShadow = true
  roofGroup.add(mechBox)

  const pergolaDeck = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.4, 0.05, 2.2)), materials.teakWood)
  pergolaDeck.position.set(-buildingW * 0.26, 0.26, 0)
  roofGroup.add(pergolaDeck)

  for (const sx of [buildingW * 0.26, buildingW * 0.36]) {
    const solar = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(1.4, 0.06, 2.2)), materials.solarPanel)
    solar.position.set(sx, 0.4, 0)
    solar.rotation.z = -0.18
    solar.castShadow = true
    roofGroup.add(solar)
  }

  return {
    root,
    floorGroups,
    interactiveMeshes,
    unitRegistry,
    updateSite: site.updateWind,
    dimensions: { buildingW, buildingD, floorStep: FLOOR_STEP, floorCount: sortedFloors.length },
    dispose() {
      geometries.forEach((g) => g.dispose())
      unitMaterials.forEach((m) => m.dispose())
    },
  }
}
