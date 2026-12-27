import { apiRequest } from './client.js'

export const getMe = () => apiRequest('/users')
export const updateMe = (first_name, last_name) => apiRequest('/users', { method: 'PUT', body: { first_name, last_name } })
export const changePassword = (current_password, new_password) =>
  apiRequest('/users/password', { method: 'PUT', body: { current_password, new_password } })
