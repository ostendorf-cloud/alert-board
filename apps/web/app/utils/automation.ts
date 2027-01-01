// SPDX-License-Identifier: Elastic-2.0

import type { Schemas } from '@alert-board/api-client'

export function routeChange(routes: Schemas['WindkraftRoute'][], source: string, target: string) {
  const result = routes.filter((route) => route.source_id !== source)
  if (target) result.push({ source_id: source, target_id: target })
  return result
}
