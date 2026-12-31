import { useEffect, useState, type FormEvent } from 'react'
import { useParams } from 'react-router'
import { api, ApiError, messageOf, type PublicShare } from '../api'
import { FileMark } from '../components/FileMark'
import { formatSize } from '../format'
import { MessagePage } from './MessagePage'

export function SharePage() {
  const { id = '' } = useParams()
  const path = `/shares/${encodeURIComponent(id)}`
  const [share, setShare] = useState<PublicShare>()
  const [password, setPassword] = useState('')
  const [error, setError] = useState<{ code?: string; message: string }>()
  const [busy, setBusy] = useState(false)

  const fail = (error: unknown) => setError({ code: error instanceof ApiError ? error.code : undefined, message: messageOf(error) })
  useEffect(() => {
    api<PublicShare>('GET', path).then(setShare, fail)
  }, [path])

  async function download(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(undefined)
    try {
      location.assign((await api<{ url: string }>('POST', `${path}/download`, { password })).url)
    } catch (error) {
      fail(error)
    }
    setBusy(false)
  }

  if (error?.code === 'NOT_FOUND') return <MessagePage message="File not found" />
  if (error?.code === 'SHARE_ENDED') return <MessagePage message={error.message} />
  if (error && !share) return <MessagePage message={error.message} retry />
  if (!share) return null
  return (
    <main className="grid min-h-dvh grid-rows-[2fr_3fr] sm:grid-cols-2 sm:grid-rows-1">
      <title>{`${share.name} – Vault`}</title>
      <FileMark name={share.name} mimeType={share.mime_type} className="text-display" />
      <form onSubmit={download} className="flex min-w-0 flex-col justify-center gap-6 p-4 sm:p-12">
        <div>
          <h1 className="text-title font-semibold wrap-anywhere">{share.name}</h1>
          <p className="text-muted tabular-nums">{formatSize(share.size)}</p>
        </div>
        {share.has_password && (
          <label className="flex max-w-xs flex-col gap-1.5 font-medium">
            Password
            <input
              className="field font-normal"
              type="password"
              autoComplete="off"
              required
              value={password}
              aria-invalid={error?.code === 'WRONG_PASSWORD'}
              aria-describedby="error"
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
        )}
        <p id="error" role="alert" className="text-danger empty:hidden">
          {error?.message}
        </p>
        <button className="button-primary self-start" disabled={busy}>
          Download
        </button>
      </form>
    </main>
  )
}
