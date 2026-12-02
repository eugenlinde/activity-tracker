import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { onUnauthorized, roleStore, tokenStore } from '../api/client'
import type { Role } from '../api/types'
import { roleFrom } from '../lib/roles'

interface AuthState {
  token: string | null
  userId: number | null
  role: Role
  login: (token: string, role: Role) => void
  logout: () => void
}

const AuthContext = createContext<AuthState | null>(null)

function subjectOf(token: string | null): number | null {
  if (!token) return null
  try {
    const payload = JSON.parse(atob(token.split('.')[1]))
    return Number(payload.sub)
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() => tokenStore.get())
  const [role, setRole] = useState<Role>(() => roleFrom(roleStore.get()))

  const login = useCallback((next: string, nextRole: Role) => {
    tokenStore.set(next)
    roleStore.set(nextRole)
    setToken(next)
    setRole(roleFrom(nextRole))
  }, [])

  const logout = useCallback(() => {
    tokenStore.clear()
    roleStore.clear()
    setToken(null)
    setRole('USER')
  }, [])

  useEffect(
    () =>
      onUnauthorized(() => {
        setToken(null)
        setRole('USER')
      }),
    [],
  )

  const value = useMemo(
    () => ({ token, userId: subjectOf(token), role, login, logout }),
    [token, role, login, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
