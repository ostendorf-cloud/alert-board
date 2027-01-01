// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import type { Target } from '@alert-board/api-client'
import { openPanel, windkraftServers } from '../app/utils/integrations'

const project = (id: string, server_url: string): Target => ({
  id,
  kind: 'windkraft',
  project_name: id,
  server_url,
  created_at: '2027-01-01T00:00:00Z',
})

it('groups the projects by server', () => {
  const [a, b, c] = [
    project('a', 'https://one.example.com'),
    project('b', 'https://two.example.com/api'),
    project('c', 'https://one.example.com'),
  ]
  expect(windkraftServers([a, b, c])).toEqual([
    { url: 'https://one.example.com', host: 'one.example.com', projects: [a, c] },
    { url: 'https://two.example.com/api', host: 'two.example.com/api', projects: [b] },
  ])
})

it('opens only a panel that exists', () => {
  const servers = windkraftServers([project('a', 'https://one.example.com')])
  expect(openPanel('github', servers)).toBe('github')
  expect(openPanel('windkraft-new', [])).toBe('windkraft-new')
  expect(openPanel('https://one.example.com', servers)).toBe('https://one.example.com')
  expect(openPanel('https://two.example.com', servers)).toBeNull()
  expect(openPanel(['github', 'github'], servers)).toBeNull()
  expect(openPanel(undefined, servers)).toBeNull()
})
