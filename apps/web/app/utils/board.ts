// SPDX-License-Identifier: Elastic-2.0

import { alertStates, severities, type Alert, type AlertState, type Severity } from '@alert-board/api-client'

/** What the board shows. Every field lives in the address. */
export interface BoardFilters {
  state: AlertState
  severity: Severity | null
  source: string | null
  q?: string
}

type Query = Record<string, unknown>

function first(value: unknown): string {
  const item = Array.isArray(value) ? value[0] : value
  return typeof item === 'string' ? item : ''
}

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Reads the filters of an address. A value the board does not know counts as not set. */
export function parseFilters(query: Query): BoardFilters {
  const state = alertStates.find((value) => value === first(query.state)) ?? 'open'
  const severity = severities.find((value) => value === first(query.severity)) ?? null
  const source = uuid.test(first(query.source)) ? first(query.source) : null
  return { state, severity, source, ...(first(query.q) ? { q: first(query.q) } : {}) }
}

/** The query of an address for filters. The default state and unset filters are left out. */
export function filterQuery(filters: BoardFilters): Record<string, string> {
  return {
    ...(filters.state === 'open' ? {} : { state: filters.state }),
    ...(filters.severity ? { severity: filters.severity } : {}),
    ...(filters.q ? { q: filters.q } : {}),
    ...(filters.source ? { source: filters.source } : {}),
  }
}

export function isFiltered(filters: BoardFilters): boolean {
  return Object.keys(filterQuery(filters)).length > 0
}

const rank = (severity: Severity) => severities.indexOf(severity)

/** Critical first. Within one severity the longest running problem first. */
export function compareAlerts(a: Alert, b: Alert): number {
  return (
    rank(a.severity) - rank(b.severity) ||
    Date.parse(a.started_at) - Date.parse(b.started_at) ||
    a.id.localeCompare(b.id)
  )
}

/** The newest end first. Alerts that ended together keep the order of open ones. */
function compareEnded(a: Alert, b: Alert): number {
  return (
    Date.parse(b.ended_at ?? b.last_seen_at) - Date.parse(a.ended_at ?? a.last_seen_at) || compareAlerts(a, b)
  )
}

/** Whether open alerts are grouped by judgment. `items` are the alerts before filtering. */
export function usesJudgments(items: Alert[], enabled: boolean): boolean {
  return enabled || items.some((a) => a.state === 'open' && a.grouping?.external)
}

export const openFilters: BoardFilters = { state: 'open', severity: null, source: null }
export const buckets = ['all', 'attention', 'wait', 'unknown', 'irrelevant'] as const
type Bucket = (typeof buckets)[number]

function bucket(a: Alert, sorted: boolean): Bucket {
  if (!sorted || a.state !== 'open') return 'all'
  const g = a.grouping
  if (!g) return 'unknown'
  if (g.needs_person || (!g.relevant && a.severity === 'critical')) return 'attention'
  return g.relevant ? 'wait' : 'irrelevant'
}

export function matches(a: Alert, f: BoardFilters) {
  const term = f.q?.trim().toLowerCase()
  return (
    a.state === f.state &&
    (!f.source || a.source.id === f.source) &&
    (!f.severity || a.severity === f.severity) &&
    (!term ||
      [a.title, a.description, ...Object.keys(a.labels), ...Object.values(a.labels)].some((s) =>
        s.toLowerCase().includes(term),
      ))
  )
}

// Construct the graph only from visible members. A contested alert cannot be a bridge.
export function projectAlerts(items: Alert[], f: BoardFilters, enabled: boolean) {
  const sorted = usesJudgments(items, enabled)
  const compare = f.state === 'open' ? compareAlerts : compareEnded
  const visible = items.filter((a) => matches(a, f)).sort(compare)
  const byId = new Map(visible.map((a) => [a.id, a]))
  const edges = new Map(visible.map((a) => [a.id, new Set<string>()]))
  for (const a of visible) {
    if (a.state !== 'open' || a.grouping?.disputed) continue
    for (const id of a.grouping?.related_alert_ids ?? []) {
      const b = byId.get(id)
      if (!b || b.grouping?.disputed || bucket(a, true) !== bucket(b, true)) continue
      edges.get(a.id)!.add(id)
      edges.get(id)!.add(a.id)
    }
  }
  const groups = buckets.map((key) => ({ key, rows: [] as Alert[][] }))
  const visited = new Set<string>()
  for (const a of visible) {
    if (visited.has(a.id)) continue
    const pending = [a.id],
      members: Alert[] = []
    while (pending.length) {
      const id = pending.pop()!
      if (visited.has(id)) continue
      visited.add(id)
      members.push(byId.get(id)!)
      for (const other of edges.get(id)!) pending.push(other)
    }
    groups.find((g) => g.key === bucket(a, sorted))!.rows.push(members.sort(compare))
  }
  return groups.filter((g) => g.rows.length)
}

export function snapshot(members: Alert[]) {
  return JSON.stringify(members.map((a) => [a.id, a.revision, a.state, a.acknowledged_at, a.silenced_until]))
}
