import { API_BASE_URL } from '../config.js'

const WORKSPACE_KEY = 'workspaceId'

export function getActiveWorkspaceId() {
  return localStorage.getItem(WORKSPACE_KEY)
}

export function setActiveWorkspaceId(id) {
  if (id) localStorage.setItem(WORKSPACE_KEY, id)
  else localStorage.removeItem(WORKSPACE_KEY)
}

// signOut forgets the session on this browser and returns to the login screen
export function signOut() {
  localStorage.removeItem('token')
  setActiveWorkspaceId(null)
  window.location.href = '/'
}

// Fired on window when the active workspace is no longer accessible (removed, or deleted by its owner)
export const WORKSPACE_ACCESS_LOST = 'workspace-access-lost'

// apiRequest sends an authenticated request with the active workspace attached.
// Returns the parsed JSON body; throws an Error with the server's message on failure.
export async function apiRequest(path, { method = 'GET', body } = {}) {
  const headers = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${localStorage.getItem('token')}`,
  }
  const workspaceId = getActiveWorkspaceId()
  if (workspaceId) headers['X-Workspace-ID'] = workspaceId

  const response = await fetch(`${API_BASE_URL}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })

  // Expired/invalid session: drop the token and go back to the login screen
  if (response.status === 401) {
    signOut()
    return null
  }

  // Ignore late replies for a workspace the user has already switched away from
  if (response.status === 403 && workspaceId && workspaceId === getActiveWorkspaceId()) {
    window.dispatchEvent(new Event(WORKSPACE_ACCESS_LOST))
  }

  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new Error(data.error || `Request failed (${response.status})`)
  }
  return data
}
