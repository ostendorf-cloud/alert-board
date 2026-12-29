// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import { splitDuration, toSeconds } from '../app/utils/duration'
import { safeLink } from '../app/utils/safe-link'
import { guardTarget } from '../app/utils/session-guard'
import { alertmanagerConfig, curlExample, uptimeKumaHeaders, watchdogConfig } from '../app/utils/snippets'

describe('snippets', () => {
  it('writes the receiver of Alertmanager with address and token', () => {
    const text = alertmanagerConfig('https://api.example.com/v1/intake/alertmanager', 'abs_1')
    expect(text).toContain('- url: "https://api.example.com/v1/intake/alertmanager"')
    expect(text).toContain('send_resolved: true')
    expect(text).toContain('credentials: "abs_1"')
  })

  it('writes the header of Uptime Kuma as JSON', () => {
    expect(JSON.parse(uptimeKumaHeaders('abs_1'))).toEqual({ Authorization: 'Bearer abs_1' })
  })

  it('writes the ping address', () => {
    expect(watchdogConfig('https://api.example.com/v1/pings/abp_1')).toContain('/v1/pings/abp_1"')
  })

  it.each([
    ['read', 'alerts?state=open'],
    ['judge', 'alerts?state=open'],
    ['manage', 'sources'],
  ] as const)('writes a curl call that the access %s allows', (scope, path) => {
    expect(curlExample('https://api.example.com', 'org', 'abr_1', scope)).toBe(
      `curl -H "Authorization: Bearer abr_1" \\\n  "https://api.example.com/v1/organizations/org/${path}"`,
    )
  })
})

describe('durations', () => {
  it('uses the largest whole unit', () => {
    expect(splitDuration(7200)).toEqual({ value: 2, unit: 'hours' })
    expect(splitDuration(90)).toEqual({ value: 90, unit: 'seconds' })
    expect(splitDuration(0)).toEqual({ value: 0, unit: 'seconds' })
  })

  it('reads whole numbers only', () => {
    expect(toSeconds(' 5 ', 'minutes')).toBe(300)
    expect(toSeconds('1.5', 'hours')).toBeNull()
    expect(toSeconds('', 'days')).toBeNull()
  })
})

describe('safeLink', () => {
  it('allows web addresses only', () => {
    expect(safeLink('https://prometheus.example.com/graph')).toBe('https://prometheus.example.com/graph')
    expect(safeLink('javascript:alert(1)')).toBeNull()
    expect(safeLink('not a link')).toBeNull()
    expect(safeLink(undefined)).toBeNull()
  })
})

describe('guardTarget', () => {
  it('sends a person without a session to the sign-in page', () => {
    expect(guardTarget('/de-DE/sources', 'de-DE', false)).toBe('/de-DE/sign-in')
    expect(guardTarget('/de-DE/sign-in', 'de-DE', false)).toBeNull()
  })

  it('leads a signed-in person away from the sign-in page', () => {
    expect(guardTarget('/en-US/sign-in', 'en-US', true)).toBe('/en-US')
    expect(guardTarget('/en-US/sources', 'en-US', true)).toBeNull()
  })
})
