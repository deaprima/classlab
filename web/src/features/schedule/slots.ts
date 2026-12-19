import { type TimelineItem } from '@/lib/api-types'
import { minutesOfDay, timeFromMinutes, toApiDateTime } from '@/lib/datetime'

type SlotState = 'free' | 'used' | 'past'

export type DaySlot = {
  time: string
  state: SlotState
  item?: TimelineItem
}

type Hours = { open: string; close: string }

export function buildDaySlots(input: {
  date: string
  hours: Hours
  items: readonly TimelineItem[]
  now: Date
  slotMinutes?: number
}): DaySlot[] {
  const step = input.slotMinutes ?? 30
  const open = minutesOfDay(input.hours.open)
  const close = minutesOfDay(input.hours.close)
  const slots: DaySlot[] = []

  for (let m = open; m + step <= close; m += step) {
    const time = timeFromMinutes(m)
    const start = Date.parse(toApiDateTime(input.date, time))
    const end = start + step * 60_000
    const item = input.items.find(
      (i) => Date.parse(i.start_at) < end && Date.parse(i.end_at) > start
    )
    slots.push({
      time,
      state: item ? 'used' : start < input.now.getTime() ? 'past' : 'free',
      ...(item && { item }),
    })
  }
  return slots
}

export function pickSlot(
  slots: readonly DaySlot[],
  range: { start: string; end: string } | null,
  clicked: string,
  slotMinutes = 30
): { start: string; end: string } | null {
  const target = slots.find((s) => s.time === clicked)
  if (!target || target.state !== 'free') return range

  const fresh = {
    start: clicked,
    end: timeFromMinutes(minutesOfDay(clicked) + slotMinutes),
  }
  if (!range || minutesOfDay(clicked) < minutesOfDay(range.start)) return fresh
  if (minutesOfDay(clicked) < minutesOfDay(range.end)) return fresh

  const between = slots.filter(
    (s) =>
      minutesOfDay(s.time) >= minutesOfDay(range.start) &&
      minutesOfDay(s.time) <= minutesOfDay(clicked)
  )
  if (between.some((s) => s.state !== 'free')) return fresh
  return {
    start: range.start,
    end: timeFromMinutes(minutesOfDay(clicked) + slotMinutes),
  }
}

export function inRange(
  time: string,
  range: { start: string; end: string } | null
): boolean {
  if (!range) return false
  const m = minutesOfDay(time)
  return m >= minutesOfDay(range.start) && m < minutesOfDay(range.end)
}

export function selectSlot(
  slots: readonly DaySlot[],
  current: { start: string; end: string } | null,
  clicked: string,
  slotMinutes = 30
): { start: string; end: string } | null {
  if (
    current &&
    current.start === clicked &&
    minutesOfDay(current.end) - minutesOfDay(current.start) === slotMinutes
  ) {
    return null
  }
  return pickSlot(slots, current, clicked, slotMinutes)
}
