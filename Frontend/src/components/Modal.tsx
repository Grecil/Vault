import { Dialog } from '@base-ui/react/dialog'
import { X } from 'lucide-react'
import type { ReactNode } from 'react'

interface Props {
  title: string
  wide?: boolean
  onClose: () => void
  children: ReactNode
}

export function Modal({ title, wide, onClose, children }: Props) {
  return (
    <Dialog.Root open onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 bg-[#000]/50 transition-opacity duration-120 data-starting-style:opacity-0" />
        <Dialog.Popup
          className={`fixed top-1/2 left-1/2 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] -translate-1/2 flex-col gap-5 overflow-y-auto rounded-lg bg-page p-5 shadow-[0_16px_48px_#0004] transition-opacity duration-120 data-starting-style:opacity-0 ${wide ? 'max-w-4xl' : 'max-w-md'}`}
        >
          <div className="flex items-start gap-3">
            <Dialog.Title className="min-w-0 flex-1 py-2 text-title font-semibold wrap-anywhere">{title}</Dialog.Title>
            <Dialog.Close className="icon-button" aria-label="Close">
              <X size={18} />
            </Dialog.Close>
          </div>
          {children}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
