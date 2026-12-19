import { useEffect, useRef, useState } from 'react'
import { CAR_ROUTES, iso } from './cityData.js'

export function CityVehicles({ reducedMotion }) {
  const carRefs = useRef({})
  const [pausedCarId, setPausedCarId] = useState('')
  const pausedRef = useRef('')

  useEffect(() => {
    pausedRef.current = pausedCarId
  }, [pausedCarId])

  useEffect(() => {
    if (reducedMotion) return
    let rafId = 0
    let last = performance.now()
    const progress = Object.fromEntries(CAR_ROUTES.map((c) => [c.id, c.offset]))

    function tick(now) {
      rafId = requestAnimationFrame(tick)
      if (document.hidden) {
        last = now
        return
      }
      const dt = Math.min((now - last) / 1000, 0.1)
      last = now

      for (const car of CAR_ROUTES) {
        if (pausedRef.current !== car.id) {
          progress[car.id] = (progress[car.id] + car.speed * dt) % 1
        }
        const t = progress[car.id]
        const gx = car.from[0] + (car.to[0] - car.from[0]) * t
        const gy = car.from[1] + (car.to[1] - car.from[1]) * t
        const [sx, sy] = iso(gx, gy, 0.08)
        const el = carRefs.current[car.id]
        if (el) {
          el.setAttribute('transform', `translate(${sx}, ${sy})`)
        }
      }
    }

    rafId = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(rafId)
  }, [reducedMotion])

  function handleCarClick(carId) {
    setPausedCarId(carId)
    setTimeout(() => {
      setPausedCarId((curr) => (curr === carId ? '' : curr))
    }, 1800)
  }

  return (
    <g className="city-vehicles">
      {CAR_ROUTES.map((car) => {
        const [ix, iy] = iso(
          car.from[0] + (car.to[0] - car.from[0]) * car.offset,
          car.from[1] + (car.to[1] - car.from[1]) * car.offset,
          0.08,
        )
        const isPaused = pausedCarId === car.id
        return (
          <g
            key={car.id}
            ref={(el) => {
              carRefs.current[car.id] = el
            }}
            transform={`translate(${ix}, ${iy})`}
            data-city-interactive="true"
            className="city-interactive-target"
            onClick={() => handleCarClick(car.id)}
          >
            <ellipse cx="1.5" cy="4.5" rx="10" ry="4.5" fill="#707a72" opacity="0.28" />
            <rect
              x="-8"
              y="-4"
              width="16"
              height="7.5"
              rx="2.6"
              fill={car.color}
              stroke={isPaused ? '#f4d58d' : '#ffffff'}
              strokeWidth={isPaused ? '1.6' : '0.8'}
            />
            <rect x="-4.5" y="-6.8" width="9" height="3.8" rx="1.4" fill="#d9e3e8" />
            <circle cx="6.5" cy="-1.2" r="1.1" fill="#fff3c4" />
          </g>
        )
      })}
    </g>
  )
}
