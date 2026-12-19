import { iso, isoPts } from './cityData.js'

function IsometricBuilding({ building, isSelected, onSelect }) {
  const { id, gx, gy, w, d, h, roofColor, leftColor, rightColor, accent, windows, rooftop } = building

  // Angled directional sun shadow
  const shadowPts = isoPts([
    iso(gx + w, gy, 0),
    iso(gx + w + h * 0.42, gy + h * 0.18, 0),
    iso(gx + w + h * 0.42, gy + d + h * 0.18, 0),
    iso(gx, gy + d, 0),
  ])

  const leftFace = isoPts([iso(gx, gy + d, 0), iso(gx + w, gy + d, 0), iso(gx + w, gy + d, h), iso(gx, gy + d, h)])
  const rightFace = isoPts([iso(gx + w, gy, 0), iso(gx + w, gy + d, 0), iso(gx + w, gy + d, h), iso(gx + w, gy, h)])
  const roofFace = isoPts([iso(gx, gy, h), iso(gx + w, gy, h), iso(gx + w, gy + d, h), iso(gx, gy + d, h)])

  // Subtle parapet rim inset on flat roofs
  const innerRoof = isoPts([
    iso(gx + 0.22, gy + 0.22, h),
    iso(gx + w - 0.22, gy + 0.22, h),
    iso(gx + w - 0.22, gy + d - 0.22, h),
    iso(gx + 0.22, gy + d - 0.22, h),
  ])

  // Ground-floor architectural lobby glazing
  const lobbyGlass = isoPts([
    iso(gx + w * 0.22, gy + d, 0.05),
    iso(gx + w * 0.78, gy + d, 0.05),
    iso(gx + w * 0.78, gy + d, 0.7),
    iso(gx + w * 0.22, gy + d, 0.7),
  ])

  const [cols, rows] = windows
  const leftWins = []
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      const wx = gx + 0.35 + (c / Math.max(1, cols)) * (w - 0.5)
      const wz = 0.85 + r * ((h - 1.1) / Math.max(1, rows))
      if (wz + 0.4 > h - 0.15) continue
      const pts = isoPts([
        iso(wx, gy + d, wz),
        iso(wx + 0.44, gy + d, wz),
        iso(wx + 0.44, gy + d, wz + 0.42),
        iso(wx, gy + d, wz + 0.42),
      ])
      const lit = isSelected || (r + c + id.length) % 3 === 0
      leftWins.push({ key: `lw-${r}-${c}`, pts, lit })
    }
  }

  const rightWins = []
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < Math.max(2, cols - 1); c++) {
      const wy = gy + 0.35 + (c / Math.max(1, cols - 1)) * (d - 0.6)
      const wz = 0.85 + r * ((h - 1.1) / Math.max(1, rows))
      if (wz + 0.4 > h - 0.15) continue
      const pts = isoPts([
        iso(gx + w, wy, wz),
        iso(gx + w, wy + 0.38, wz),
        iso(gx + w, wy + 0.38, wz + 0.42),
        iso(gx + w, wy, wz + 0.42),
      ])
      const lit = isSelected || (r * 2 + c) % 4 === 0
      rightWins.push({ key: `rw-${r}-${c}`, pts, lit })
    }
  }

  return (
    <g
      data-city-interactive="true"
      className={`city-building city-interactive-target ${isSelected ? 'is-building-selected' : ''}`}
      onClick={() => onSelect(id)}
    >
      <polygon points={shadowPts} fill="#9aa79b" opacity="0.22" />
      <g className="city-building-body">
        <polygon points={leftFace} fill={leftColor} stroke="#929a93" strokeWidth="0.9" />
        <polygon points={rightFace} fill={rightColor} stroke="#858e87" strokeWidth="0.9" />
        <polygon points={roofFace} fill={roofColor} stroke={isSelected ? accent : '#9aa29b'} strokeWidth={isSelected ? '1.8' : '0.9'} />
        {rooftop !== 'pitched' ? (
          <polygon points={innerRoof} fill="none" stroke="#c3bfb5" strokeWidth="0.9" />
        ) : null}

        {/* Ground-floor architectural lobby glass */}
        <polygon points={lobbyGlass} fill="url(#glassReflect)" stroke="#7c8780" strokeWidth="0.7" />

        {/* Rooftop architectural detail */}
        {rooftop === 'garden' ? (
          <polygon
            points={isoPts([
              iso(gx + 0.45, gy + 0.45, h + 0.02),
              iso(gx + w - 0.45, gy + 0.45, h + 0.02),
              iso(gx + w - 0.45, gy + d - 0.45, h + 0.02),
              iso(gx + 0.45, gy + d - 0.45, h + 0.02),
            ])}
            fill="#b6ceb5"
          />
        ) : rooftop === 'hvac' ? (
          <g>
            <polygon
              points={isoPts([
                iso(gx + w * 0.32, gy + d * 0.32, h + 0.28),
                iso(gx + w * 0.68, gy + d * 0.32, h + 0.28),
                iso(gx + w * 0.68, gy + d * 0.68, h + 0.28),
                iso(gx + w * 0.32, gy + d * 0.68, h + 0.28),
              ])}
              fill="#c8ccc4"
              stroke="#8f9790"
              strokeWidth="0.8"
            />
          </g>
        ) : null}

        {/* Reflective & Lit Windows */}
        {leftWins.map((win) => (
          <polygon
            key={win.key}
            points={win.pts}
            fill={win.lit ? 'url(#windowWarm)' : 'url(#glassReflect)'}
            opacity={win.lit ? 0.94 : 0.72}
          />
        ))}
        {rightWins.map((win) => (
          <polygon
            key={win.key}
            points={win.pts}
            fill={win.lit ? 'url(#windowWarm)' : 'url(#glassReflect)'}
            opacity={win.lit ? 0.86 : 0.64}
          />
        ))}
      </g>
    </g>
  )
}

export function CityBuildings({ buildings, selectedBuildingId, onSelectBuilding }) {
  const sorted = [...buildings].sort((a, b) => a.gx + a.gy - (b.gx + b.gy))
  return (
    <g className="city-buildings">
      {sorted.map((b) => (
        <IsometricBuilding
          key={b.id}
          building={b}
          isSelected={selectedBuildingId === b.id}
          onSelect={onSelectBuilding}
        />
      ))}
    </g>
  )
}
