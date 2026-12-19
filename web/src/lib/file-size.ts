export function formatFileSize(bytes: number): string {
  const kb = bytes / 1024
  if (kb < 1) return `${bytes} B`
  const mb = kb / 1024
  if (mb < 1) return `${Math.round(kb)} KB`
  return `${mb.toFixed(1).replace('.', ',')} MB`
}
