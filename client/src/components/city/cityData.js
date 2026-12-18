// True 2:1 isometric projection helper (origin centered at 800, 480 in 1600x960 viewBox)
export function iso(gx, gy, gz = 0) {
  const x = 800 + (gx - gy) * 36
  const y = 460 + (gx + gy) * 18 - gz * 26
  return [Math.round(x * 10) / 10, Math.round(y * 10) / 10]
}

export function isoPts(points) {
  return points.map(([x, y]) => `${x},${y}`).join(' ')
}

export const CITY_BUILDINGS = [
  // Civic Landmark (top-left / far-west)
  {
    id: 'civic-tower',
    district: 'civic',
    gx: -12,
    gy: -6,
    w: 3.2,
    d: 3.0,
    h: 5.2,
    roofColor: '#e6e2d8',
    leftColor: '#d7d3c8',
    rightColor: '#c3bfb3',
    accent: '#487252',
    windows: [3, 5],
    rooftop: 'garden',
  },
  {
    id: 'office-north',
    district: 'civic',
    gx: -8,
    gy: -8,
    w: 2.8,
    d: 2.4,
    h: 3.8,
    roofColor: '#ebe8df',
    leftColor: '#dde2de',
    rightColor: '#c8d0ca',
    accent: '#688296',
    windows: [3, 4],
    rooftop: 'hvac',
  },
  // Residential Apartment Cluster (left-bottom margin)
  {
    id: 'apt-west-1',
    district: 'west-res',
    gx: -11,
    gy: 3,
    w: 3.0,
    d: 2.6,
    h: 3.4,
    roofColor: '#eae5db',
    leftColor: '#e0dad0',
    rightColor: '#ccc5b9',
    accent: '#b87b64',
    windows: [3, 3],
    rooftop: 'terrace',
  },
  {
    id: 'townhouse-west-2',
    district: 'west-res',
    gx: -7,
    gy: 7,
    w: 2.2,
    d: 2.0,
    h: 2.1,
    roofColor: '#c88c74',
    leftColor: '#ece8df',
    rightColor: '#d8d3c8',
    accent: '#368051',
    windows: [2, 2],
    rooftop: 'pitched',
  },
  // East / Right Residential & Mixed-Use Neighborhood (clearly visible on right margins)
  {
    id: 'apt-east-1',
    district: 'east-res',
    gx: 6,
    gy: -8,
    w: 3.2,
    d: 2.6,
    h: 4.4,
    roofColor: '#ebe7de',
    leftColor: '#dfe4df',
    rightColor: '#c8d0c9',
    accent: '#368051',
    windows: [3, 4],
    rooftop: 'garden',
  },
  {
    id: 'apt-east-2',
    district: 'east-res',
    gx: 10,
    gy: -4,
    w: 2.8,
    d: 2.6,
    h: 3.2,
    roofColor: '#eae5dc',
    leftColor: '#e2dcd2',
    rightColor: '#cec7bb',
    accent: '#b87b64',
    windows: [3, 3],
    rooftop: 'hvac',
  },
  {
    id: 'house-east-3',
    district: 'east-res',
    gx: 8,
    gy: 4,
    w: 2.4,
    d: 2.1,
    h: 2.2,
    roofColor: '#c48972',
    leftColor: '#eeeae2',
    rightColor: '#dad4c9',
    accent: '#487252',
    windows: [2, 2],
    rooftop: 'pitched',
  },
  {
    id: 'apt-south-east',
    district: 'east-res',
    gx: 4,
    gy: 9,
    w: 3.0,
    d: 2.4,
    h: 3.0,
    roofColor: '#e7e4dc',
    leftColor: '#dbe0dc',
    rightColor: '#c5ccc6',
    accent: '#688296',
    windows: [3, 3],
    rooftop: 'terrace',
  },
]

export const CITY_TREES = [
  { id: 't1', gx: -5.2, gy: -1.5, scale: 1.05 },
  { id: 't2', gx: -3.8, gy: 1.2, scale: 0.9 },
  { id: 't3', gx: -6.2, gy: 2.4, scale: 1.1 },
  { id: 't4', gx: 5.2, gy: -2.2, scale: 0.95 },
  { id: 't5', gx: 11.4, gy: 1.5, scale: 1.05 },
  { id: 't6', gx: 1.8, gy: 8.6, scale: 0.9 },
  { id: 't7', gx: -10.5, gy: -1.4, scale: 0.95 },
  { id: 't8', gx: 7.2, gy: -10.2, scale: 0.88 },
]

export const CAR_ROUTES = [
  { id: 'car-1', color: '#587488', from: [-14, -2.5], to: [14, -2.5], speed: 0.022, offset: 0.1 },
  { id: 'car-2', color: '#b87b64', from: [14, -1.7], to: [-14, -1.7], speed: 0.018, offset: 0.55 },
  { id: 'car-3', color: '#4d7758', from: [2.2, -14], to: [2.2, 14], speed: 0.02, offset: 0.3 },
  { id: 'car-4', color: '#7a847d', from: [-3.2, 14], to: [-3.2, -14], speed: 0.016, offset: 0.75 },
]
