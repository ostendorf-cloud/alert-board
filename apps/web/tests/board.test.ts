// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import type { Alert, Severity } from '@alert-board/api-client'
import { filterQuery, groupBySource, isFiltered, needsPerson, parseFilters } from '../app/utils/board'
import { collect } from '../app/utils/collect'

const source = '0192f0a0-0000-7000-8000-000000000001'

function alert(id: string, sender: string, severity: Severity, started: string): Alert {
  return {
    id,
    source: { id: sender, kind: 'alertmanager', name: sender },
    title: id,
    description: '',
    severity,
    state: 'open',
    labels: {},
    started_at: started,
    last_seen_at: started,
    revision: 1,
    judgments: [],
  }
}

describe('filters in the address', () => {
  it('shows open alerts without a query', () => {
    expect(parseFilters({})).toEqual({ state: 'open', severity: null, source: null })
    expect(isFiltered(parseFilters({}))).toBe(false)
  })

  it('reads and writes the same filters', () => {
    const query = { state: 'stale', severity: 'warning', source }
    expect(filterQuery(parseFilters(query))).toEqual(query)
  })

  it('ignores values the board does not know', () => {
    expect(parseFilters({ state: 'x', severity: ['y'], source: 'all' })).toEqual({
      state: 'open',
      severity: null,
      source: null,
    })
  })
})

describe('needsPerson', () => {
  const judgment = (needs: boolean): Alert['judgments'][number] => ({
    judge: { kind: 'builtin', name: 'model' },
    revision: 1,
    relevant: true,
    needs_person: needs,
    auto_resolvable: false,
    flapping: false,
    reason: 'Why.',
    related_alert_ids: [],
    judged_at: '2026-01-01T10:00:00Z',
  })

  it('is true when one judge says so', () => {
    const base = alert('a', source, 'info', '2026-01-01T10:00:00Z')
    expect(needsPerson(base)).toBe(false)
    expect(needsPerson({ ...base, judgments: [judgment(false)] })).toBe(false)
    expect(needsPerson({ ...base, judgments: [judgment(false), judgment(true)] })).toBe(true)
  })
})

describe('groupBySource', () => {
  it('puts the source with the worst alert first and critical alerts on top', () => {
    const groups = groupBySource([
      alert('a', 'Alpha', 'warning', '2026-01-01T10:00:00Z'),
      alert('b', 'Beta', 'info', '2026-01-01T10:00:00Z'),
      alert('c', 'Beta', 'critical', '2026-01-01T11:00:00Z'),
      alert('d', 'Beta', 'critical', '2026-01-01T09:00:00Z'),
    ])
    expect(groups.map((group) => group.source.name)).toEqual(['Beta', 'Alpha'])
    expect(groups[0]!.alerts.map((item) => item.id)).toEqual(['d', 'c', 'b'])
  })
})

describe('collect', () => {
  it('follows the cursor to the end', async () => {
    const pages = { first: { items: [1], next_cursor: 'second' }, second: { items: [2] } }
    const result = await collect(async (cursor) => pages[(cursor ?? 'first') as keyof typeof pages])
    expect(result).toEqual({ items: [1, 2], more: false })
  })

  it('stops after the last page it may read', async () => {
    const result = await collect(async () => ({ items: [1], next_cursor: 'again' }), 2)
    expect(result).toEqual({ items: [1, 1], more: true })
  })
})
