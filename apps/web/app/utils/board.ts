// SPDX-License-Identifier: Elastic-2.0

import { alertStates, severities, type Alert, type AlertState, type Severity } from '@alert-board/api-client'

/** What the board shows. Every field lives in the address. */
export interface BoardFilters {
  state: AlertState
  severity: Severity | null
  source: string | null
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
  return { state, severity, source }
}

/** The query of an address for filters. The default state and unset filters are left out. */
export function filterQuery(filters: BoardFilters): Record<string, string> {
  return {
    ...(filters.state === 'open' ? {} : { state: filters.state }),
    ...(filters.severity ? { severity: filters.severity } : {}),
    ...(filters.source ? { source: filters.source } : {}),
  }
}

export function isFiltered(filters: BoardFilters): boolean {
  return Object.keys(filterQuery(filters)).length > 0
}

const rank = (severity: Severity) => severities.indexOf(severity)

/** Critical first. Within one severity the longest running problem first. */
export function compareAlerts(a: Alert, b: Alert): number {
  return rank(a.severity) - rank(b.severity) || Date.parse(a.started_at) - Date.parse(b.started_at)
}

export interface AlertGroup {
  source: Alert['source']
  alerts: Alert[]
}

/** The alerts grouped by source. The source with the worst alert comes first, then by name. */
export function groupBySource(alerts: Alert[]): AlertGroup[] {
  const groups = new Map<string, AlertGroup>()
  for (const alert of alerts) {
    const group = groups.get(alert.source.id)
    if (group) group.alerts.push(alert)
    else groups.set(alert.source.id, { source: alert.source, alerts: [alert] })
  }
  const list = [...groups.values()]
  for (const group of list) group.alerts.sort(compareAlerts)
  return list.sort(
    (a, b) =>
      rank(a.alerts[0]!.severity) - rank(b.alerts[0]!.severity) || a.source.name.localeCompare(b.source.name),
  )
}

/** Whether any judge of an alert says that a person has to look at it now. */
export function needsPerson(alert: Alert): boolean {
  return alert.judgments.some((judgment) => judgment.needs_person)
}
