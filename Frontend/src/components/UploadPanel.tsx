import { RotateCw, X } from 'lucide-react'
import type { useUploads } from '../useUploads'

export function UploadPanel({ uploads, active, retry, remove, clear }: ReturnType<typeof useUploads>) {
  const failed = uploads.filter((u) => u.state === 'failed').length
  const done = uploads.filter((u) => u.state === 'done').length
  const pending = uploads.filter((u) => u.state !== 'done')
  const title = active
    ? `Uploading ${done + failed + 1} of ${uploads.length}`
    : failed
      ? `${failed} failed`
      : `${done} uploaded`

  return (
    <>
      <p role="status" className="sr-only">
        {uploads.length > 0 && !active ? title : ''}
      </p>
      {pending.length > 0 && (
        <section
          id="uploads"
          aria-label="Uploads"
          className="fixed inset-x-4 bottom-4 z-10 flex max-h-80 flex-col rounded-lg border border-transparent bg-page shadow-overlay sm:start-auto sm:end-6 sm:bottom-6 sm:w-96"
        >
          <div className="flex items-center justify-between py-2 ps-4 pe-2">
            <h2 className="font-semibold tabular-nums">{title}</h2>
            {!active && (
              <button className="icon-button" aria-label="Close uploads" onClick={clear}>
                <X size={18} />
              </button>
            )}
          </div>
          <ul className="overflow-y-auto overscroll-contain ps-4 pe-2 pb-3">
            {pending.map((upload) => (
              <li key={upload.key} className="flex min-h-12 items-center gap-2">
                <div className="min-w-0 flex-1">
                  <div className="truncate" title={upload.file.name}>
                    {upload.file.name}
                  </div>
                  {upload.error ? (
                    <div className="text-meta text-danger">{upload.error}</div>
                  ) : (
                    <progress
                      aria-label={upload.file.name}
                      value={upload.progress}
                      className="block h-1 w-full appearance-none overflow-hidden rounded-sm bg-line/40 [&::-moz-progress-bar]:bg-ink [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:bg-ink"
                    />
                  )}
                </div>
                {upload.state === 'failed' && (
                  <button className="icon-button" aria-label={`Retry ${upload.file.name}`} onClick={() => retry(upload.key)}>
                    <RotateCw size={18} />
                  </button>
                )}
                <button
                  className="icon-button"
                  aria-label={`${upload.state === 'failed' ? 'Dismiss' : 'Cancel'} ${upload.file.name}`}
                  onClick={() => remove(upload.key)}
                >
                  <X size={18} />
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  )
}
