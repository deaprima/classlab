import { type Booking, type UserRole } from '@/lib/api-types'
import { ACCESS, hasRole } from '@/lib/rbac'

export function hasEnded(booking: Pick<Booking, 'end_at'>, now: number) {
  return Date.parse(booking.end_at) <= now
}

export function availableActions(
  booking: Pick<Booking, 'status' | 'requester_id' | 'end_at'>,
  user: { id: string; role: UserRole } | null,
  now: number
) {
  const isApprover = hasRole(user, ACCESS.approveBookings)
  const isOwner = !!user && booking.requester_id === user.id
  const pending = booking.status === 'MENUNGGU'
  return {
    approve: isApprover && pending && !hasEnded(booking, now),
    reject: isApprover && pending,
    cancelOwn: isOwner && pending,
    cancelApproved:
      isApprover && booking.status === 'DISETUJUI' && !hasEnded(booking, now),
  }
}
