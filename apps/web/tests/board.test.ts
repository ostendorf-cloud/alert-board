// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import type { Alert, Severity } from '@alert-board/api-client'
import {
  filterQuery,
  projectAlerts,
  openFilters,
  snapshot,
  usesJudgments,
  isFiltered,
  parseFilters,
} from '../app/utils/board'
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

describe('board projection', () => {
  const make = (id: string, ...related: string[]): Alert => ({
    ...alert(id, source, 'warning', '2026-01-01'),
    grouping: {
      needs_person: false,
      relevant: true,
      external: true,
      disputed: false,
      related_alert_ids: related,
    },
  })
  it('keeps disputed alerts out of cycles and actions', () => {
    const a = make('a', 'b'),
      b = make('b', 'c'),
      c = make('c', 'a'),
      d = make('d', 'b')
    b.grouping!.disputed = true
    const items = [c, b, d, a]
    expect(projectAlerts(items, openFilters, false)[0]?.rows).toEqual([[a, c], [b], [d]])
    a.labels = { Host: 'Shop' }
    expect(projectAlerts(items, { ...openFilters, q: 'SHOP' }, false)[0]?.rows).toEqual([[a]])
    const before = snapshot([a, c])
    c.revision++
    expect(snapshot([a, c])).not.toEqual(before)
    c.state = 'resolved'
    expect(projectAlerts(items, openFilters, false)[0]?.rows).toEqual([[a], [b], [d]])
  })
  it('keeps critical irrelevant alerts visible and urgency separate', () => {
    const a = make('a', 'b'),
      b = make('b'),
      c = make('c')
    a.severity = 'critical'
    a.grouping!.relevant = false
    b.grouping!.relevant = false
    delete c.grouping
    expect(projectAlerts([a, b, c], openFilters, false).map((g) => g.key)).toEqual([
      'attention',
      'unknown',
      'irrelevant',
    ])
    expect(projectAlerts([c], openFilters, false)[0]?.key).toBe('all')
    expect(projectAlerts([c], openFilters, true)[0]?.key).toBe('unknown')
  })
  it('shows the newest end first and keeps ties in the order of open alerts', () => {
    const ended = (id: string, severity: Severity, started: string, end: string): Alert => ({
      ...alert(id, source, severity, started),
      state: 'resolved',
      ended_at: end,
    })
    const items = [
      ended('old', 'critical', '2025-01-01', '2025-01-02'),
      ended('tie-b', 'warning', '2025-06-01', '2025-12-01'),
      ended('tie-a', 'warning', '2025-06-01', '2025-12-01'),
      ended('tie-critical', 'critical', '2025-07-01', '2025-12-01'),
      ended('new', 'info', '2025-02-01', '2026-01-01'),
    ]
    const order = (list: Alert[]) =>
      projectAlerts(list, { ...openFilters, state: 'resolved' }, true)[0]!
        .rows.flat()
        .map((a) => a.id)
    const expected = ['new', 'tie-critical', 'tie-a', 'tie-b', 'old']
    expect(order(items)).toEqual(expected)
    expect(order([...items].reverse())).toEqual(expected)
  })
  it('keeps severity, earliest start and ID for open causes and their members', () => {
    const a = make('a', 'b', 'c'),
      b = make('b'),
      c = make('c'),
      d = make('d')
    b.started_at = '2025-06-01'
    c.severity = 'critical'
    d.started_at = '2025-01-01'
    const rows = projectAlerts([a, b, c, d], openFilters, false)[0]!.rows
    expect(rows.map((row) => row.map((item) => item.id))).toEqual([['c', 'b', 'a'], ['d']])
  })
  it('uses judgments with sorting on or an open external one, whatever the filters hide', () => {
    const external = make('a')
    const plain = alert('b', source, 'critical', '2026-01-01')
    expect(usesJudgments([plain], false)).toBe(false)
    expect(usesJudgments([plain], true)).toBe(true)
    expect(usesJudgments([plain, external], false)).toBe(true)
    expect(usesJudgments([plain, { ...external, state: 'resolved' }], false)).toBe(false)
    const hidden = projectAlerts([plain, external], { ...openFilters, severity: 'critical' }, false)
    expect(hidden.map((g) => g.key)).toEqual(['unknown'])
  })
  it('connects members across more than 25 pages', async () => {
    let page = 0
    const { items } = await collect(
      async () => ({
        items: Array.from({ length: 200 }, () => make(String(++page), '5200')),
        next_cursor: page < 5200 ? String(page) : undefined,
      }),
      Infinity,
    )
    expect(projectAlerts(items, openFilters, false)[0]?.rows[0]).toHaveLength(5200)
  })
})
describe('collect', () => {
  it('rejects a repeated cursor instead of presenting a partial board', async () => {
    await expect(collect(async () => ({ items: [], next_cursor: 'again' }), Infinity)).rejects.toThrow(
      'Repeated page cursor',
    )
  })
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
