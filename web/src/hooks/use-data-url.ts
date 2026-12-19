import { useEffect, useState } from 'react'

export function useDataUrl(blob: Blob | undefined): string | undefined {
  const [state, setState] = useState<{ source: Blob; url: string }>()

  useEffect(() => {
    if (!blob) return
    let cancelled = false
    const reader = new FileReader()
    reader.onload = () => {
      if (!cancelled && typeof reader.result === 'string') {
        setState({ source: blob, url: reader.result })
      }
    }
    reader.readAsDataURL(blob)
    return () => {
      cancelled = true
      reader.abort()
    }
  }, [blob])

  return blob && state?.source === blob ? state.url : undefined
}
