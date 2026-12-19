import { formatDateShort, formatTimeRange } from '@/lib/datetime'

export function dayShort(value: string): string {
  return formatDateShort(value).replace(/ \d{4}$/, '')
}

export function whenShort(start: string, end: string): string {
  return `${dayShort(start)} · ${formatTimeRange(start, end)}`
}
