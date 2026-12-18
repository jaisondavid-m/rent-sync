import * as THREE from 'three'

export function buildSiteEnvironment({ buildingW, buildingD, materials, trackGeo }) {
  const envGroup = new THREE.Group()
  const treeCrowns = []

  const siteW = buildingW + 16
  const siteD = buildingD + 16

  // Outer ground plane
  const ground = new THREE.Mesh(trackGeo(new THREE.PlaneGeometry(siteW + 30, siteD + 30)), materials.ground)
  ground.rotation.x = -Math.PI / 2
  ground.position.y = -0.24
  ground.receiveShadow = true
  envGroup.add(ground)

  // Landscaped lawn terrace inside boundary
  const lawn = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(siteW, 0.06, siteD)), materials.lawn)
  lawn.position.set(0, -0.21, 0)
  lawn.receiveShadow = true
  envGroup.add(lawn)

  // Architectural stone foundation plinth
  const plinth = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(buildingW + 2.4, 0.34, buildingD + 2.4)), materials.plaza)
  plinth.position.set(0, -0.04, 0)
  plinth.receiveShadow = true
  envGroup.add(plinth)

  // Perimeter boundary walls with entrance opening
  const wallH = 0.65
  const backBoundary = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(siteW, wallH, 0.22)), materials.boundaryWall)
  backBoundary.position.set(0, 0.08, -siteD / 2)
  backBoundary.castShadow = true
  envGroup.add(backBoundary)

  const rightBoundary = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.22, wallH, siteD)), materials.boundaryWall)
  rightBoundary.position.set(siteW / 2, 0.08, 0)
  rightBoundary.castShadow = true
  envGroup.add(rightBoundary)

  const leftBoundary = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(0.22, wallH, siteD)), materials.boundaryWall)
  leftBoundary.position.set(-siteW / 2, 0.08, 0)
  leftBoundary.castShadow = true
  envGroup.add(leftBoundary)

  // Front boundary split around driveway & pedestrian gate
  const frontLeftW = siteW * 0.36
  const frontLeft = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(frontLeftW, wallH, 0.22)), materials.boundaryWall)
  frontLeft.position.set(-siteW / 2 + frontLeftW / 2, 0.08, siteD / 2)
  envGroup.add(frontLeft)

  const frontRight = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(frontLeftW, wallH, 0.22)), materials.boundaryWall)
  frontRight.position.set(siteW / 2 - frontLeftW / 2, 0.08, siteD / 2)
  envGroup.add(frontRight)

  // Pedestrian entrance walkway & reflecting pool
  const walkway = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.8, 0.06, siteD / 2 - buildingD / 2 + 0.5)), materials.walkway)
  walkway.position.set(0, -0.17, buildingD / 2 + (siteD / 2 - buildingD / 2) / 2)
  walkway.receiveShadow = true
  envGroup.add(walkway)

  // Reflecting water pool beside entrance
  const poolFrame = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.4, 0.14, 1.8)), materials.travertine)
  poolFrame.position.set(3.4, -0.12, buildingD / 2 + 2.0)
  envGroup.add(poolFrame)
  const poolWater = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.0, 0.15, 1.4)), materials.water)
  poolWater.position.set(3.4, -0.11, buildingD / 2 + 2.0)
  envGroup.add(poolWater)

  // Entrance driveway & visitor parking bays
  const driveway = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(3.8, 0.05, siteD - 1.5)), materials.driveway)
  driveway.position.set(-buildingW / 2 - 3.6, -0.18, 0.4)
  driveway.receiveShadow = true
  envGroup.add(driveway)

  for (let i = -1; i <= 2; i++) {
    const stripe = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.6, 0.06, 0.07)), materials.parkingLine)
    stripe.position.set(-buildingW / 2 - 3.6, -0.175, i * 2.5 - 0.8)
    envGroup.add(stripe)
  }

  // Warm outdoor bollard lights along walkway
  for (const bx of [-1.6, 1.6]) {
    for (const bz of [buildingD / 2 + 2.0, buildingD / 2 + 4.4]) {
      const post = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.05, 0.055, 0.62, 8)), materials.bronzeFrame)
      post.position.set(bx, 0.12, bz)
      envGroup.add(post)
      const glow = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.055, 0.055, 0.11, 8)), materials.warmGlow)
      glow.position.set(bx, 0.46, bz)
      envGroup.add(glow)
    }
  }

  // Sculpted trees & manicured shrubs
  const treeCoords = [
    [buildingW / 2 + 3.0, buildingD / 2 + 2.8, 1.0],
    [buildingW / 2 + 3.6, -buildingD / 2 - 2.0, 1.15],
    [buildingW / 2 + 2.8, 0.5, 0.9],
    [-buildingW / 2 - 1.3, buildingD / 2 + 3.6, 0.95],
    [-buildingW / 2 - 6.2, -buildingD / 2 + 1.5, 1.1],
    [0, -buildingD / 2 - 3.4, 1.05],
  ]

  treeCoords.forEach(([tx, tz, scale], idx) => {
    const tree = new THREE.Group()
    const trunk = new THREE.Mesh(trackGeo(new THREE.CylinderGeometry(0.09, 0.14, 1.2, 8)), materials.trunk)
    trunk.position.y = 0.4
    trunk.castShadow = true
    tree.add(trunk)

    const crownGroup = new THREE.Group()
    crownGroup.position.y = 1.2
    crownGroup.userData = { phase: idx * 1.3 }
    const c1 = new THREE.Mesh(trackGeo(new THREE.DodecahedronGeometry(0.85, 1)), materials.foliageMain)
    c1.position.y = 0.45
    c1.scale.set(1.1, 0.85, 1.1)
    c1.castShadow = true
    crownGroup.add(c1)

    const c2 = new THREE.Mesh(trackGeo(new THREE.DodecahedronGeometry(0.6, 1)), materials.foliageDark)
    c2.position.set(0.32, 0.85, 0.18)
    c2.castShadow = true
    crownGroup.add(c2)

    tree.add(crownGroup)
    treeCrowns.push(crownGroup)
    tree.position.set(tx, -0.18, tz)
    tree.scale.setScalar(scale)
    envGroup.add(tree)
  })

  // Low manicured hedge planters
  for (const hx of [-buildingW * 0.3, buildingW * 0.3]) {
    const hedge = new THREE.Mesh(trackGeo(new THREE.BoxGeometry(2.4, 0.42, 0.65)), materials.foliageDark)
    hedge.position.set(hx, 0.04, buildingD / 2 + 1.35)
    hedge.castShadow = true
    envGroup.add(hedge)
  }

  return {
    envGroup,
    updateWind(elapsedSec, reducedMotion) {
      if (reducedMotion) return
      for (const crown of treeCrowns) {
        const p = crown.userData.phase
        crown.rotation.z = Math.sin(elapsedSec * 0.9 + p) * 0.025
        crown.rotation.x = Math.cos(elapsedSec * 0.7 + p) * 0.018
      }
    },
  }
}
