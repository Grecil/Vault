import { useEffect, useState } from 'react'
import { api, messageOf, type StoredFile } from '../api'
import { kindOf } from '../format'
import { Modal } from './Modal'

export function PreviewDialog({ file, onDownload, onClose }: { file: StoredFile; onDownload: () => void; onClose: () => void }) {
  const [url, setUrl] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    api<{ url: string }>('GET', `/files/${file.id}/download?inline=true`, undefined, controller.signal).then(
      (result) => setUrl(result.url),
      (error) => !controller.signal.aborted && setError(messageOf(error)),
    )
    return () => controller.abort()
  }, [file.id])

  const kind = kindOf(file.mime_type)
  const onError = () => setError('Unable to show this file. Download it instead.')
  return (
    <Modal title={file.name} wide onClose={onClose}>
      <div className="flex min-h-[50dvh] items-center justify-center">
        {error ? (
          <p role="alert" className="text-danger">{error}</p>
        ) : !url ? null : kind === 'image' ? (
          <img src={url} alt={file.name} onError={onError} className="max-h-[70dvh] max-w-full object-contain outline -outline-offset-1 outline-[light-dark(#0000001a,#ffffff1a)]" />
        ) : kind === 'video' ? (
          <video src={url} controls onError={onError} className="max-h-[70dvh] max-w-full" />
        ) : kind === 'audio' ? (
          <audio src={url} controls onError={onError} className="w-full" />
        ) : (
          <iframe src={url} title={file.name} className="h-[70dvh] w-full bg-[#fff] scheme-light" />
        )}
      </div>
      <button className="button self-end" onClick={onDownload}>
        Download
      </button>
    </Modal>
  )
}
