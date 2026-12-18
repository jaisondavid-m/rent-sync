import { iso, isoPts } from './cityData.js'

function IsometricBuilding({ building, isSelected, onSelect }) {
  const { id, gx, gy, w, d, h, roofColor, leftColor, rightColor, accent, windows, rooftop } = building

  // Base shadow
  const shadowPts = isoPts([
    iso(gx - 0.3, gy + d + 0.3),
    iso(gx + w + 0.4, gy + d + 0.3),
    iso(gx + w + 0.4, gy - 0.2),
    iso(gx - 0.3, gy - 0.2),
  ])

  // 3 visible isometric faces
  const leftFace = isoPts([iso(gx, gy + d, 0), iso(gx + w, gy + d, 0), iso(gx + w, gy + d, h), iso(gx, gy + d, h)])
  const rightFace = isoPts([iso(gx + w, gy, 0), iso(gx + w, gy + d, 0), iso(gx + w, gy + d, h), iso(gx + w, gy, h)])
  const roofFace = isoPts([iso(gx, gy, h), iso(gx + w, gy, h), iso(gx + w, gy + d, h), iso(gx, gy + d, h)])

  const [cols, rows] = windows
  const leftWins = []
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      const wx = gx + 0.35 + (c / Math.max(1, cols)) * (w - 0.5)
      const wz = 0.45 + r * ((h - 0.7) / Math.max(1, rows))
      const pts = isoPts([
        iso(wx, gy + d, wz),
        iso(wx + 0.42, gy + d, wz),
        iso(wx + 0.42, gy + d, wz + 0.42),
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
      const wz = 0.45 + r * ((h - 0.7) / Math.max(1, rows))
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
      <polygon points={shadowPts} fill="#a8b2a8" opacity="0.22" />
      <g className="city-building-body">
        <polygon points={leftFace} fill={leftColor} stroke="#9aa29b" strokeWidth="0.9" />
        <polygon points={rightFace} fill={rightColor} stroke="#8f9790" strokeWidth="0.9" />
        <polygon points={roofFace} fill={roofColor} stroke={isSelected ? accent : '#9aa29b'} strokeWidth={isSelected ? '1.8' : '0.9'} />

        {/* Rooftop architectural detail */}
        {rooftop === 'garden' ? (
          <polygon
            points={isoPts([
              iso(gx + 0.4, gy + 0.4, h + 0.02),
              iso(gx + w - 0.4, gy + 0.4, h + 0.02),
              iso(gx + w - 0.4, gy + d - 0.4, h + 0.02),
              iso(gx + 0.4, gy + d - 0.4, h + 0.02),
            ])}
            fill="#bdd2bc"
          />
        ) : rooftop === 'hvac' ? (
          <polygon
            points={isoPts([
              iso(gx + w * 0.35, gy + d * 0.35, h + 0.3),
              iso(gx + w * 0.65, gy + d * 0.35, h + 0.3),
              iso(gx + w * 0.65, gy + d * 0.65, h + 0.3),
              iso(gx + w * 0.35, gy + d * 0.65, h + 0.3),
            ])}
            fill="#c3c7bf"
            stroke="#8f9790"
            strokeWidth="0.8"
          />
        ) : null}

        {/* Windows */}
        {leftWins.map((win) => (
          <polygon
            key={win.key}
            points={win.pts}
            fill={win.lit ? '#f6dfa4' : '#9fb3bf'}
            opacity={win.lit ? 0.92 : 0.62}
          />
        ))}
        {rightWins.map((win) => (
          <polygon
            key={win.key}
            points={win.pts}
            fill={win.lit ? '#efd392' : '#8ea3af'}
            opacity={win.lit ? 0.88 : 0.58}
          />
        ))}
      </g>
    </g>
  )
}

export function CityBuildings({ buildings, selectedBuildingId, onSelectBuilding }) {
  // Painter's algorithm sort: back-to-front by (gx + gy)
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
