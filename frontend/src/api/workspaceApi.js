import { apiRequest } from './client.js'

export const listWorkspaces = () => apiRequest('/workspaces?limit=100')
export const createWorkspace = (name) => apiRequest('/workspaces', { method: 'POST', body: { name } })
export const renameWorkspace = (id, name) => apiRequest(`/workspaces/${id}`, { method: 'PUT', body: { name } })
export const deleteWorkspace = (id) => apiRequest(`/workspaces/${id}`, { method: 'DELETE' })
export const leaveWorkspace = (id) => apiRequest(`/workspaces/${id}/leave`, { method: 'POST' })

export const listMembers = (id) => apiRequest(`/workspaces/${id}/members`)
export const removeMember = (id, userId) => apiRequest(`/workspaces/${id}/members/${userId}`, { method: 'DELETE' })

export const inviteMember = (id, email) => apiRequest(`/workspaces/${id}/invitations`, { method: 'POST', body: { email } })
export const listWorkspaceInvitations = (id) => apiRequest(`/workspaces/${id}/invitations`)
export const cancelInvitation = (id, invitationId) => apiRequest(`/workspaces/${id}/invitations/${invitationId}`, { method: 'DELETE' })

export const listMyInvitations = () => apiRequest('/invitations')
export const acceptInvitation = (invitationId) => apiRequest(`/invitations/${invitationId}/accept`, { method: 'POST' })
export const declineInvitation = (invitationId) => apiRequest(`/invitations/${invitationId}/decline`, { method: 'POST' })
