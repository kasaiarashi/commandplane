'use client'

export function setToken(token: string) {
  localStorage.setItem('cp_token', token)
}

export function getToken(): string | null {
  if (typeof window === 'undefined') return null
  return localStorage.getItem('cp_token')
}

export function clearToken() {
  localStorage.removeItem('cp_token')
}

export function isAuthenticated(): boolean {
  return !!getToken()
}
