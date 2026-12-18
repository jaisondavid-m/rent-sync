export class ApiError extends Error {
  constructor(message, status) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

let cachedCsrfToken = null

async function readJsonResponse(response) {
  if (response.status === 204) {
    return null
  }
  const payload = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new ApiError(payload.error || 'Something went wrong. Please try again.', response.status)
  }
  return payload
}

async function ensureCsrfToken() {
  if (cachedCsrfToken) {
    return cachedCsrfToken
  }
  const response = await fetch('/api/v1/auth/csrf', { credentials: 'include' })
  const payload = await readJsonResponse(response)
  cachedCsrfToken = payload.csrfToken
  return cachedCsrfToken
}

export function setCachedCsrfToken(token) {
  cachedCsrfToken = token
}

export async function apiRequest(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase()
  const headers = { ...(options.headers || {}) }

  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    const token = await ensureCsrfToken()
    headers['X-CSRF-Token'] = token
    if (options.body !== undefined && !headers['Content-Type']) {
      headers['Content-Type'] = 'application/json'
    }
  }

  const response = await fetch(`/api/v1${path}`, {
    method,
    credentials: 'include',
    headers,
    body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
  })

  if (response.status === 403 && method !== 'GET') {
    // Refresh CSRF token once in case it rotated or expired
    cachedCsrfToken = null
  }

  const result = await readJsonResponse(response)
  if (result?.csrfToken) {
    cachedCsrfToken = result.csrfToken
  }
  return result
}

export const formatCurrencyCents = (cents) => {
  const amount = Number(cents || 0) / 100
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: 0,
  }).format(amount)
}
