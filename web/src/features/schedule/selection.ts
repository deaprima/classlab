import { type OccurrenceValues } from '@/features/bookings/request/request-schema'

export type Ranges = Record<string, { start: string; end: string }>

export function rangesToOccurrences(ranges: Ranges): OccurrenceValues[] {
  return Object.keys(ranges)
    .sort()
    .map((date) => ({
      date,
      start_time: ranges[date].start,
      end_time: ranges[date].end,
    }))
}

export function withRange(
  ranges: Ranges,
  date: string,
  next: { start: string; end: string } | null
): Ranges {
  const { [date]: _removed, ...rest } = ranges
  return next ? { ...rest, [date]: next } : rest
}
