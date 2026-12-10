let csrfToken

export class AuthApiError extends Error {
  constructor(message, status) {
    super(message)
    this.name = 'AuthApiError'
    this.status = status
  }
}

async function readResponse(response) {
  const payload = await response.json().catch(() => ({}))

  if (!response.ok) {
    throw new AuthApiError(payload.error || 'Something went wrong. Please try again.', response.status)
  }
  return payload
}

export async function postAuth(path, payload) {
  const csrfResponse = await fetch('/api/v1/auth/csrf', { credentials: 'include' })
  const csrfPayload = await readResponse(csrfResponse)
  csrfToken = csrfPayload.csrfToken

  const response = await fetch(`/api/v1/auth/${path}`, {
    method: 'POST',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      'X-CSRF-Token': csrfToken,
    },
    body: JSON.stringify(payload),
  })
  const result = await readResponse(response)
  if (result.csrfToken) {
    csrfToken = result.csrfToken
  }
  return result
}

export async function getCurrentUser() {
  const response = await fetch('/api/v1/auth/me', { credentials: 'include' })
  const result = await readResponse(response)
  return result.user
}
