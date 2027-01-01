// SPDX-License-Identifier: Elastic-2.0

import type { AlertDetail, Target, Ticket } from '@alert-board/api-client'
import { describe, expect, it } from 'vitest'
import {
  fenced,
  issueText,
  issueTitle,
  maxIssueText,
  maxIssueTitle,
  type IssueWords,
} from '../app/utils/issue-text'
import { canRetry, offeredTargets } from '../app/utils/tickets'

const words: IssueWords = {
  severity: 'Severity',
  severityValue: 'Critical',
  source: 'Source',
  sourceKind: 'Alertmanager',
  started: 'Started',
  ended: 'Ended',
  sourceLink: 'At the source',
  boardLink: 'On the board',
  description: 'Description',
  labels: 'Labels',
  judgment: 'Judgment',
}

const alert: AlertDetail = {
  id: 'a',
  source: { kind: 'alertmanager', id: 's', name: 'Cluster' },
  title: 'Disk full',
  description: '',
  severity: 'critical',
  state: 'open',
  labels: {},
  started_at: '2026-01-01T10:00:00Z',
  last_seen_at: '2026-01-01T10:00:00Z',
  revision: 1,
  judgments: [],
  episodes: [{ id: 'e2', started_at: '2026-01-01T10:00:00Z' }],
  tickets: [],
}

const build = (change: Partial<AlertDetail>) =>
  issueText({ ...alert, ...change }, words, (value) => value, 'https://app.example.com/en-US/alerts/a')

/** The text without its fenced blocks, which is what GitHub reads as Markdown. */
function outside(text: string): string {
  return text.replace(/^(`{3,})\n[\s\S]*?\n\1$/gm, '')
}

describe('the text of an issue', () => {
  it('makes a fence longer than any backticks inside', () => {
    expect(fenced('a')).toBe('```\na\n```')
    expect(fenced('```\n@someone\n````')).toBe('`````\n```\n@someone\n````\n`````')
  })

  it('keeps mentions, numbers, images and HTML of other systems inside blocks', () => {
    const hostile = '```\n@someone #1 ![x](https://evil.example.com/a.png) <img src=x>'
    const text = build({
      description: hostile,
      labels: { '@team': hostile },
      source: { kind: 'alertmanager', id: 's', name: '@owner' },
      judgments: [
        {
          judge: { kind: 'builtin', name: 'm' },
          revision: 1,
          relevant: true,
          needs_person: true,
          auto_resolvable: false,
          flapping: false,
          reason: '@judge says so',
          related_alert_ids: [],
          judged_at: '2026-01-01T10:00:00Z',
        },
      ],
    })
    expect(text).toContain('@someone')
    expect(text).toContain('@judge says so')
    for (const part of ['@', '#1', '![', '<img']) expect(outside(text)).not.toContain(part)
  })

  it('links a web address and shows any other one as text', () => {
    expect(build({ link: 'https://prometheus.example.com/graph?g=a b>' })).toContain(
      '<https://prometheus.example.com/graph?g=a%20b%3E>',
    )
    const unsafe = build({ link: 'javascript:alert(1)' })
    expect(unsafe).toContain('```\njavascript:alert(1)\n```')
    expect(outside(unsafe)).not.toContain('javascript:')
  })

  it('names the end of an alert that ended', () => {
    expect(build({})).not.toContain('Ended')
    expect(build({ ended_at: '2026-01-01T11:00:00Z' })).toContain('- Ended: 2026-01-01T11:00:00Z')
  })

  it('cuts the title and the text to what the API takes', () => {
    expect(issueTitle(`${'a'.repeat(255)}😀😀`)).toBe(`${'a'.repeat(255)}😀`)
    expect(issueTitle('😀'.repeat(201), 200)).toBe('😀'.repeat(200))
    expect(issueTitle('two\nlines')).toBe('two lines')
    expect(Array.from(issueTitle('a'.repeat(400)))).toHaveLength(maxIssueTitle)
    const long = build({ description: 'd'.repeat(80_000), labels: { a: 'l'.repeat(80_000) } })
    expect(long.length).toBeLessThanOrEqual(maxIssueText)
    expect(long.endsWith('\n```')).toBe(true)
    expect(Array.from(build({ description: '`'.repeat(80_000) })).length).toBeLessThanOrEqual(maxIssueText)
  })
})

describe('the repositories that are offered', () => {
  const now = Date.parse('2026-01-01T12:00:00Z')
  const targets: Target[] = [
    { id: 't', kind: 'github', repository: 'example/shop', created_at: '2026-01-01T10:00:00Z' },
  ]
  const ticket: Ticket = {
    id: 'k',
    episode_id: 'e2',
    target_id: 't',
    kind: 'github',
    repository: 'example/shop',
    created_at: '2026-01-01T11:00:00Z',
    number: 1,
    url: 'https://github.com/example/shop/issues/1',
  }
  const unconfirmed: Ticket = { ...ticket, number: undefined, url: undefined }

  it.each([
    ['no ticket', [], 1],
    ['a ticket of the latest episode', [ticket], 0],
    ['a ticket of an older episode', [{ ...ticket, episode_id: 'e1' }], 1],
    ['an unconfirmed ticket', [unconfirmed], 1],
    ['a new unconfirmed ticket', [{ ...unconfirmed, created_at: '2026-01-01T11:59:30Z' }], 0],
  ])('with %s', (_, tickets, count) => {
    expect(offeredTargets({ ...alert, tickets }, targets, now)).toHaveLength(count)
  })

  it('tries only an unconfirmed ticket again', () => {
    expect(canRetry({ ...ticket, url: undefined }, now)).toBe(false)
    expect(canRetry(ticket, now)).toBe(false)
    expect(canRetry(unconfirmed, now)).toBe(true)
  })
})
