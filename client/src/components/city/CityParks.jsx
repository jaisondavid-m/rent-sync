import { CITY_TREES, iso, isoPts } from './cityData.js'

export function CityParks({ activePark, onTogglePark }) {
  const parkCorners = [iso(-6.8, -0.5), iso(-3.8, -0.5), iso(-3.8, 3.6), iso(-6.8, 3.6)]
  const pondCorners = [iso(-5.8, 0.8), iso(-4.4, 0.8), iso(-4.4, 2.2), iso(-5.8, 2.2)]

  return (
    <g className="city-parks">
      {/* Central Green Park */}
      <g
        data-city-interactive="true"
        className={`city-interactive-target city-park-zone ${activePark ? 'is-park-active' : ''}`}
        onClick={onTogglePark}
      >
        <polygon
          points={isoPts(parkCorners)}
          fill={activePark ? '#c6dcc6' : '#d2e0cf'}
          stroke="#b3c7b1"
          strokeWidth="1.2"
        />
        <polygon points={isoPts(pondCorners)} fill="#b7cdd4" stroke="#9ab5be" strokeWidth="1" />
      </g>

      {/* Stylized Swaying Trees */}
      {CITY_TREES.map((tree, idx) => {
        const [x, y] = iso(tree.gx, tree.gy, 0)
        const s = tree.scale
        return (
          <g
            key={tree.id}
            transform={`translate(${x}, ${y}) scale(${s})`}
            className="city-tree-wrap"
            style={{ animationDelay: `${idx * 0.45}s` }}
          >
            <ellipse cx="0" cy="2" rx="11" ry="5.5" fill="#9fb09e" opacity="0.28" />
            <line x1="0" y1="0" x2="0" y2="-11" stroke="#7d6856" strokeWidth="2.4" strokeLinecap="round" />
            <g className="city-tree-canopy">
              <circle cx="0" cy="-16" r="10.5" fill="#8fb092" />
              <circle cx="-4" cy="-13" r="7.5" fill="#7da081" />
              <circle cx="4.5" cy="-13.5" r="7" fill="#9fc0a1" />
            </g>
          </g>
        )
      })}
    </g>
  )
}
