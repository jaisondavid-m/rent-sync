import { CITY_TREES, iso, isoPts } from './cityData.js'

export function CityParks({ activePark, onTogglePark }) {
  const parkCorners = [iso(-6.8, -0.5), iso(-3.8, -0.5), iso(-3.8, 3.6), iso(-6.8, 3.6)]
  const pondCorners = [iso(-5.8, 0.8), iso(-4.4, 0.8), iso(-4.4, 2.2), iso(-5.8, 2.2)]
  const path1 = [iso(-6.8, 1.4), iso(-5.8, 1.4)]
  const path2 = [iso(-4.4, 1.4), iso(-3.8, 1.4)]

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
          fill={activePark ? '#c1dac1' : 'url(#parkLawn)'}
          stroke="#adc2ab"
          strokeWidth="1.2"
        />
        <line x1={path1[0][0]} y1={path1[0][1]} x2={path1[1][0]} y2={path1[1][1]} stroke="#dfdacf" strokeWidth="5" strokeLinecap="round" />
        <line x1={path2[0][0]} y1={path2[0][1]} x2={path2[1][0]} y2={path2[1][1]} stroke="#dfdacf" strokeWidth="5" strokeLinecap="round" />
        <polygon points={isoPts(pondCorners)} fill="url(#pondWater)" stroke="#92b0ba" strokeWidth="1.1" />
        <line
          x1={iso(-5.5, 1.2)[0]}
          y1={iso(-5.5, 1.2)[1]}
          x2={iso(-4.8, 1.2)[0]}
          y2={iso(-4.8, 1.2)[1]}
          stroke="#e8f3f6"
          strokeWidth="1.2"
          opacity="0.65"
        />
      </g>

      {/* Multi-layered Stylized Swaying Trees */}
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
            <ellipse cx="4" cy="3" rx="12" ry="6" fill="#8b9c8b" opacity="0.26" />
            <line x1="0" y1="0" x2="0" y2="-12" stroke="#6d5948" strokeWidth="2.6" strokeLinecap="round" />
            <g className="city-tree-canopy">
              <circle cx="2" cy="-14.5" r="9.5" fill="#6f9173" />
              <circle cx="-1" cy="-17" r="10" fill="#83a686" />
              <circle cx="-4" cy="-14" r="6.8" fill="#97b999" />
              <circle cx="3.5" cy="-18" r="5.5" fill="#a8c7a9" opacity="0.85" />
            </g>
          </g>
        )
      })}
    </g>
  )
}
