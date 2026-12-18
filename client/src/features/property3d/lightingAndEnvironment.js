import * as THREE from 'three'
import { RoomEnvironment } from 'three/examples/jsm/environments/RoomEnvironment.js'

export function setupLightingAndEnvironment(renderer, scene, buildingW, buildingD) {
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.06
  renderer.shadowMap.enabled = true
  renderer.shadowMap.type = THREE.PCFSoftShadowMap

  // Physically-based image-based lighting for glass, bronze, and stone reflections
  const pmrem = new THREE.PMREMGenerator(renderer)
  const roomEnv = new RoomEnvironment()
  const envTarget = pmrem.fromScene(roomEnv, 0.04)
  scene.environment = envTarget.texture
  roomEnv.dispose()

  const hemi = new THREE.HemisphereLight(0xf6f8f5, 0x8e968c, 0.72)
  scene.add(hemi)

  // Key sun light with tight soft shadow frustum
  const sun = new THREE.DirectionalLight(0xfff5e4, 1.55)
  sun.position.set(18, 28, 20)
  sun.castShadow = true
  const shadowSpan = Math.max(buildingW, buildingD) * 0.9 + 8
  sun.shadow.mapSize.set(1024, 1024)
  sun.shadow.camera.near = 4
  sun.shadow.camera.far = 75
  sun.shadow.camera.left = -shadowSpan
  sun.shadow.camera.right = shadowSpan
  sun.shadow.camera.top = shadowSpan
  sun.shadow.camera.bottom = -shadowSpan
  sun.shadow.bias = -0.0005
  sun.shadow.normalBias = 0.02
  scene.add(sun)

  // Cool architectural fill light
  const fill = new THREE.DirectionalLight(0xcfe0ea, 0.42)
  fill.position.set(-18, 12, -16)
  scene.add(fill)

  // Warm lobby entrance glow
  const lobbyGlow = new THREE.PointLight(0xffd296, 1.6, 10, 1.6)
  lobbyGlow.position.set(0, 1.8, buildingD / 2 + 0.5)
  scene.add(lobbyGlow)

  return {
    sun,
    lobbyGlow,
    updateSun(elapsedSec, reducedMotion) {
      if (reducedMotion) return
      const drift = Math.sin(elapsedSec * 0.14)
      sun.position.x = 18 + drift * 3.5
      sun.position.z = 20 + Math.cos(elapsedSec * 0.11) * 2.5
      lobbyGlow.intensity = 1.5 + Math.sin(elapsedSec * 1.4) * 0.12
    },
    dispose() {
      envTarget.dispose()
      pmrem.dispose()
    },
  }
}
