import { useState } from 'react'
import { Modal } from './Modal'

interface Props {
  title: string
  detail: string
  action: string
  onConfirm: () => Promise<void>
  onClose: () => void
}

export function ConfirmDialog({ title, detail, action, onConfirm, onClose }: Props) {
  const [busy, setBusy] = useState(false)
  return (
    <Modal title={title} onClose={onClose}>
      <p>{detail}</p>
      <div className="flex flex-wrap justify-end gap-3">
        <button className="button" onClick={onClose}>
          Cancel
        </button>
        <button
          className="button text-danger"
          disabled={busy}
          onClick={async () => {
            setBusy(true)
            await onConfirm()
            onClose()
          }}
        >
          {action}
        </button>
      </div>
    </Modal>
  )
}
