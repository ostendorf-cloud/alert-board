// SPDX-License-Identifier: Elastic-2.0

/** The durations the form offers, in seconds. `custom` is a date and time of the person's own. */
export const silenceDurations = { '1h': 3600, '4h': 14_400, '1d': 86_400, '7d': 604_800 } as const

export type SilenceChoice = keyof typeof silenceDurations | 'custom'

/** How far ahead the API lets a silence end. */
const longest = 30 * 86_400_000

export type SilenceEnd = { until: string } | { error: string }

/**
 * The time for the API of a choice of the form, or the key of the message of what is wrong. `own` is
 * the value of a `datetime-local` field, which is in the time of the browser.
 */
export function silenceEnd(choice: SilenceChoice, own: string, now: number): SilenceEnd {
  if (choice !== 'custom') return { until: new Date(now + silenceDurations[choice] * 1000).toISOString() }
  const time = Date.parse(own)
  if (Number.isNaN(time)) return { error: 'form.required' }
  if (time <= now) return { error: 'alert.silence.past' }
  if (time - now > longest) return { error: 'alert.silence.tooFar' }
  return { until: new Date(time).toISOString() }
}
