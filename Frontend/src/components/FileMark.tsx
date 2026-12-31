import { extensionOf, kindOf, kinds } from '../format'

/** A block in the color of the file's kind, with its extension. */
export function FileMark({ name, mimeType, className }: { name: string; mimeType: string; className: string }) {
  return (
    <span
      aria-hidden
      className={`flex shrink-0 items-center justify-center font-semibold text-on-kind ${kinds[kindOf(mimeType)].color} ${className}`}
    >
      {extensionOf(name)}
    </span>
  )
}
