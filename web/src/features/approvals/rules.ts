import { type Booking } from '@/lib/api-types'

const MINUTE = 60_000

export type QueueItem = {
  lead: Booking
  count: number
}

export function groupQueue(rows: readonly Booking[]): QueueItem[] {
  const items: QueueItem[] = []
  const byGroup = new Map<string, QueueItem>()
  for (const booking of rows) {
    const groupId = booking.group_id
    const existing = groupId ? byGroup.get(groupId) : undefined
    if (existing) {
      existing.count += 1
      continue
    }
    const item: QueueItem = { lead: booking, count: 1 }
    items.push(item)
    if (groupId) byGroup.set(groupId, item)
  }
  return items
}

export function expiryLabel(expiresAt: string, now: Date): string | null {
  const minutes = Math.floor((Date.parse(expiresAt) - now.getTime()) / MINUTE)
  if (minutes <= 0) return null
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  if (hours === 0) return `${rest} m`
  return rest === 0 ? `${hours} j` : `${hours} j ${rest} m`
}

export const MANUAL_REASON_LABELS: Record<
  NonNullable<Booking['manual_reason']>,
  string
> = {
  ROOM_POLICY: 'Kebijakan ruang',
  ORGANIZATION: 'Organisasi',
  VIOLATION_HISTORY: 'Riwayat buruk',
}

export function matchesQueue(
  booking: Booking,
  query: string | undefined
): boolean {
  const q = query?.trim().toLowerCase()
  if (!q) return true
  return [
    booking.room.code,
    booking.room.name,
    booking.requester.name,
    booking.requester.identifier,
    booking.purpose,
  ].some((v) => v.toLowerCase().includes(q))
}
