// SPDX-License-Identifier: Elastic-2.0

import type { Schemas } from '@alert-board/api-client'

export function routeChange(routes: Schemas['WindkraftRoute'][], source: string, target: string) {
  const result = routes.filter((route) => route.source_id !== source)
  if (target) result.push({ source_id: source, target_id: target })
  return result
}

export function routesToSave(routes: Schemas['WindkraftRoute'][]) {
  return routes.map(({ source_id, target_id, blocked }) => ({
    source_id,
    target_id,
    ...(blocked && { blocked }),
  }))
}

/** A removed project blocks saving only while tasks are created. */
export function automationReady(draft: Schemas['WindkraftAutomation']) {
  return !draft.enabled || (!!draft.default_target_id && !draft.overrides.some((route) => route.blocked))
}
