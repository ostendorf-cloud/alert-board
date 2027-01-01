// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import { automationReady, routeChange, routesToSave } from '../app/utils/automation'

it('preserves blocked routes until explicitly changed', () => {
  const blocked = { source_id: 'a', target_id: 'old', blocked: true }
  const routes = routeChange([blocked], 'b', 'other')
  expect(routes[0]).toEqual(blocked)
  expect(routeChange(routes, 'a', '')).toEqual([routes[1]])
  expect(routeChange(routes, 'a', 'new')[1]).toEqual({ source_id: 'a', target_id: 'new' })
})

it('switches off with blocked routes but does not switch on', () => {
  const blocked = { source_id: 'a', target_id: 'old', blocked: true }
  const active = { source_id: 'b', target_id: 'new', blocked: false }
  const draft = {
    enabled: false,
    state: 'new' as const,
    daily_limit: 5,
    default_target_id: 'new',
    overrides: [blocked],
  }
  expect(automationReady(draft)).toBe(true)
  expect(automationReady({ ...draft, enabled: true })).toBe(false)
  expect(automationReady({ ...draft, enabled: true, overrides: [active] })).toBe(true)
  expect(automationReady({ ...draft, enabled: true, overrides: [], default_target_id: undefined })).toBe(
    false,
  )
  expect(routesToSave([blocked, active])).toEqual([blocked, { source_id: 'b', target_id: 'new' }])
})
