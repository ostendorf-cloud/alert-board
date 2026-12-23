// SPDX-License-Identifier: Elastic-2.0

export const durationUnits = ['seconds', 'minutes', 'hours', 'days'] as const
export type DurationUnit = (typeof durationUnits)[number]

const size: Record<DurationUnit, number> = { seconds: 1, minutes: 60, hours: 3600, days: 86400 }

export interface Duration {
  value: number
  unit: DurationUnit
}

/** The largest unit that holds the seconds as a whole number. Zero is in seconds. */
export function splitDuration(seconds: number): Duration {
  const unit = [...durationUnits].reverse().find((u) => seconds >= size[u] && seconds % size[u] === 0)
  return unit ? { value: seconds / size[unit], unit } : { value: seconds, unit: 'seconds' }
}

/** The seconds of a form field, or null when the text is no whole number from 0 on. */
export function toSeconds(text: string, unit: DurationUnit): number | null {
  if (!/^\d+$/.test(text.trim())) return null
  return Number(text.trim()) * size[unit]
}
