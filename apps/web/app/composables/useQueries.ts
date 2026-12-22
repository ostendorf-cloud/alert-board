// SPDX-License-Identifier: Elastic-2.0

import { useQuery } from '@pinia/colada'
import type { MaybeRefOrGetter } from 'vue'
import type { Hello } from '@alert-board/api-client'

// Every server read of the app, as a query. The first part of each key names the resource.

/** The greeting for a name. `null` means nobody asked yet, so the query does not run. An empty name greets the world. */
export function useHelloQuery(name: MaybeRefOrGetter<string | null>) {
  const { $api } = useNuxtApp()
  return useQuery<Hello>({
    key: () => ['hello', toValue(name) ?? ''],
    enabled: () => toValue(name) !== null,
    query: async ({ signal }) => {
      const value = toValue(name) ?? ''
      const { data } = await $api.GET('/api/v1/hello', {
        params: { query: value === '' ? {} : { name: value } },
        signal,
      })
      if (data === undefined) throw new Error('The API answered without a body')
      return data
    },
  })
}
