import { minutesOfDay, timeFromMinutes } from '@/lib/datetime'

// The time grid the browser works on. Operating hours, durations and the booking horizon are not here:
// they come from the room type policy (BR-20) and the room's own hours (BR-29), which the API returns
// and the forms read. openTime and closeTime are only the starting window of the room-agnostic search
// on the schedule page until the policies load (see searchWindow); the API decides what a room accepts.
export const bookingRules = {
  /** Fixed by BR-01, not configurable. */
  slotMinutes: 30,
  openTime: '07:00',
  closeTime: '21:00',
} as const

/** Every slot boundary inside operating hours: 07:00, 07:30, ..., 21:00. */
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
