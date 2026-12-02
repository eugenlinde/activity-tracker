import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  demoTokenStore,
  http,
  onDemoUnauthorized,
  onUnauthorized,
  roleStore,
  tokenStore,
} from './client'

function stubEnvironment(pathname: string, status: number) {
  const storage = new Map<string, string>()
  storage.set('token', 'owner-token')
  storage.set('role', 'VIEWER')
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
    removeItem: (key: string) => storage.delete(key),
  })
  vi.stubGlobal('window', { location: { pathname } })
  const fetchMock = vi.fn(async () => new Response(status === 200 ? '{}' : '', { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function sentAuthorization(fetchMock: ReturnType<typeof vi.fn>): string | null {
  const init = fetchMock.mock.calls[0][1] as RequestInit
  return new Headers(init.headers).get('Authorization')
}

describe('api client token choice', () => {
  beforeEach(() => {
    demoTokenStore.set('demo-token')
  })

  afterEach(() => {
    demoTokenStore.clear()
    vi.unstubAllGlobals()
  })

  it('sends only the demo token on a demo path', async () => {
    const fetchMock = stubEnvironment('/demo/activities', 200)
    await http.get('/api/activities')
    expect(sentAuthorization(fetchMock)).toBe('Bearer demo-token')
  })

  it('sends no token on a demo path when there is no demo token', async () => {
    demoTokenStore.clear()
    const fetchMock = stubEnvironment('/demo', 200)
    await http.get('/api/activities')
    expect(sentAuthorization(fetchMock)).toBeNull()
  })

  it('sends only the owner token on an owner path', async () => {
    const fetchMock = stubEnvironment('/activities', 200)
    await http.get('/api/activities')
    expect(sentAuthorization(fetchMock)).toBe('Bearer owner-token')
  })

  it('clears only the demo token and notifies demo listeners on a demo 401', async () => {
    stubEnvironment('/demo/aerobic', 401)
    const demoListener = vi.fn()
    const ownerListener = vi.fn()
    const offDemo = onDemoUnauthorized(demoListener)
    const offOwner = onUnauthorized(ownerListener)
    await expect(http.get('/api/activities')).rejects.toMatchObject({ status: 401 })
    offDemo()
    offOwner()
    expect(demoTokenStore.get()).toBeNull()
    expect(tokenStore.get()).toBe('owner-token')
    expect(roleStore.get()).toBe('VIEWER')
    expect(demoListener).toHaveBeenCalledTimes(1)
    expect(ownerListener).not.toHaveBeenCalled()
  })

  it('clears only the owner token and notifies owner listeners on an owner 401', async () => {
    stubEnvironment('/activities', 401)
    const demoListener = vi.fn()
    const ownerListener = vi.fn()
    const offDemo = onDemoUnauthorized(demoListener)
    const offOwner = onUnauthorized(ownerListener)
    await expect(http.get('/api/activities')).rejects.toMatchObject({ status: 401 })
    offDemo()
    offOwner()
    expect(tokenStore.get()).toBeNull()
    expect(roleStore.get()).toBeNull()
    expect(demoTokenStore.get()).toBe('demo-token')
    expect(ownerListener).toHaveBeenCalledTimes(1)
    expect(demoListener).not.toHaveBeenCalled()
  })
})
