import { minutesOfDay, timeFromMinutes } from '@/lib/datetime'

export const bookingRules = {
  slotMinutes: 30,
  openTime: '07:00',
  closeTime: '21:00',
} as const

export function slotTimes(
  open: string = bookingRules.openTime,
  close: string = bookingRules.closeTime,
  step: number = bookingRules.slotMinutes
): string[] {
  const out: string[] = []
  for (let m = minutesOfDay(open); m <= minutesOfDay(close); m += step) {
    out.push(timeFromMinutes(m))
  }
  return out
}
