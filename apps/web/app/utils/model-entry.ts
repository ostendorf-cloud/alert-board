// SPDX-License-Identifier: Elastic-2.0

import type { AiEntry } from '#ui/ai-settings'
import type { Schemas } from '@alert-board/api-client'

export function modelEntry(entry: AiEntry, country: string): Schemas['OwnModelInput'] {
  const { name, protocol, endpoint, retain } = entry
  return {
    name,
    protocol,
    endpoint,
    country: country.trim().toUpperCase(),
    retain,
    ...(retain ? {} : { key: entry.key }),
  }
}

export function canActivate(view: Schemas['ModelSettings']) {
  if (!view.edit || !view.selection || !view.recipient || !view.country) return false
  if (view.source === 'own') return view.allow_own && view.own_saved && view.has_key
  return (
    view.source === 'operator' &&
    !view.own_saved &&
    view.shared_eligible &&
    view.shared_recipient === view.recipient &&
    view.shared_country === view.country
  )
}
