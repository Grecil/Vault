import { kindOf, kinds } from '../format'

/** A square in the texture of the file's kind. */
export function FileMark({ mimeType, className }: { mimeType: string; className: string }) {
  return <div aria-hidden className={`shrink-0 ${kinds[kindOf(mimeType)].texture} ${className}`} />
}
