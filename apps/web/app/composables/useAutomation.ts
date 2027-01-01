// SPDX-License-Identifier: Elastic-2.0

import type { Schemas } from '@alert-board/api-client'
import { useQuery } from '@pinia/colada'

const path = '/v1/organizations/{organization_id}/windkraft-automation'
export function useAutomation() {
  const session = useSessionStore()
  const { $api } = useNuxtApp()
  const org = computed(() => session.organization)
  const allowed = computed(() => org.value?.role === 'owner' || org.value?.role === 'admin')
  const params = computed(() => ({ path: { organization_id: org.value?.id ?? '' } }))
  const query = useQuery({
    key: () => ['automation', org.value?.id ?? ''],
    enabled: () => allowed.value,
    query: async ({ signal }) => body(await $api.GET(path, { params: params.value, signal })),
  })
  async function save(value: Schemas['WindkraftAutomation']) {
    await $api.PUT(path, { params: params.value, body: value })
    await query.refetch()
  }
  return { allowed, query, save }
}
