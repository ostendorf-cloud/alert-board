// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import { routeChange } from '../app/utils/automation'

it('preserves blocked routes until explicitly changed', () => {
  const blocked = { source_id: 'a', target_id: 'old', blocked: true }
  const routes = routeChange([blocked], 'b', 'other')
  expect(routes[0]).toEqual(blocked)
  expect(routeChange(routes, 'a', '')).toEqual([routes[1]])
  expect(routeChange(routes, 'a', 'new')[1]).toEqual({ source_id: 'a', target_id: 'new' })
})
