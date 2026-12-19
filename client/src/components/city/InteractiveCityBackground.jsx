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

  const svgRef = useRef(null)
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

      currX += (targetX - currX) * 0.055
      currY += (targetY - currY) * 0.055

      if (svgRef.current) {
        svgRef.current.style.transform = `perspective(1400px) rotateX(${(-currY * 1.1).toFixed(2)}deg) rotateY(${(currX * 1.2).toFixed(2)}deg) scale(1.03)`
      }
      if (skyLayerRef.current) {
        skyLayerRef.current.style.transform = `translate3d(${-currX * 6}px, ${-currY * 4}px, 0)`
      }
      if (groundLayerRef.current) {
        groundLayerRef.current.style.transform = `translate3d(${-currX * 11}px, ${-currY * 7}px, 0)`
      }
      if (buildingLayerRef.current) {
        buildingLayerRef.current.style.transform = `translate3d(${-currX * 18}px, ${-currY * 11}px, 0)`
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
    <div className={`city-bg-root city-bg-${variant}`} aria-hidden="true">
      <svg
        ref={svgRef}
        className="city-bg-svg"
        preserveAspectRatio="xMidYMid slice"
        viewBox="0 0 1600 960"
      >
        <defs>
          <linearGradient id="citySkyGrad" x1="0" y1="0" x2="0.4" y2="1">
            <stop offset="0%" stopColor="#f3f5f1" />
            <stop offset="100%" stopColor="#e7ece5" />
          </linearGradient>
          <linearGradient id="roadAsphalt" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#ccd2cd" />
            <stop offset="100%" stopColor="#c0c7c2" />
          </linearGradient>
          <linearGradient id="parkLawn" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#d7e4d3" />
            <stop offset="100%" stopColor="#c6d7c2" />
          </linearGradient>
          <linearGradient id="pondWater" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#b2ccd4" />
            <stop offset="100%" stopColor="#94b5bf" />
          </linearGradient>
          <linearGradient id="glassReflect" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#bed2dc" />
            <stop offset="100%" stopColor="#8fa7b4" />
          </linearGradient>
          <linearGradient id="windowWarm" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#fae6b2" />
            <stop offset="100%" stopColor="#ebc87a" />
          </linearGradient>
          <radialGradient id="lampPool" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#f7dba0" stopOpacity="0.32" />
            <stop offset="100%" stopColor="#f7dba0" stopOpacity="0" />
          </radialGradient>
        </defs>

        <rect width="1600" height="960" fill="url(#citySkyGrad)" />

        <g ref={skyLayerRef} className="city-layer-distant">
          <ellipse cx="290" cy="130" rx="115" ry="26" fill="#ffffff" opacity="0.58" />
          <ellipse cx="1280" cy="110" rx="140" ry="28" fill="#ffffff" opacity="0.52" />
          <ellipse cx="840" cy="85" rx="95" ry="20" fill="#ffffff" opacity="0.42" />
        </g>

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
