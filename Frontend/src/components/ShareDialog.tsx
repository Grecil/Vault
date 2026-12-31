import { useState, type FormEvent } from 'react'
import { toast } from 'sonner'
import { api, messageOf, type Share, type StoredFile } from '../api'
import { Modal } from './Modal'

interface Props {
  file: StoredFile
  onChange: () => void
  onClose: () => void
}

const day = 24 * 60 * 60 * 1000

/** The value a date input needs, in local time. */
function dateValue(time: number | string) {
  const date = new Date(time)
  return [date.getFullYear(), date.getMonth() + 1, date.getDate()].map((n) => String(n).padStart(2, '0')).join('-')
}

export function ShareDialog({ file, onChange, onClose }: Props) {
  const [share, setShare] = useState(file.share)
  const [password, setPassword] = useState<string>() // undefined keeps the current one
  const [expires, setExpires] = useState(share?.expires_at ? dateValue(share.expires_at) : '')
  const [limit, setLimit] = useState(share?.max_downloads?.toString() ?? '')
  const [tomorrow] = useState(() => dateValue(Date.now() + day))
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const link = share && `${location.origin}/s/${share.id}`

  async function run(action: () => Promise<void>) {
    setBusy(true)
    setError('')
    try {
      await action()
      onChange()
    } catch (error) {
      setError(messageOf(error))
    }
    setBusy(false)
  }

  function save(event: FormEvent) {
    event.preventDefault()
    run(async () => {
      const saved = await api<Share>('PUT', `/files/${file.id}/share`, {
        password,
        expires_at: expires ? new Date(`${expires}T23:59:59`) : null,
        max_downloads: limit ? Number(limit) : null,
      })
      if (share) toast('Link settings saved')
      setShare(saved)
      setPassword(undefined)
    })
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(link!)
      toast('Link copied')
    } catch {
      setError('Unable to copy. Select the link and copy it yourself.')
    }
  }

  return (
    <Modal title={`Share ${file.name}`} onClose={onClose}>
      {link && (
        <div className="flex gap-3">
          <input className="field flex-1" readOnly value={link} aria-label="Link" onFocus={(e) => e.target.select()} />
          <button className="button-primary" onClick={copy}>
            Copy
          </button>
        </div>
      )}
      <form onSubmit={save} className="flex flex-col gap-4">
        <div className="flex items-end gap-3">
          <label className="flex min-w-0 flex-1 flex-col gap-1.5 font-semibold">
            Password
            <input
              className="field font-normal"
              type="password"
              autoComplete="new-password"
              maxLength={72}
              value={password ?? ''}
              placeholder={share?.has_password && password === undefined ? 'Unchanged' : 'None'}
              onChange={(e) => setPassword(e.target.value || (share?.has_password ? undefined : ''))}
            />
          </label>
          {share?.has_password && password === undefined && (
            <button type="button" className="button" aria-label="Remove password" onClick={() => setPassword('')}>
              Remove
            </button>
          )}
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="flex min-w-0 flex-col gap-1.5 font-semibold">
            Expires
            <input className="field font-normal" type="date" min={tomorrow} value={expires} onChange={(e) => setExpires(e.target.value)} />
          </label>
          <label className="flex min-w-0 flex-col gap-1.5 font-semibold">
            Download limit
            <input
              className="field font-normal"
              type="number"
              min={1}
              max={1_000_000}
              value={limit}
              placeholder="None"
              onChange={(e) => setLimit(e.target.value)}
            />
          </label>
        </div>
        <p role="alert" className="text-danger empty:hidden">
          {error}
        </p>
        <div className="flex flex-wrap items-center justify-end gap-3">
          {share && (
            <>
              <span className="me-auto text-meta text-muted tabular-nums">Downloads: {share.downloads}</span>
              <button
                type="button"
                className="button"
                disabled={busy}
                onClick={() =>
                  run(async () => {
                    await api('DELETE', `/files/${file.id}/share`)
                    toast('Link removed')
                    onClose()
                  })
                }
              >
                Remove link
              </button>
            </>
          )}
          <button className={share ? 'button' : 'button-primary'} disabled={busy}>
            {share ? 'Save' : 'Create link'}
          </button>
        </div>
      </form>
    </Modal>
  )
}
