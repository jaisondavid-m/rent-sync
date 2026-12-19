import { useEffect, useRef, useState } from 'react'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { buildArchitecturalScene } from './buildingGeometry.js'
import { createCameraController } from './cameraSystem.js'
import { setupLightingAndEnvironment } from './lightingAndEnvironment.js'
import { createArchitecturalMaterials } from './materials.js'
import { buildSpatialMarkers } from './spatialMarkers.js'

const EXPLODE_GAP = 2.25
const DARK_BG = new THREE.Color(0x0f1813)
const DAY_BG = new THREE.Color(0xe7ece6)

function BuildingCanvas({
  units,
  maintenance,
  aiInspections,
  selectedFloor,
  selectedUnitId,
  filterMode,
  exploded,
  layers,
  cameraPreset,
  cameraTrigger,
  introActive,
  onIntroComplete,
  onSelectUnit,
  onInspectUnit,
  onSelectMaintenance,
}) {
  const containerRef = useRef(null)
  const [floorLabels, setFloorLabels] = useState([])
  const [webglError] = useState(() => {
    try {
      const c = document.createElement('canvas')
      if (!c.getContext('webgl2') && !c.getContext('webgl')) {
        return 'WebGL is unavailable on this device. Switch to the 2D Floor Grid.'
      }
      return ''
    } catch {
      return 'WebGL is unavailable on this device. Switch to the 2D Floor Grid.'
    }
  })

  const callbacksRef = useRef({ onIntroComplete, onSelectUnit, onInspectUnit, onSelectMaintenance })
  useEffect(() => {
    callbacksRef.current = { onIntroComplete, onSelectUnit, onInspectUnit, onSelectMaintenance }
  }, [onIntroComplete, onSelectUnit, onInspectUnit, onSelectMaintenance])

  const stateRef = useRef({
    exploded,
    selectedFloor,
    selectedUnitId,
    cameraPreset,
    introActive,
  })
  const controllerRef = useRef(null)
  const sceneRef = useRef(null)
  const explodeProgressRef = useRef(0)

  useEffect(() => {
    stateRef.current = { exploded, selectedFloor, selectedUnitId, cameraPreset, introActive }
  }, [exploded, selectedFloor, selectedUnitId, cameraPreset, introActive])

  // Trigger camera transitions cleanly
  useEffect(() => {
    const ctrl = controllerRef.current
    const built = sceneRef.current
    if (!ctrl || !built || introActive) return

    if (selectedUnitId && built.unitRegistry.has(selectedUnitId)) {
      const entry = built.unitRegistry.get(selectedUnitId)
      const worldPos = new THREE.Vector3()
      entry.unitGroup.getWorldPosition(worldPos)
      ctrl.focusUnit(worldPos, entry.zSign, cameraPreset === 'interior')
      return
    }
    if (selectedFloor !== 'ALL') {
      const fg = built.floorGroups.find((f) => String(f.userData.floorNumber) === String(selectedFloor))
      if (fg) {
        ctrl.focusFloor(fg.position.y)
        return
      }
    }
    ctrl.applyPreset(cameraPreset || 'isometric', exploded)
  }, [selectedUnitId, selectedFloor, cameraPreset, cameraTrigger, exploded, introActive])

  // Allow skipping/replaying intro
  useEffect(() => {
    const ctrl = controllerRef.current
    if (!ctrl) return
    if (introActive) {
      ctrl.playIntro(() => callbacksRef.current.onIntroComplete?.())
    } else {
      ctrl.cancelIntro()
    }
  }, [introActive])

  useEffect(() => {
    if (webglError) return
    const container = containerRef.current
    if (!container) return

    let renderer
    try {
      renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: 'high-performance' })
    } catch {
      return
    }

    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const width = container.clientWidth || 720
    const height = container.clientHeight || 540
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
    renderer.setSize(width, height)
    container.innerHTML = ''
    container.appendChild(renderer.domElement)

    const scene = new THREE.Scene()
    const bgColor = stateRef.current.introActive && !reducedMotion ? DARK_BG.clone() : DAY_BG.clone()
    scene.background = bgColor
    scene.fog = new THREE.Fog(bgColor.getHex(), 32, 85)

    const camera = new THREE.PerspectiveCamera(40, width / height, 0.1, 160)
    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enableDamping = !reducedMotion
    controls.dampingFactor = 0.065
    controls.maxPolarAngle = Math.PI / 2 - 0.03
    controls.minDistance = 5.5
    controls.maxDistance = 48

    const matKit = createArchitecturalMaterials()
    const built = buildArchitecturalScene({
      units,
      materials: matKit.materials,
      selectedUnitId: stateRef.current.selectedUnitId,
      filterMode,
      layers,
    })
    scene.add(built.root)
    sceneRef.current = built

    const envLight = setupLightingAndEnvironment(
      renderer,
      scene,
      built.dimensions.buildingW,
      built.dimensions.buildingD,
    )

    const markers = buildSpatialMarkers({
      maintenance,
      aiInspections,
      unitRegistry: built.unitRegistry,
      interactiveMeshes: built.interactiveMeshes,
      visible: layers.markers !== false,
    })

    const ctrl = createCameraController(camera, controls, built.dimensions, reducedMotion)
    controllerRef.current = ctrl
    if (stateRef.current.introActive) {
      ctrl.playIntro(() => callbacksRef.current.onIntroComplete?.())
    } else {
      ctrl.applyPreset(stateRef.current.cameraPreset || 'isometric', stateRef.current.exploded)
    }

    // Raycasting: click & double-click
    const raycaster = new THREE.Raycaster()
    const pointer = new THREE.Vector2()
    let downX = 0
    let downY = 0

    function pickHit(e) {
      const rect = renderer.domElement.getBoundingClientRect()
      pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
      pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
      raycaster.setFromCamera(pointer, camera)
      const hits = raycaster.intersectObjects(built.interactiveMeshes, false)
      if (hits.length === 0) return null
      const activeFloor = stateRef.current.selectedFloor
      return (
        hits.find((h) => {
          const fn = h.object.userData?.floorNumber
          return activeFloor === 'ALL' || !fn || String(fn) === String(activeFloor)
        }) || hits[0]
      )
    }

    function onPointerDown(e) {
      downX = e.clientX
      downY = e.clientY
      if (stateRef.current.introActive) {
        callbacksRef.current.onIntroComplete?.()
      }
    }

    function onPointerUp(e) {
      if (Math.hypot(e.clientX - downX, e.clientY - downY) > 6) return
      const hit = pickHit(e)
      if (!hit) return
      const data = hit.object.userData
      if (data.kind === 'maintenance') {
        callbacksRef.current.onSelectUnit?.(data.unitId)
        callbacksRef.current.onSelectMaintenance?.(data.request)
      } else if (data.kind === 'unit') {
        callbacksRef.current.onSelectUnit?.(data.unit.id)
      }
    }

    function onDoubleClick(e) {
      const hit = pickHit(e)
      if (!hit) return
      const data = hit.object.userData
      if (data.kind === 'unit' || data.kind === 'maintenance') {
        const uid = data.kind === 'unit' ? data.unit.id : data.unitId
        callbacksRef.current.onInspectUnit?.(uid)
      }
    }

    renderer.domElement.addEventListener('pointerdown', onPointerDown)
    renderer.domElement.addEventListener('pointerup', onPointerUp)
    renderer.domElement.addEventListener('dblclick', onDoubleClick)

    const resizeObserver = new ResizeObserver(() => {
      if (!container) return
      const w = container.clientWidth || 720
      const h = container.clientHeight || 540
      camera.aspect = w / h
      camera.updateProjectionMatrix()
      renderer.setSize(w, h)
    })
    resizeObserver.observe(container)

    const clock = new THREE.Clock()
    const projVec = new THREE.Vector3()
    let frameId = 0
    let labelTick = 0

    function animate() {
      frameId = requestAnimationFrame(animate)
      const delta = Math.min(clock.getDelta(), 0.05)
      const elapsed = clock.elapsedTime
      const { exploded: isExploded, selectedFloor: activeFloor } = stateRef.current

      // Staggered architectural floor separation easing
      const targetExplode = isExploded ? 1 : 0
      if (reducedMotion) {
        explodeProgressRef.current = targetExplode
      } else {
        explodeProgressRef.current += (targetExplode - explodeProgressRef.current) * Math.min(1, delta * 5.2)
      }

      for (const fg of built.floorGroups) {
        const { baseY, floorIndex, floorNumber } = fg.userData
        const stagger = Math.max(0, Math.min(1, explodeProgressRef.current * 1.15 - floorIndex * 0.08))
        const easedStagger = 1 - Math.pow(1 - stagger, 3)
        fg.position.y = baseY + easedStagger * floorIndex * EXPLODE_GAP
        fg.visible = activeFloor === 'ALL' || Number(activeFloor) === floorNumber
      }

      built.updateSite(elapsed, reducedMotion)
      envLight.updateSun(elapsed, reducedMotion)
      markers.updatePulse(elapsed, reducedMotion)
      const introEase = ctrl.update(delta)

      // Smoothly transition sky backdrop from dark presentation to sunlit day
      bgColor.lerpColors(DARK_BG, DAY_BG, introEase)
      scene.background = bgColor
      scene.fog.color.copy(bgColor)

      controls.update()
      renderer.render(scene, camera)

      labelTick++
      if (labelTick % 6 === 0) {
        if (isExploded || explodeProgressRef.current > 0.15) {
          const w = container.clientWidth || 720
          const h = container.clientHeight || 540
          const nextLabels = built.floorGroups
            .filter((fg) => fg.visible)
            .map((fg) => {
              projVec.set(-built.dimensions.buildingW / 2 - 0.9, fg.position.y + 1.0, 0)
              projVec.project(camera)
              return {
                floorNumber: fg.userData.floorNumber,
                x: (projVec.x * 0.5 + 0.5) * w,
                y: (-projVec.y * 0.5 + 0.5) * h,
                visible: projVec.z < 1,
              }
            })
          setFloorLabels(nextLabels)
        } else {
          setFloorLabels((prev) => (prev.length === 0 ? prev : []))
        }
      }
    }
    animate()

    return () => {
      cancelAnimationFrame(frameId)
      resizeObserver.disconnect()
      renderer.domElement.removeEventListener('pointerdown', onPointerDown)
      renderer.domElement.removeEventListener('pointerup', onPointerUp)
      renderer.domElement.removeEventListener('dblclick', onDoubleClick)
      controllerRef.current = null
      sceneRef.current = null
      markers.dispose()
      built.dispose()
      envLight.dispose()
      matKit.dispose()
      controls.dispose()
      renderer.dispose()
    }
  }, [units, maintenance, aiInspections, filterMode, layers, selectedUnitId, webglError])

  if (webglError) {
    return <p className="alert-banner alert-error">{webglError}</p>
  }

  return (
    <div className="twin-viewport-shell">
      <div className="twin-canvas-wrap" ref={containerRef} aria-label="Interactive 3D property twin" />
      {floorLabels.map(
        (lbl) =>
          lbl.visible && (
            <span
              className="twin-floor-tag"
              key={lbl.floorNumber}
              style={{ transform: `translate(${lbl.x}px, ${lbl.y}px)` }}
            >
              Floor {lbl.floorNumber}
            </span>
          ),
      )}
    </div>
  )
}

export default BuildingCanvas
