import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { useAuthStore } from '@/stores/auth-store'
import { type RefreshResponse } from './api-types'

export const API_BASE_URL: string =
  import.meta.env.VITE_API_BASE_URL || '/api/v1'

export const api = axios.create({
  baseURL: API_BASE_URL,
  withCredentials: true,
  timeout: 30_000,
})

// Separate instance without the 401 interceptor, so a failed refresh cannot
// trigger another refresh.
export const authClient = axios.create({
  baseURL: API_BASE_URL,
  withCredentials: true,
  timeout: 30_000,
})

// Refresh tokens rotate, so refreshes must never overlap: a Web Lock makes
// other tabs wait for the newest cookie.
const REFRESH_LOCK = 'classlab-auth-refresh'
let refreshInFlight: Promise<string> | null = null

export function refreshAccessToken(): Promise<string> {
  refreshInFlight ??= runExclusive(requestNewAccessToken).finally(() => {
    refreshInFlight = null
  })
  return refreshInFlight
}

// The server accepts a rotated cookie once more for a short grace, so one quick
// retry keeps the session.
const REFRESH_RETRY_DELAY_MS = 500

async function requestNewAccessToken(): Promise<string> {
  let data: RefreshResponse
  try {
    ;({ data } = await authClient.post<RefreshResponse>('/auth/refresh'))
  } catch (error) {
    if (!isConnectionError(error)) throw error
    await new Promise((resolve) => setTimeout(resolve, REFRESH_RETRY_DELAY_MS))
    ;({ data } = await authClient.post<RefreshResponse>('/auth/refresh'))
  }
  useAuthStore.getState().auth.setAccessToken(data.access_token)
  return data.access_token
}

function isConnectionError(error: unknown): boolean {
  return (
    error instanceof AxiosError &&
    !error.response &&
    error.code !== AxiosError.ERR_CANCELED
  )
}

function runExclusive<T>(fn: () => Promise<T>): Promise<T> {
  if (typeof navigator !== 'undefined' && navigator.locks) {
    return navigator.locks.request(REFRESH_LOCK, fn)
  }
  return fn()
}

let onSessionExpired: () => void = () => {}

export function setSessionExpiredHandler(handler: () => void) {
  onSessionExpired = handler
}

api.interceptors.request.use((config) => {
  const token = useAuthStore.getState().auth.accessToken
  if (token) config.headers.set('Authorization', `Bearer ${token}`)
  return config
})

type RetriableConfig = InternalAxiosRequestConfig & { _retried?: boolean }

api.interceptors.response.use(undefined, async (error: unknown) => {
  if (!(error instanceof AxiosError) || error.response?.status !== 401) {
    throw error
  }
  const config: RetriableConfig | undefined = error.config
  if (!config || config._retried || isCredentialEndpoint(config.url)) {
    throw error
  }
  config._retried = true

  try {
    await refreshAccessToken()
  } catch (refreshError) {
    if (
      refreshError instanceof AxiosError &&
      refreshError.response?.status === 401
    ) {
      onSessionExpired()
    }
    throw error
  }
  return api.request(config)
})

function isCredentialEndpoint(url: string | undefined): boolean {
  return url === '/auth/login' || url === '/auth/refresh'
}
