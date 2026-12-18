import { bookingRules } from '@/config/booking-rules'
import {
  addDays,
  minutesOfDay,
  timeFromMinutes,
  toWibDate,
  toWibTime,
} from '@/lib/datetime'

type TimeRange = { date: string; start: string; end: string }

const DEFAULT_LENGTH_MINUTES = 120

/**
 * The range shown when the user has not picked one: the next slot boundary from now, two hours
 * long, inside operating hours. Late in the day it moves to tomorrow morning.
 */
export function defaultRange(now: Date = new Date()): TimeRange {
  const { slotMinutes, openTime, closeTime } = bookingRules
  const open = minutesOfDay(openTime)
  const close = minutesOfDay(closeTime)
  const nowMinutes = minutesOfDay(toWibTime(now))
  const rounded = Math.ceil(nowMinutes / slotMinutes) * slotMinutes

  let date = toWibDate(now)
  let start = Math.max(open, rounded)
  if (start + slotMinutes > close) {
    date = addDays(date, 1)
    start = open
  }
  const end = Math.min(start + DEFAULT_LENGTH_MINUTES, close)
  return { date, start: timeFromMinutes(start), end: timeFromMinutes(end) }
}

type Hours = { open_time: string; close_time: string }

/**
 * The hours the room-agnostic search offers: from the earliest opening to the latest closing among what it
 * is given (the room types on screen, the rooms listed, whose own hours may be longer, BR-29). Before
 * anything has loaded it is the default grid. The API still decides what each room accepts.
 */
export function searchWindow(hours: Hours[]): { open: string; close: string } {
  if (hours.length === 0) {
    return { open: bookingRules.openTime, close: bookingRules.closeTime }
  }
  let open = hours[0].open_time
  let close = hours[0].close_time
  for (const h of hours) {
    if (minutesOfDay(h.open_time) < minutesOfDay(open)) open = h.open_time
    if (minutesOfDay(h.close_time) > minutesOfDay(close)) close = h.close_time
  }
  return { open, close }
}

export function isValidRange(start: string, end: string): boolean {
  return minutesOfDay(end) > minutesOfDay(start)
}
