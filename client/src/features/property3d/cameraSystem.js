import * as THREE from 'three'

export function createCameraController(camera, controls, dimensions, reducedMotion) {
  const { buildingW, buildingD, floorStep, floorCount } = dimensions
  const totalH = Math.max(1, floorCount) * floorStep
  const span = Math.max(buildingW, buildingD, totalH)

  let anim = null

  function getPresetPose(preset) {
    if (preset === 'front') {
      return {
        pos: new THREE.Vector3(0, totalH * 0.55 + 1.5, span * 1.45 + 3),
        target: new THREE.Vector3(0, totalH * 0.45, 0),
      }
    }
    if (preset === 'top') {
      return {
        pos: new THREE.Vector3(0, totalH + span * 1.45 + 4, 0.01),
        target: new THREE.Vector3(0, totalH * 0.4, 0),
      }
    }
    // isometric / reset
    return {
      pos: new THREE.Vector3(span * 1.05 + 3.5, totalH * 0.8 + 4.5, span * 1.15 + 4.5),
      target: new THREE.Vector3(0, totalH * 0.42, 0),
    }
  }

  function transitionTo(nextPos, nextTarget) {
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
    }
  }

  return {
    applyPreset(preset) {
      const pose = getPresetPose(preset)
      transitionTo(pose.pos, pose.target)
    },
    focusFloor(floorY) {
      transitionTo(
        new THREE.Vector3(span * 0.95 + 2.5, floorY + 4.2, span * 1.0 + 3.2),
        new THREE.Vector3(0, floorY + 0.9, 0),
      )
    },
    focusUnit(worldPos, zSign = 1) {
      transitionTo(
        new THREE.Vector3(worldPos.x + 3.6, worldPos.y + 3.2, worldPos.z + zSign * 5.2),
        new THREE.Vector3(worldPos.x, worldPos.y + 0.75, worldPos.z),
      )
    },
    update(deltaSec) {
      if (!anim) return
      anim.progress = Math.min(1, anim.progress + deltaSec * 2.1)
      const ease = 1 - Math.pow(1 - anim.progress, 3)
      camera.position.lerpVectors(anim.startPos, anim.endPos, ease)
      controls.target.lerpVectors(anim.startTarget, anim.endTarget, ease)
      if (anim.progress >= 1) {
        anim = null
      }
    },
  }
}
