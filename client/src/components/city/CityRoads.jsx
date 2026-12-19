import { iso, isoPts } from './cityData.js'

function RoadStrip({ gx1, gy1, gx2, gy2, width, color }) {
  const isHorizontal = gy1 === gy2
  const hw = width / 2
  const corners = isHorizontal
    ? [iso(gx1, gy1 - hw), iso(gx2, gy2 - hw), iso(gx2, gy2 + hw), iso(gx1, gy1 + hw)]
    : [iso(gx1 - hw, gy1), iso(gx1 + hw, gy1), iso(gx2 + hw, gy2), iso(gx2 - hw, gy2)]
  return <polygon points={isoPts(corners)} fill={color} />
}

function Crosswalk({ gx, gy, axis }) {
  const stripes = [-0.7, -0.35, 0, 0.35, 0.7]
  return (
    <g opacity="0.72">
      {stripes.map((offset, idx) => {
        const pts =
          axis === 'x'
            ? [
                iso(gx - 0.35, gy + offset - 0.1),
                iso(gx + 0.35, gy + offset - 0.1),
                iso(gx + 0.35, gy + offset + 0.1),
                iso(gx - 0.35, gy + offset + 0.1),
              ]
            : [
                iso(gx + offset - 0.1, gy - 0.35),
                iso(gx + offset + 0.1, gy - 0.35),
                iso(gx + offset + 0.1, gy + 0.35),
                iso(gx + offset - 0.1, gy + 0.35),
              ]
        return <polygon key={idx} points={isoPts(pts)} fill="#f5f6f3" />
      })}
    </g>
  )
}

export function CityRoads({ activeRoute, onToggleRoute }) {
  const [c1x, c1y] = iso(-15, -2.1)
  const [c2x, c2y] = iso(15, -2.1)
  const [v1x, v1y] = iso(2.5, -15)
  const [v2x, v2y] = iso(2.5, 15)

  const streetlights = [
    [-9, -3.2],
    [-4, -3.2],
    [6, -3.2],
    [11, -3.2],
    [3.6, -7],
    [3.6, 5],
  ]

  return (
    <g className="city-roads">
      {/* Sidewalk curbs & bands */}
      <RoadStrip gx1={-16} gy1={-2.1} gx2={16} gy2={-2.1} width={3.0} color="#dfdcd2" />
      <RoadStrip gx1={2.5} gy1={-16} gx2={2.5} gy2={16} width={3.0} color="#dfdcd2" />
      <RoadStrip gx1={-3.5} gy1={-16} gx2={-3.5} gy2={16} width={2.3} color="#e2dfd6" />

      {/* Asphalt road surfaces */}
      <RoadStrip gx1={-16} gy1={-2.1} gx2={16} gy2={-2.1} width={2.0} color="url(#roadAsphalt)" />
      <RoadStrip gx1={2.5} gy1={-16} gx2={2.5} gy2={16} width={2.0} color="url(#roadAsphalt)" />
      <RoadStrip gx1={-3.5} gy1={-16} gx2={-3.5} gy2={16} width={1.5} color="#cfd4cf" />

      {/* Intersection Crosswalks */}
      <Crosswalk gx={1.0} gy={-2.1} axis="x" />
      <Crosswalk gx={4.0} gy={-2.1} axis="x" />
      <Crosswalk gx={2.5} gy={-3.6} axis="y" />
      <Crosswalk gx={2.5} gy={-0.6} axis="y" />

      {/* Centerlines */}
      <line
        x1={c1x}
        y1={c1y}
        x2={c2x}
        y2={c2y}
        stroke="#f4f5f2"
        strokeWidth="1.5"
        strokeDasharray="10 10"
        className={activeRoute === 'east-west' ? 'city-route-active' : ''}
      />
      <line
        x1={v1x}
        y1={v1y}
        x2={v2x}
        y2={v2y}
        stroke="#f4f5f2"
        strokeWidth="1.5"
        strokeDasharray="10 10"
        className={activeRoute === 'north-south' ? 'city-route-active' : ''}
      />

      {/* Interactive route hit targets */}
      <line
        x1={c1x}
        y1={c1y}
        x2={c2x}
        y2={c2y}
        stroke="transparent"
        strokeWidth="22"
        data-city-interactive="true"
        className="city-interactive-target"
        onClick={() => onToggleRoute('east-west')}
      />
      <line
        x1={v1x}
        y1={v1y}
        x2={v2x}
        y2={v2y}
        stroke="transparent"
        strokeWidth="22"
        data-city-interactive="true"
        className="city-interactive-target"
        onClick={() => onToggleRoute('north-south')}
      />

      {/* Visitor Parking Bay */}
      <polygon
        points={isoPts([iso(6.2, 1.2), iso(9.2, 1.2), iso(9.2, 2.8), iso(6.2, 2.8)])}
        fill="#cfd4cf"
        stroke="#eceee9"
        strokeWidth="1"
      />

      {/* Streetlights with soft ground light pools */}
      {streetlights.map(([lx, ly], idx) => {
        const [bx, by] = iso(lx, ly, 0)
        const [tx, ty] = iso(lx, ly, 0.95)
        return (
          <g key={idx} className="city-streetlight">
            <ellipse cx={bx} cy={by + 2} rx="14" ry="7" fill="url(#lampPool)" />
            <line x1={bx} y1={by} x2={tx} y2={ty} stroke="#6d756f" strokeWidth="1.5" />
            <circle cx={tx} cy={ty} r="2.2" fill="#f7dba0" />
            <circle cx={tx} cy={ty} r="8" fill="#f7dba0" opacity="0.18" />
          </g>
        )
      })}
    </g>
  )
}
