import { apiRequest } from './client'
import type { Credentials, AuthResponse } from '../types/auth'

export function login(credentials: Credentials) {
  return apiRequest<AuthResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(credentials),
  })
}

export function register(credentials: Credentials) {
  return apiRequest<AuthResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(credentials),
  })
}