export type Kind = 'image' | 'video' | 'audio' | 'document' | 'archive' | 'other'

const archive = /zip|compressed|x-tar|gzip|x-bzip|x-rar|x-7z/
const office = /pdf|msword|officedocument|opendocument|ms-excel|ms-powerpoint|rtf|epub|json|xml/

export function kindOf(mimeType: string): Kind {
  const group = mimeType.split('/')[0]
  if (group === 'image' || group === 'video' || group === 'audio') return group
  if (archive.test(mimeType)) return 'archive'
  if (group === 'text' || office.test(mimeType)) return 'document'
  return 'other'
}

export const kinds: Record<Kind, { label: string; texture: string }> = {
  image: { label: 'Images', texture: 'texture-solid' },
  video: { label: 'Videos', texture: 'texture-grid' },
  audio: { label: 'Audio', texture: 'texture-columns' },
  document: { label: 'Documents', texture: 'texture-lines' },
  archive: { label: 'Archives', texture: 'texture-checker' },
  other: { label: 'Other', texture: 'texture-dots' },
}

const units = ['B', 'KB', 'MB', 'GB', 'TB']

export function formatSize(bytes: number): string {
  const unit = bytes < 1 ? 0 : Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const digits = unit > 1 ? 1 : 0
  return `${new Intl.NumberFormat(undefined, { maximumFractionDigits: digits }).format(bytes / 1024 ** unit)} ${units[unit]}`
}

const date = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' })
export const formatDate = (iso: string | number) => date.format(new Date(iso))

/** Types the server lets browsers open. Everything else can only be downloaded. */
export const canPreview = (mimeType: string) =>
  /^(image\/(png|jpeg|gif|webp|avif)|application\/pdf|text\/plain|audio\/(mpeg|wav|ogg|mp4)|video\/(mp4|webm|ogg))$/.test(mimeType)
