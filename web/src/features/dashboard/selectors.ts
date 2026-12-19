import { attendanceRules } from '@/config/attendance-rules'
import { type Booking } from '@/lib/api-types'
import { nameWords } from '@/lib/utils'

const MINUTE = 60_000

const startMs = (b: Booking) => new Date(b.start_at).getTime()

const ACTIVE: readonly Booking['status'][] = ['DISETUJUI', 'BERLANGSUNG']

export function countActive(bookings: readonly Booking[]): number {
  const keys = new Set(
    bookings
      .filter((b) => b.status === 'MENUNGGU' || ACTIVE.includes(b.status))
      .map((b) => b.group_id ?? b.id)
  )
  return keys.size
}

export function pickFeatured(
  bookings: readonly Booking[]
): Booking | undefined {
  const byStart = [...bookings].sort((a, b) => startMs(a) - startMs(b))
  return (
    byStart.find((b) => b.status === 'BERLANGSUNG') ??
    byStart.find((b) => b.status === 'DISETUJUI')
  )
}

export function pickUpcoming(
  bookings: readonly Booking[],
  featured: Booking | undefined,
  limit: number
): Booking[] {
  return bookings
    .filter((b) => ACTIVE.includes(b.status) && b.id !== featured?.id)
    .sort((a, b) => startMs(a) - startMs(b))
    .slice(0, limit)
}

export function pickSubmissions(
  bookings: readonly Booking[],
  limit: number
): Booking[] {
  const waiting = bookings
    .filter((b) => b.status === 'MENUNGGU')
    .sort(
      (a, b) =>
        new Date(a.expires_at ?? a.start_at).getTime() -
        new Date(b.expires_at ?? b.start_at).getTime()
    )
  const rejected = bookings
    .filter((b) => b.status === 'DITOLAK')
    .sort((a, b) => startMs(a) - startMs(b))
  return [...waiting, ...rejected].slice(0, limit)
}

type AttendanceStep = 'check-in' | 'check-out' | 'none'

type AttendanceState = {
  step: AttendanceStep
  canCheckIn: boolean
  canCheckOut: boolean
}

export function attendanceState(booking: Booking, now: Date): AttendanceState {
  if (booking.status === 'BERLANGSUNG') {
    return { step: 'check-out', canCheckIn: false, canCheckOut: true }
  }
  if (booking.status !== 'DISETUJUI') {
    return { step: 'none', canCheckIn: false, canCheckOut: false }
  }
  const opens = startMs(booking) - attendanceRules.checkInEarlyMinutes * MINUTE
  const closes = startMs(booking) + attendanceRules.checkInLateMinutes * MINUTE
  const t = now.getTime()
  return {
    step: 'check-in',
    canCheckIn: t >= opens && t <= closes,
    canCheckOut: false,
  }
}

export function startsInLabel(booking: Booking, now: Date): string | null {
  if (booking.status === 'BERLANGSUNG') return 'Sedang berlangsung'
  if (booking.status !== 'DISETUJUI') return null
  const minutes = Math.ceil((startMs(booking) - now.getTime()) / MINUTE)
  if (minutes <= 0) return 'Sudah dimulai'
  if (minutes < 60) return `Mulai dalam ${minutes} menit`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `Mulai dalam ${hours} jam`
  return `Mulai dalam ${Math.floor(hours / 24)} hari`
}

export function expiresInLabel(booking: Booking, now: Date): string | null {
  if (booking.status !== 'MENUNGGU' || !booking.expires_at) return null
  const minutes = Math.floor(
    (new Date(booking.expires_at).getTime() - now.getTime()) / MINUTE
  )
  if (minutes <= 0) return 'kedaluwarsa'
  if (minutes < 60) return `sisa ${minutes} mnt`
  return `sisa ${Math.floor(minutes / 60)} j`
}

export function greetingName(user: { name: string; role: string }): string {
  if (user.role === 'ORGANISASI') return user.name
  return nameWords(user.name)[0] ?? user.name
}
