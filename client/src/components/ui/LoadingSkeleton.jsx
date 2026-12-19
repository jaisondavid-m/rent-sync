function LoadingSkeleton({ variant = 'table', count = 4 }) {
  if (variant === 'cards') {
    return (
      <div aria-busy="true" aria-label="Loading content" className="stats-grid">
        {Array.from({ length: count }).map((_, idx) => (
          <div className="stat-card" key={idx}>
            <div className="skeleton skeleton-line" style={{ width: '45%', height: 12 }} />
            <div className="skeleton skeleton-line" style={{ width: '65%', height: 26, marginTop: 10 }} />
            <div className="skeleton skeleton-line" style={{ width: '55%', height: 12, marginTop: 8 }} />
          </div>
        ))}
      </div>
    )
  }

  return (
    <div aria-busy="true" aria-label="Loading content" className="page-stack" style={{ gap: 10 }}>
      {Array.from({ length: count }).map((_, idx) => (
        <div className="skeleton skeleton-row" key={idx} />
      ))}
    </div>
  )
}

export default LoadingSkeleton
