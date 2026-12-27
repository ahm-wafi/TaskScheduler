import { apiRequest } from './client.js'

// EventsApiCall talks to /events for the active workspace.
// Returns the response body, or null if the request failed (callers already handle null).
export async function EventsApiCall(data, method) {
  let path = '/events'
  if (method === 'DELETE' || method === 'PUT') {
    path += `/${data.id}`
  }
  if (method === 'GET') {
    path += `?event_type=${encodeURIComponent(data.event_type)}`
  }
  const body = method === 'POST' || method === 'PUT' ? data : undefined

  try {
    return await apiRequest(path, { method, body })
  } catch (error) {
    console.error(`Events ${method} failed:`, error.message)
    return { error: error.message }
  }
}
