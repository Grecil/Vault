import { getToken } from '@clerk/react'
import { toast } from 'sonner'

export interface Share {
  id: string
  has_password: boolean
  expires_at: string | null
  max_downloads: number | null
  downloads: number
}

export interface StoredFile {
  id: string
  name: string
  folder: string
  size: number
  mime_type: string
  uploaded_at: string
  deleted_at: string | null
  share: Share | null
}

export interface Account {
  storage_used: number
  storage_saved: number
  storage_quota: number
  usage: Record<string, number>
  max_file_size: number
  folders: string[]
}

export interface PublicShare {
  name: string
  size: number
  mime_type: string
  has_password: boolean
}

export class ApiError extends Error {
  readonly code: string
  constructor(code: string, message: string) {
    super(message)
    this.code = code
  }
}

/** Calls the API. Waits and tries again when the server asks to slow down. */
export async function api<T = void>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  for (let attempt = 1; ; attempt++) {
    // Public share routes need no session, so visitors do not wait for the sign-in service.
    const token = path.startsWith('/shares/') ? null : await getToken()
    const response = await fetch(import.meta.env.VITE_API_URL + path, {
      method,
      signal,
      headers: { ...(token && { Authorization: `Bearer ${token}` }), ...(body !== undefined && { 'Content-Type': 'application/json' }) },
      body: JSON.stringify(body),
    }).catch((error: unknown) => {
      if (signal?.aborted) throw error
      throw new ApiError('NETWORK', 'Unable to reach the server. Check your connection and try again.')
    })
    if (response.status === 204) return undefined as T
    const result = await response.json().catch(() => ({}))
    if (response.ok) return result as T
    if (response.status !== 429 || attempt === 5) {
      throw new ApiError(result.code ?? 'UNKNOWN', result.error ?? 'Unable to complete the request. Try again.')
    }
    await new Promise((resolve) => setTimeout(resolve, attempt * 1000 + Math.random() * 500))
  }
}

export const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error))

/** Errors stay until dismissed, so nobody misses one. */
export const showError = (error: unknown) => toast.error(messageOf(error), { duration: Infinity, closeButton: true })
