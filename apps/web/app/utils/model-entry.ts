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
