// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import { silenceDurations, silenceEnd, type SilenceChoice } from '../app/utils/silence'

const now = Date.parse('2026-01-01T10:00:00Z')
const day = 86_400_000

/** A time as the `datetime-local` field gives it: in the time of the machine, without a zone. */
function field(time: number): string {
  const local = new Date(time - new Date(time).getTimezoneOffset() * 60_000)
  return local.toISOString().slice(0, 16)
}

describe('the end of a silence', () => {
  it.each([
    ['1h', '2026-01-01T11:00:00.000Z'],
    ['4h', '2026-01-01T14:00:00.000Z'],
    ['1d', '2026-01-02T10:00:00.000Z'],
    ['7d', '2026-01-08T10:00:00.000Z'],
  ] as const)('lies %s ahead', (choice, until) => {
    expect(silenceEnd(choice, '', now)).toEqual({ until })
  })

  it('offers every duration', () => {
    expect(Object.keys(silenceDurations) as SilenceChoice[]).toEqual(['1h', '4h', '1d', '7d'])
  })

  it('takes a time of the person', () => {
    expect(silenceEnd('custom', field(now + 2 * day), now)).toEqual({ until: '2026-01-03T10:00:00.000Z' })
  })

  it.each([
    ['', 'form.required'],
    [field(now), 'alert.silence.past'],
    [field(now - day), 'alert.silence.past'],
    [field(now + 30 * day + 60_000), 'alert.silence.tooFar'],
  ])('refuses %j', (own, error) => {
    expect(silenceEnd('custom', own, now)).toEqual({ error })
  })
})
