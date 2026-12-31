import { useCallback, useEffect, useRef, useState } from 'react'
import { api, ApiError, messageOf, type StoredFile } from './api'
import { formatSize } from './format'

const parallel = 3

export interface Upload {
  key: string
  file: File
  folder: string
  state: 'waiting' | 'uploading' | 'done' | 'failed'
  progress: number
  error?: string
}

interface Ticket {
  id: string
  file?: StoredFile
  url: string
  headers: Record<string, string>
}

async function sha256(file: File): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', await file.arrayBuffer())
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('')
}

// fetch cannot report upload progress.
function put(ticket: Ticket, file: File, signal: AbortSignal, onProgress: (share: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const failed = () => reject(new ApiError('TRANSFER', 'Upload interrupted. Check your connection and try again.'))
    const request = new XMLHttpRequest()
    request.open('PUT', ticket.url)
    for (const [name, value] of Object.entries(ticket.headers)) request.setRequestHeader(name, value)
    request.upload.onprogress = (event) => onProgress(event.loaded / event.total)
    request.onload = () => (request.status === 200 ? resolve() : failed())
    request.onerror = failed
    request.onabort = failed
    signal.addEventListener('abort', () => request.abort())
    request.send(file)
  })
}

async function send({ file, folder }: Upload, signal: AbortSignal, onProgress: (share: number) => void) {
  const hash = await sha256(file)
  const ticket = await api<Ticket>('POST', '/uploads', { name: file.name, folder, size: file.size, mime_type: file.type, hash }, signal)
  if (ticket.file) return // the same content is already in the account
  const finish = () => api('POST', `/uploads/${ticket.id}/complete`)
  try {
    await put(ticket, file, signal, onProgress)
    // Finishing twice is safe, so a lost answer is no reason to upload everything again.
    await finish().catch((error) => (error instanceof ApiError && error.code === 'NETWORK' ? finish() : Promise.reject(error)))
  } catch (error) {
    api('DELETE', `/uploads/${ticket.id}`).catch(() => {}) // otherwise it expires by itself
    throw error
  }
}

export function useUploads(maxSize: number) {
  const [uploads, setUploads] = useState<Upload[]>([])
  const controllers = useRef(new Map<string, AbortController>())

  const update = useCallback((key: string, change: Partial<Upload>) => {
    setUploads((all) => all.map((upload) => (upload.key === key ? { ...upload, ...change } : upload)))
  }, [])

  // Starts waiting uploads whenever there is room.
  useEffect(() => {
    const room = parallel - controllers.current.size
    for (const upload of uploads.filter((u) => u.state === 'waiting' && !controllers.current.has(u.key)).slice(0, Math.max(room, 0))) {
      const controller = new AbortController()
      controllers.current.set(upload.key, controller)
      const settle = (change: Partial<Upload>) => {
        controllers.current.delete(upload.key)
        update(upload.key, change)
      }
      send(upload, controller.signal, (progress) => update(upload.key, { state: 'uploading', progress })).then(
        () => settle({ state: 'done', progress: 1 }),
        (error) => settle({ state: 'failed', error: messageOf(error) }),
      )
    }
  }, [uploads, update])

  const active = uploads.some((u) => u.state === 'waiting' || u.state === 'uploading')
  useEffect(() => {
    if (!active) return
    const warn = (event: BeforeUnloadEvent) => event.preventDefault()
    addEventListener('beforeunload', warn)
    return () => removeEventListener('beforeunload', warn)
  }, [active])

  return {
    uploads,
    active,
    add: (files: File[], folder: string) =>
      setUploads((all) => [
        ...all.filter((u) => u.state !== 'done'),
        ...files.map((file): Upload => {
          const upload = { key: crypto.randomUUID(), file, folder, progress: 0 }
          return file.size > maxSize
            ? { ...upload, state: 'failed', error: `Larger than ${formatSize(maxSize)}` }
            : { ...upload, state: 'waiting' }
        }),
      ]),
    retry: (key: string) => update(key, { state: 'waiting', progress: 0, error: undefined }),
    remove: (key: string) => {
      controllers.current.get(key)?.abort()
      setUploads((all) => all.filter((u) => u.key !== key))
    },
    clear: () => setUploads((all) => all.filter((u) => u.state === 'waiting' || u.state === 'uploading')),
  }
}
