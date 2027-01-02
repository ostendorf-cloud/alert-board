// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import {
  automationProblem,
  automationReady,
  automationToSave,
  noTasks,
  routeChange,
  routeChoice,
  routesToSave,
  stillBlocked,
} from '../app/utils/automation'

const blocked = { source_id: 'a', target_id: 'old', blocked: true }

it('moves a source between blocked, a project, no tasks and the default', () => {
  const start = { overrides: [blocked], excluded_source_ids: ['c'] }
  expect(routeChoice(start, 'a')).toBe(stillBlocked)
  expect(routeChoice(start, 'b')).toBe('')
  expect(routeChoice(start, 'c')).toBe(noTasks)

  const project = routeChange(start, 'a', 'new')
  expect(routeChoice(project, 'a')).toBe('new')
  const none = routeChange(project, 'a', noTasks)
  expect(none).toEqual({ overrides: [], excluded_source_ids: ['c', 'a'] })
  expect(routeChoice(none, 'a')).toBe(noTasks)
  const again = routeChange(none, 'a', 'new')
  expect(again).toEqual({ overrides: [{ source_id: 'a', target_id: 'new' }], excluded_source_ids: ['c'] })
  expect(routeChange(again, 'a', '')).toEqual({ overrides: [], excluded_source_ids: ['c'] })
})

it('leaves a blocked source alone when another one changes', () => {
  const rules = routeChange({ overrides: [blocked] }, 'b', noTasks)
  expect(routesToSave(rules)).toEqual({ overrides: [blocked], excluded_source_ids: ['b'] })
})

it('switches off with blocked routes but does not switch on', () => {
  const active = { source_id: 'b', target_id: 'new', blocked: false }
  const draft = {
    enabled: false,
    state: 'new' as const,
    daily_limit: 5,
    default_target_id: 'new',
    overrides: [blocked],
  }
  expect(automationReady(draft)).toBe(true)
  expect(automationProblem({ ...draft, enabled: true })).toBe('blocked')
  expect(automationReady({ ...draft, enabled: true, overrides: [active] })).toBe(true)
  expect(automationProblem({ ...draft, enabled: true, default_target_id: undefined })).toBe('project')
})

it('sends both new settings and no value that the server only reports', () => {
  const draft = {
    enabled: true,
    state: 'backlog' as const,
    daily_limit: 9,
    limit_reached: true,
    tasks_today: 9,
    default_target_id: 'new',
    overrides: [{ source_id: 'b', target_id: 'new', blocked: false }],
  }
  expect(automationToSave(draft)).toEqual({
    enabled: true,
    state: 'backlog',
    daily_limit: 9,
    default_target_id: 'new',
    minimum_severity: 'info',
    overrides: [{ source_id: 'b', target_id: 'new' }],
    excluded_source_ids: [],
  })
})
