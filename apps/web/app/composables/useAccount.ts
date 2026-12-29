// SPDX-License-Identifier: Elastic-2.0

import { accountClient } from '#ui/accounts'
import { useMutation, useQuery } from '@pinia/colada'
import type { MaybeRefOrGetter } from 'vue'

/** The address of the profile picture, or null without one. */
export function usePictureQuery() {
  const { $accounts } = useNuxtApp()
  const session = useSessionStore()
  return useQuery({
    key: () => ['picture', session.me?.id ?? ''],
    enabled: () => session.me !== null,
    query: async ({ signal }) => {
      const { data } = await accountClient($accounts, signal).GET('/v1/accounts/current/profile')
      if (!data?.picture_version) return null
      return `/v1/accounts/${data.account_id}/pictures/${data.picture_version}`
    },
  })
}

/** The organizations of the person, and which of them go with the account. */
export function useDeletionImpactQuery(enabled: MaybeRefOrGetter<boolean>) {
  const { $api } = useNuxtApp()
  return useQuery({
    key: ['deletion-impact'],
    enabled: () => toValue(enabled),
    staleTime: 0,
    query: async ({ signal }) => body(await $api.GET('/v1/me/deletion-impact', { signal })).organizations,
  })
}

/** Saves everything about the account as a file on the device. */
export function useExportAccount() {
  const { $api } = useNuxtApp()
  return useMutation({
    mutation: async () => {
      const data = body(await $api.GET('/v1/me/export'))
      saveFile('alert-board-account.json', JSON.stringify(data, null, 2), 'application/json')
    },
  })
}
