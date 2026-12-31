// SPDX-License-Identifier: Elastic-2.0
import type { LocationQuery } from 'vue-router'

export function accountLink(query: LocationQuery, hash: string) {
  const { tab, ...rest } = query
  const card = hash.slice(1)
  if (['delete', 'account-danger', 'account-delete'].includes(card)) return { ...rest, panel: 'delete' }
  if (card === 'account-keys') return { ...rest, panel: 'api-keys' }
  if (card === 'account-security') return rest
  if (['account', 'profile'].includes(card)) return { ...rest, panel: 'profile' }
  if (['export', 'account-export'].includes(card)) return { ...rest, panel: 'export' }
  if (card === 'appearance' || (!card && tab === 'general')) return rest
}
