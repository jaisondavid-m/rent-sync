import * as THREE from 'three'

export function createCameraController(camera, controls, dimensions, reducedMotion) {
  const { buildingW, buildingD, floorStep, floorCount } = dimensions
  const totalH = Math.max(1, floorCount) * floorStep
  const span = Math.max(buildingW, buildingD, totalH)

  let anim = null
  let introAnim = null

  function getAspectScale() {
    const aspect = camera.aspect || 1.33
    if (aspect >= 1.05) return 1
    return Math.min(1.9, Math.max(1, 1.16 / Math.max(aspect, 0.5)))
  }

  function getPresetPose(preset, isExploded = false) {
    const explodeLift = isExploded ? Math.max(0, floorCount - 1) * 1.1 : 0
    const s = getAspectScale()
    if (preset === 'aerial') {
      return {
        pos: new THREE.Vector3((span * 1.3 + 5) * s, (totalH + span * 1.15 + 6) * s, (span * 1.35 + 5) * s),
        target: new THREE.Vector3(0, totalH * 0.42 + explodeLift * 0.5, 0),
      }
    }
    if (preset === 'front') {
      return {
        pos: new THREE.Vector3(0, totalH * 0.55 + explodeLift * 0.5 + 1.5, (span * 1.48 + 3.5) * s),
        target: new THREE.Vector3(0, totalH * 0.45 + explodeLift * 0.5, 0),
      }
    }
    if (preset === 'side') {
      return {
        pos: new THREE.Vector3((span * 1.48 + 3.5) * s, totalH * 0.55 + explodeLift * 0.5 + 1.5, 0),
        target: new THREE.Vector3(0, totalH * 0.45 + explodeLift * 0.5, 0),
      }
    }
    if (preset === 'top') {
      return {
        pos: new THREE.Vector3(0, (totalH + span * 1.4 + explodeLift + 4) * s, 0.01),
        target: new THREE.Vector3(0, totalH * 0.4, 0),
      }
    }
    if (preset === 'interior') {
      return {
        pos: new THREE.Vector3(3.2 * s, 2.8, 5.2 * s),
        target: new THREE.Vector3(0, 1.2, 0),
      }
    }
    // isometric / reset
    return {
      pos: new THREE.Vector3((span * 1.05 + 3.8) * s, (totalH * 0.82 + explodeLift * 0.65 + 4.4) * (1 + (s - 1) * 0.55), (span * 1.18 + 4.4) * s),
      target: new THREE.Vector3(0, totalH * 0.42 + explodeLift * 0.5, 0),
    }
  }

  function transitionTo(nextPos, nextTarget, speed = 1.9) {
    introAnim = null
    if (reducedMotion) {
      camera.position.copy(nextPos)
      controls.target.copy(nextTarget)
      controls.update()
      anim = null
      return
    }
    anim = {
      startPos: camera.position.clone(),
      startTarget: controls.target.clone(),
      endPos: nextPos.clone(),
      endTarget: nextTarget.clone(),
      progress: 0,
      speed,
    }
  }

  return {
    playIntro(onComplete) {
      if (reducedMotion) {
        const end = getPresetPose('isometric', false)
        camera.position.copy(end.pos)
        controls.target.copy(end.target)
        controls.update()
        onComplete?.()
        return
      }
      const start = getPresetPose('aerial', false)
      const end = getPresetPose('isometric', false)
      camera.position.copy(start.pos)
      controls.target.set(0, totalH * 0.55, 0)
      controls.update()
      anim = null
      introAnim = {
        startPos: start.pos,
        startTarget: new THREE.Vector3(0, totalH * 0.55, 0),
        endPos: end.pos,
        endTarget: end.target,
        progress: 0,
        onComplete,
      }
    },
    cancelIntro() {
      if (introAnim) {
        const cb = introAnim.onComplete
        introAnim = null
        const end = getPresetPose('isometric', false)
        transitionTo(end.pos, end.target, 2.8)
        cb?.()
      }
    },
    applyPreset(preset, isExploded = false) {
      const pose = getPresetPose(preset, isExploded)
      transitionTo(pose.pos, pose.target)
    },
    focusFloor(floorY) {
      const s = getAspectScale()
      transitionTo(
        new THREE.Vector3((span * 0.95 + 2.5) * s, floorY + 4.0, (span * 1.0 + 3.2) * s),
        new THREE.Vector3(0, floorY + 0.9, 0),
      )
    },
    focusUnit(worldPos, zSign = 1, closeUp = false) {
      const s = getAspectScale()
      const mult = (closeUp ? 0.62 : 1.0) * (1 + (s - 1) * 0.45)
      transitionTo(
        new THREE.Vector3(worldPos.x + 3.4 * mult, worldPos.y + 2.9 * mult, worldPos.z + zSign * 5.0 * mult),
        new THREE.Vector3(worldPos.x, worldPos.y + 0.78, worldPos.z),
      )
    },
    update(deltaSec) {
      if (introAnim) {
        introAnim.progress = Math.min(1, introAnim.progress + deltaSec * 0.34)
        const t = introAnim.progress
        // Cubic-in-out cinematic easing
        const ease = t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2
        // Subtle sweeping orbital arc during descent
        const arcAngle = (1 - ease) * 0.32
        const basePos = new THREE.Vector3().lerpVectors(introAnim.startPos, introAnim.endPos, ease)
        const cosA = Math.cos(arcAngle)
        const sinA = Math.sin(arcAngle)
        camera.position.set(
          basePos.x * cosA - basePos.z * sinA,
          basePos.y,
          basePos.x * sinA + basePos.z * cosA,
        )
        controls.target.lerpVectors(introAnim.startTarget, introAnim.endTarget, ease)
        if (introAnim.progress >= 1) {
          const cb = introAnim.onComplete
          introAnim = null
          cb?.()
        }
        return ease
      }
      if (anim) {
        anim.progress = Math.min(1, anim.progress + deltaSec * anim.speed)
        const ease = 1 - Math.pow(1 - anim.progress, 3)
        camera.position.lerpVectors(anim.startPos, anim.endPos, ease)
        controls.target.lerpVectors(anim.startTarget, anim.endTarget, ease)
        if (anim.progress >= 1) {
          anim = null
        }
      }
      return 1
    },
  }
}
