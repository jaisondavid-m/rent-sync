import { useEffect, useRef, useState } from 'react'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

const COLOR_MAP = {
  OCCUPIED_PAID: 0x368051,
  OCCUPIED_DUE: 0xd29d46,
  OCCUPIED_OVERDUE: 0xc24135,
  VACANT: 0x9aa59d,
  MAINTENANCE: 0xd97706,
  GOOD: 0x368051,
  FAIR: 0xd29d46,
  NEEDS_REPAIR: 0xc24135,
}

function getUnitColor(unit, viewMode) {
  if (viewMode === 'condition') {
    return COLOR_MAP[unit.conditionRating] || COLOR_MAP.GOOD
  }
  if (unit.status === 'VACANT') return COLOR_MAP.VACANT
  if (unit.status === 'MAINTENANCE') return COLOR_MAP.MAINTENANCE
  if (unit.rentStatus === 'OVERDUE') return COLOR_MAP.OCCUPIED_OVERDUE
  if (unit.rentStatus === 'DUE' || unit.rentStatus === 'PARTIALLY_PAID') return COLOR_MAP.OCCUPIED_DUE
  return COLOR_MAP.OCCUPIED_PAID
}

function BuildingCanvas({
  units,
  maintenance,
  selectedFloor,
  selectedUnitId,
  viewMode,
  onSelectUnit,
  onSelectMaintenance,
}) {
  const containerRef = useRef(null)
  const [webglError] = useState(() => {
    try {
      const c = document.createElement('canvas')
      if (!c.getContext('webgl2') && !c.getContext('webgl')) {
        return 'WebGL is unavailable on this device. Use the 2D Floor Grid below.'
      }
      return ''
    } catch {
      return 'WebGL is unavailable on this device. Use the 2D Floor Grid below.'
    }
  })
  const onSelectUnitRef = useRef(onSelectUnit)
  const onSelectMaintRef = useRef(onSelectMaintenance)

  useEffect(() => {
    onSelectUnitRef.current = onSelectUnit
    onSelectMaintRef.current = onSelectMaintenance
  }, [onSelectUnit, onSelectMaintenance])

  useEffect(() => {
    if (webglError) return
    const container = containerRef.current
    if (!container) return

    let renderer
    try {
      renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: 'low-power' })
    } catch {
      container.textContent = 'WebGL is unavailable on this device. Use the 2D Floor Grid below.'
      return
    }

    const width = container.clientWidth || 640
    const height = container.clientHeight || 440
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
    renderer.setSize(width, height)
    renderer.setClearColor(0xf2f5f2, 1)
    container.innerHTML = ''
    container.appendChild(renderer.domElement)

    const scene = new THREE.Scene()
    const camera = new THREE.PerspectiveCamera(42, width / height, 0.1, 200)

    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enableDamping = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    controls.dampingFactor = 0.08
    controls.maxPolarAngle = Math.PI / 2 - 0.05
    controls.minDistance = 6
    controls.maxDistance = 42

    // Lighting
    scene.add(new THREE.AmbientLight(0xffffff, 0.85))
    const dirLight = new THREE.DirectionalLight(0xffffff, 0.85)
    dirLight.position.set(12, 22, 14)
    scene.add(dirLight)

    // Group units by floor
    const floorsMap = new Map()
    for (const u of units) {
      const fl = u.floorNumber || 1
      if (!floorsMap.has(fl)) floorsMap.set(fl, [])
      floorsMap.get(fl).push(u)
    }
    const sortedFloors = Array.from(floorsMap.keys()).sort((a, b) => a - b)
    const maxUnitsPerFloor = Math.max(1, ...Array.from(floorsMap.values()).map((arr) => arr.length))
    const cols = Math.min(4, maxUnitsPerFloor)
    const rowsPerFloor = Math.ceil(maxUnitsPerFloor / cols)

    const unitWidth = 2.6
    const unitDepth = 2.4
    const unitHeight = 1.45
    const gap = 0.35
    const floorStep = 2.05

    const buildingWidth = cols * (unitWidth + gap) + 0.8
    const buildingDepth = rowsPerFloor * (unitDepth + gap) + 0.8

    // Ground plaza
    const groundGeo = new THREE.PlaneGeometry(buildingWidth + 14, buildingDepth + 14)
    const groundMat = new THREE.MeshStandardMaterial({ color: 0xe6ece6, roughness: 0.95 })
    const ground = new THREE.Mesh(groundGeo, groundMat)
    ground.rotation.x = -Math.PI / 2
    ground.position.y = -0.1
    scene.add(ground)

    const interactiveMeshes = []
    const unitPositions = new Map()

    sortedFloors.forEach((floorNum, floorIdx) => {
      const isDimmed = selectedFloor !== 'ALL' && Number(selectedFloor) !== floorNum
      const yBase = floorIdx * floorStep

      // Floor slab
      const slabGeo = new THREE.BoxGeometry(buildingWidth, 0.18, buildingDepth)
      const slabMat = new THREE.MeshStandardMaterial({
        color: isDimmed ? 0xd9ded9 : 0xc7d1c8,
        transparent: isDimmed,
        opacity: isDimmed ? 0.25 : 1,
      })
      const slab = new THREE.Mesh(slabGeo, slabMat)
      slab.position.set(0, yBase, 0)
      scene.add(slab)

      const floorUnits = floorsMap.get(floorNum) || []
      floorUnits.forEach((unit, idx) => {
        const col = idx % cols
        const row = Math.floor(idx / cols)
        const x = (col - (cols - 1) / 2) * (unitWidth + gap)
        const z = (row - (rowsPerFloor - 1) / 2) * (unitDepth + gap)
        const y = yBase + 0.18 + unitHeight / 2

        unitPositions.set(unit.id, new THREE.Vector3(x, y + unitHeight / 2 + 0.35, z))

        const isSelected = unit.id === selectedUnitId
        const colorHex = getUnitColor(unit, viewMode)
        const boxGeo = new THREE.BoxGeometry(unitWidth, unitHeight, unitDepth)
        const boxMat = new THREE.MeshStandardMaterial({
          color: colorHex,
          transparent: isDimmed,
          opacity: isDimmed ? 0.18 : 0.92,
          emissive: isSelected ? 0x1e4d30 : 0x000000,
          emissiveIntensity: isSelected ? 0.45 : 0,
        })
        const mesh = new THREE.Mesh(boxGeo, boxMat)
        mesh.position.set(x, y, z)
        mesh.userData = { kind: 'unit', unit }
        scene.add(mesh)
        if (!isDimmed) {
          interactiveMeshes.push(mesh)
        }

        const edges = new THREE.LineSegments(
          new THREE.EdgesGeometry(boxGeo),
          new THREE.LineBasicMaterial({
            color: isSelected ? 0x112a1b : 0xffffff,
            transparent: true,
            opacity: isDimmed ? 0.15 : isSelected ? 0.95 : 0.45,
          }),
        )
        mesh.add(edges)
      })
    })

    // Spatial maintenance pins for open/in-progress requests
    const openMaint = (maintenance || []).filter((m) => m.status === 'OPEN' || m.status === 'IN_PROGRESS')
    const offsetCount = new Map()
    for (const req of openMaint) {
      if (!req.unitId || !unitPositions.has(req.unitId)) continue
      const unitObj = units.find((u) => u.id === req.unitId)
      if (selectedFloor !== 'ALL' && unitObj && Number(selectedFloor) !== unitObj.floorNumber) continue

      const count = offsetCount.get(req.unitId) || 0
      offsetCount.set(req.unitId, count + 1)

      const basePos = unitPositions.get(req.unitId)
      const pinColor = req.priority === 'URGENT' || req.priority === 'HIGH' ? 0xd92d20 : 0xf59e0b
      const pinGeo = new THREE.SphereGeometry(0.24, 16, 16)
      const pinMat = new THREE.MeshStandardMaterial({ color: pinColor, emissive: pinColor, emissiveIntensity: 0.35 })
      const pin = new THREE.Mesh(pinGeo, pinMat)
      pin.position.set(basePos.x + (count - 0.5) * 0.45, basePos.y, basePos.z)
      pin.userData = { kind: 'maintenance', request: req, unitId: req.unitId }
      scene.add(pin)
      interactiveMeshes.push(pin)
    }

    const totalHeight = Math.max(1, sortedFloors.length) * floorStep
    camera.position.set(buildingWidth * 1.15 + 4, totalHeight * 0.85 + 4, buildingDepth * 1.35 + 5)
    controls.target.set(0, totalHeight * 0.42, 0)
    controls.update()

    // Raycasting on pointer click (distinguish drag vs click)
    const raycaster = new THREE.Raycaster()
    const pointer = new THREE.Vector2()
    let downX = 0
    let downY = 0

    function onPointerDown(e) {
      downX = e.clientX
      downY = e.clientY
    }

    function onPointerUp(e) {
      const dist = Math.hypot(e.clientX - downX, e.clientY - downY)
      if (dist > 6) return
      const rect = renderer.domElement.getBoundingClientRect()
      pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
      pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
      raycaster.setFromCamera(pointer, camera)
      const hits = raycaster.intersectObjects(interactiveMeshes, false)
      if (hits.length > 0) {
        const hit = hits[0].object.userData
        if (hit.kind === 'maintenance') {
          onSelectUnitRef.current?.(hit.unitId)
          onSelectMaintRef.current?.(hit.request)
        } else if (hit.kind === 'unit') {
          onSelectUnitRef.current?.(hit.unit.id)
        }
      }
    }

    renderer.domElement.addEventListener('pointerdown', onPointerDown)
    renderer.domElement.addEventListener('pointerup', onPointerUp)

    const resizeObserver = new ResizeObserver(() => {
      if (!container) return
      const w = container.clientWidth || 640
      const h = container.clientHeight || 440
      camera.aspect = w / h
      camera.updateProjectionMatrix()
      renderer.setSize(w, h)
    })
    resizeObserver.observe(container)

    let frameId = 0
    function animate() {
      frameId = requestAnimationFrame(animate)
      controls.update()
      renderer.render(scene, camera)
    }
    animate()

    return () => {
      cancelAnimationFrame(frameId)
      resizeObserver.disconnect()
      renderer.domElement.removeEventListener('pointerdown', onPointerDown)
      renderer.domElement.removeEventListener('pointerup', onPointerUp)
      controls.dispose()
      renderer.dispose()
    }
  }, [units, maintenance, selectedFloor, selectedUnitId, viewMode, webglError])

  if (webglError) {
    return <p className="alert-banner alert-error">{webglError}</p>
  }

  return <div className="twin-canvas-wrap" ref={containerRef} aria-label="Interactive 3D property twin" />
}

export default BuildingCanvas
