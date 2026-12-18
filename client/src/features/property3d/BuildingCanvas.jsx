import { useEffect, useRef, useState } from 'react'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { buildArchitecturalScene } from './buildingGeometry.js'
import { createCameraController } from './cameraSystem.js'
import { createArchitecturalMaterials } from './materials.js'
import { buildSpatialMarkers } from './spatialMarkers.js'

const EXPLODE_GAP = 2.15

function BuildingCanvas({
  units,
  maintenance,
  selectedFloor,
  selectedUnitId,
  filterMode,
  exploded,
  layers,
  cameraPreset,
  cameraTrigger,
  onSelectUnit,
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

  const callbacksRef = useRef({ onSelectUnit, onSelectMaintenance })
  useEffect(() => {
    callbacksRef.current = { onSelectUnit, onSelectMaintenance }
  }, [onSelectUnit, onSelectMaintenance])

  const stateRef = useRef({
    exploded,
    selectedFloor,
    selectedUnitId,
    cameraPreset,
  })
  const controllerRef = useRef(null)
  const sceneRef = useRef(null)

  useEffect(() => {
    stateRef.current = { exploded, selectedFloor, selectedUnitId, cameraPreset }
  }, [exploded, selectedFloor, selectedUnitId, cameraPreset])

  // Trigger camera preset / floor / unit focus transitions without rebuilding WebGL scene
  useEffect(() => {
    const ctrl = controllerRef.current
    const built = sceneRef.current
    if (!ctrl || !built) return

    if (selectedUnitId && built.unitRegistry.has(selectedUnitId)) {
      const entry = built.unitRegistry.get(selectedUnitId)
      const worldPos = new THREE.Vector3()
      entry.unitGroup.getWorldPosition(worldPos)
      ctrl.focusUnit(worldPos, entry.zSign)
      return
    }
    if (selectedFloor !== 'ALL') {
      const fg = built.floorGroups.find((f) => String(f.userData.floorNumber) === String(selectedFloor))
      if (fg) {
        ctrl.focusFloor(fg.position.y)
        return
      }
    }
    ctrl.applyPreset(cameraPreset || 'isometric')
  }, [selectedUnitId, selectedFloor, cameraPreset, cameraTrigger])

  // Build WebGL scene when structural/data props change
  useEffect(() => {
    if (webglError) return
    const container = containerRef.current
    if (!container) return

    let renderer
    try {
      renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: 'low-power' })
    } catch {
      return
    }

    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const width = container.clientWidth || 720
    const height = container.clientHeight || 500
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
    renderer.setSize(width, height)
    renderer.setClearColor(0xedf1ed, 1)
    container.innerHTML = ''
    container.appendChild(renderer.domElement)

    const scene = new THREE.Scene()
    scene.fog = new THREE.Fog(0xedf1ed, 28, 75)

    const camera = new THREE.PerspectiveCamera(40, width / height, 0.1, 160)
    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enableDamping = !reducedMotion
    controls.dampingFactor = 0.075
    controls.maxPolarAngle = Math.PI / 2 - 0.04
    controls.minDistance = 6
    controls.maxDistance = 46

    // Soft architectural lighting
    scene.add(new THREE.HemisphereLight(0xffffff, 0xcfd6ce, 0.95))
    const keyLight = new THREE.DirectionalLight(0xfffaf0, 0.85)
    keyLight.position.set(16, 26, 18)
    scene.add(keyLight)
    const fillLight = new THREE.DirectionalLight(0xdbe6ec, 0.35)
    fillLight.position.set(-14, 10, -12)
    scene.add(fillLight)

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

    const markers = buildSpatialMarkers({
      maintenance,
      unitRegistry: built.unitRegistry,
      interactiveMeshes: built.interactiveMeshes,
      visible: layers.markers !== false,
    })

    const ctrl = createCameraController(camera, controls, built.dimensions, reducedMotion)
    controllerRef.current = ctrl
    ctrl.applyPreset(stateRef.current.cameraPreset || 'isometric')

    // Raycasting (click vs orbit drag)
    const raycaster = new THREE.Raycaster()
    const pointer = new THREE.Vector2()
    let downX = 0
    let downY = 0

    function onPointerDown(e) {
      downX = e.clientX
      downY = e.clientY
    }

    function onPointerUp(e) {
      if (Math.hypot(e.clientX - downX, e.clientY - downY) > 6) return
      const rect = renderer.domElement.getBoundingClientRect()
      pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
      pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
      raycaster.setFromCamera(pointer, camera)
      const hits = raycaster.intersectObjects(built.interactiveMeshes, false)
      if (hits.length === 0) return

      // Prioritize visible floor if isolated
      const activeFloor = stateRef.current.selectedFloor
      const visibleHit =
        hits.find((h) => {
          const fn = h.object.userData?.floorNumber
          return activeFloor === 'ALL' || !fn || String(fn) === String(activeFloor)
        }) || hits[0]

      const data = visibleHit.object.userData
      if (data.kind === 'maintenance') {
        callbacksRef.current.onSelectUnit?.(data.unitId)
        callbacksRef.current.onSelectMaintenance?.(data.request)
      } else if (data.kind === 'unit') {
        callbacksRef.current.onSelectUnit?.(data.unit.id)
      }
    }

    renderer.domElement.addEventListener('pointerdown', onPointerDown)
    renderer.domElement.addEventListener('pointerup', onPointerUp)

    const resizeObserver = new ResizeObserver(() => {
      if (!container) return
      const w = container.clientWidth || 720
      const h = container.clientHeight || 500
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

      // Smooth vertical floor separation & floor isolation visibility
      for (const fg of built.floorGroups) {
        const { baseY, floorIndex, floorNumber } = fg.userData
        const targetY = baseY + (isExploded ? floorIndex * EXPLODE_GAP : 0)
        if (reducedMotion) {
          fg.position.y = targetY
        } else {
          fg.position.y += (targetY - fg.position.y) * Math.min(1, delta * 8)
        }
        fg.visible = activeFloor === 'ALL' || Number(activeFloor) === floorNumber
      }

      markers.updatePulse(elapsed, reducedMotion)
      ctrl.update(delta)
      controls.update()
      renderer.render(scene, camera)

      // Update projected floor labels every ~6 frames when exploded
      labelTick++
      if (labelTick % 6 === 0) {
        if (isExploded) {
          const w = container.clientWidth || 720
          const h = container.clientHeight || 500
          const nextLabels = built.floorGroups
            .filter((fg) => fg.visible)
            .map((fg) => {
              projVec.set(-built.dimensions.buildingW / 2 - 0.8, fg.position.y + 0.9, 0)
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
      controllerRef.current = null
      sceneRef.current = null
      markers.dispose()
      built.dispose()
      matKit.dispose()
      controls.dispose()
      renderer.dispose()
    }
  }, [units, maintenance, filterMode, layers, selectedUnitId, webglError])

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
