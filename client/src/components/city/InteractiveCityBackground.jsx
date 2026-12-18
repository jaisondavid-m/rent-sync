import { useEffect, useRef, useState } from 'react'
import { CITY_BUILDINGS } from './cityData.js'
import { CityBuildings } from './CityBuildings.jsx'
import { CityParks } from './CityParks.jsx'
import { CityRoads } from './CityRoads.jsx'
import { CityVehicles } from './CityVehicles.jsx'
import './city.css'

function InteractiveCityBackground({ variant = 'workspace' }) {
  const [selectedBuildingId, setSelectedBuildingId] = useState('')
  const [activeRoute, setActiveRoute] = useState('')
  const [activePark, setActivePark] = useState(false)
  const [reducedMotion] = useState(() => {
    if (typeof window === 'undefined') return false
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches
  })

  const skyLayerRef = useRef(null)
  const groundLayerRef = useRef(null)
  const buildingLayerRef = useRef(null)

  useEffect(() => {
    if (reducedMotion) return
    const isCoarse = window.matchMedia('(pointer: coarse)').matches
    if (isCoarse) return

    let targetX = 0
    let targetY = 0
    let currX = 0
    let currY = 0
    let rafId = 0

    function onPointerMove(e) {
      targetX = (e.clientX / window.innerWidth - 0.5) * 2
      targetY = (e.clientY / window.innerHeight - 0.5) * 2
    }

    function animate() {
      rafId = requestAnimationFrame(animate)
      if (document.hidden) return

      currX += (targetX - currX) * 0.06
      currY += (targetY - currY) * 0.06

      if (skyLayerRef.current) {
        skyLayerRef.current.style.transform = `translate3d(${-currX * 5}px, ${-currY * 3}px, 0)`
      }
      if (groundLayerRef.current) {
        groundLayerRef.current.style.transform = `translate3d(${-currX * 10}px, ${-currY * 6}px, 0)`
      }
      if (buildingLayerRef.current) {
        buildingLayerRef.current.style.transform = `translate3d(${-currX * 16}px, ${-currY * 10}px, 0)`
      }
    }

    window.addEventListener('pointermove', onPointerMove, { passive: true })
    rafId = requestAnimationFrame(animate)

    return () => {
      cancelAnimationFrame(rafId)
      window.removeEventListener('pointermove', onPointerMove)
    }
  }, [reducedMotion])

  return (
    <div
      className={`city-bg-root city-bg-${variant}`}
      aria-hidden="true"
    >
      <svg
        className="city-bg-svg"
        preserveAspectRatio="xMidYMid slice"
        viewBox="0 0 1600 960"
      >
        <defs>
          <linearGradient id="citySkyGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#f3f5f1" />
            <stop offset="100%" stopColor="#e9ede7" />
          </linearGradient>
        </defs>

        <rect width="1600" height="960" fill="url(#citySkyGrad)" />

        {/* Distant clouds / atmospheric depth layer */}
        <g ref={skyLayerRef} className="city-layer-distant">
          <ellipse cx="290" cy="130" rx="110" ry="26" fill="#ffffff" opacity="0.55" />
          <ellipse cx="1280" cy="110" rx="135" ry="28" fill="#ffffff" opacity="0.5" />
          <ellipse cx="840" cy="85" rx="95" ry="20" fill="#ffffff" opacity="0.4" />
        </g>

        {/* Ground, Roads, Parks, & Vehicles layer */}
        <g ref={groundLayerRef}>
          <CityRoads
            activeRoute={activeRoute}
            onToggleRoute={(r) => setActiveRoute((curr) => (curr === r ? '' : r))}
          />
          <CityParks
            activePark={activePark}
            onTogglePark={() => setActivePark((v) => !v)}
          />
          <CityVehicles reducedMotion={reducedMotion} />
        </g>

        {/* Architectural Buildings layer */}
        <g ref={buildingLayerRef}>
          <CityBuildings
            buildings={CITY_BUILDINGS}
            selectedBuildingId={selectedBuildingId}
            onSelectBuilding={(id) => setSelectedBuildingId((curr) => (curr === id ? '' : id))}
          />
        </g>
      </svg>
    </div>
  )
}

export default InteractiveCityBackground
