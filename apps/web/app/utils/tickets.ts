// SPDX-License-Identifier: Elastic-2.0

import type { AlertDetail, Target, Ticket } from '@alert-board/api-client'

/** Delay before retrying an unconfirmed ticket. */
export const retryAfter = 60_000

/** Whether the issue of an unconfirmed ticket can be asked for again. */
export function canRetry(ticket: Ticket, now: number): boolean {
  return ticket.number === undefined && now - Date.parse(ticket.created_at) > retryAfter
}

/** The targets that have no ticket for the latest episode, or one that can be tried again. */
export function offeredTargets(alert: AlertDetail, targets: Target[], now: number): Target[] {
  const latest = alert.episodes[0]?.id
  return targets.filter(
    (target) =>
      !alert.tickets.some(
        (ticket) => ticket.episode_id === latest && ticket.target_id === target.id && !canRetry(ticket, now),
      ),
  )
}
