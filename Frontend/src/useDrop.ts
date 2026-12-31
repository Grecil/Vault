import { useEffect, useEffectEvent, useState } from 'react'
import { showError } from './api'

/** Accepts files dropped anywhere on the page. Returns whether files are being dragged over it. */
export function useDrop(onFiles: (files: File[]) => void) {
  const [dragging, setDragging] = useState(false)
  const receive = useEffectEvent(onFiles)

  useEffect(() => {
    const controller = new AbortController()
    const on = (type: 'dragover' | 'dragleave' | 'drop', handle: (event: DragEvent, transfer: DataTransfer) => void) =>
      window.addEventListener(
        type,
        (event) => {
          if (!event.dataTransfer?.types.includes('Files')) return
          event.preventDefault()
          handle(event, event.dataTransfer)
        },
        { signal: controller.signal },
      )

    on('dragover', () => setDragging(true))
    on('dragleave', (event) => event.relatedTarget === null && setDragging(false))
    on('drop', (_, transfer) => {
      setDragging(false)
      const entries = [...transfer.items].filter((item) => item.kind === 'file')
      const files = entries.filter((item) => !item.webkitGetAsEntry()?.isDirectory).flatMap((item) => item.getAsFile() ?? [])
      if (files.length < entries.length) showError('Unable to upload a folder. Drop the files inside it instead.')
      if (files.length > 0) receive(files)
    })
    return () => controller.abort()
  }, [])

  return dragging
}
