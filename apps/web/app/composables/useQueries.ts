// SPDX-License-Identifier: Elastic-2.0

import { useQuery } from '@pinia/colada'
import type { MaybeRefOrGetter } from 'vue'

// Every server read of the app. The first part of each key is a root that the mutations and the
// live events invalidate.

/** The body of a successful answer. The client throws for every failure. */
export function body<T>(result: { data?: T }): T {
  if (result.data === undefined) throw new Error('The API answered without a body')
  return result.data
}

function useOrganizationId() {
  const session = useSessionStore()
  return computed(() => session.organization?.id ?? '')
}

export function useSortingQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['sorting', org.value],
    enabled: () => !!org.value,
    query: async ({ signal }) =>
      body(
        await $api.GET('/v1/organizations/{organization_id}/model-settings', {
          params: { path: { organization_id: org.value } },
          signal,
        }),
      ).enabled,
  })
}

export function useAlertsQuery(filters: MaybeRefOrGetter<BoardFilters>, pages: MaybeRefOrGetter<number> = 5) {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => [
      'alerts',
      org.value,
      toValue(filters).state,
      toValue(filters).state === 'open' ? 0 : toValue(pages),
    ],
    enabled: () => org.value !== '',
    query: ({ signal }) => {
      const { state } = toValue(filters)
      const organization_id = org.value
      // Open alerts are read in full. A history can be long, so it stops after 1000.
      return collect(
        async (cursor) =>
          body(
            await $api.GET('/v1/organizations/{organization_id}/alerts', {
              params: {
                path: { organization_id },
                query: {
                  state,
                  limit: 200,
                  ...(cursor ? { cursor } : {}),
                },
              },
              signal,
            }),
          ),
        state === 'open' ? Infinity : toValue(pages),
      ).then(({ items, more }) => ({ items: [...new Map(items.map((a) => [a.id, a])).values()], more }))
    },
  })
}

export function useAlertQuery(id: MaybeRefOrGetter<string>) {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['alerts', org.value, 'one', toValue(id)],
    enabled: () => org.value !== '',
    query: async ({ signal }) =>
      body(
        await $api.GET('/v1/organizations/{organization_id}/alerts/{alert_id}', {
          params: { path: { organization_id: org.value, alert_id: toValue(id) } },
          signal,
        }),
      ),
  })
}

export function useSourcesQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['sources', org.value],
    enabled: () => org.value !== '',
    query: ({ signal }) =>
      collect(async (cursor) =>
        body(
          await $api.GET('/v1/organizations/{organization_id}/sources', {
            params: { path: { organization_id: org.value }, query: { limit: 200, cursor } },
            signal,
          }),
        ),
      ).then((result) => result.items),
  })
}

export function useHeartbeatsQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['heartbeats', org.value],
    enabled: () => org.value !== '',
    query: ({ signal }) =>
      collect(async (cursor) =>
        body(
          await $api.GET('/v1/organizations/{organization_id}/heartbeats', {
            params: { path: { organization_id: org.value }, query: { limit: 200, cursor } },
            signal,
          }),
        ),
      ).then((result) => result.items),
  })
}

export function useChannelsQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['channels', org.value],
    enabled: () => org.value !== '',
    query: ({ signal }) =>
      collect(async (cursor) =>
        body(
          await $api.GET('/v1/organizations/{organization_id}/channels', {
            params: { path: { organization_id: org.value }, query: { limit: 200, cursor } },
            signal,
          }),
        ),
      ).then((result) => result.items),
  })
}

/** The repositories of the organization, and where to install the GitHub App when one is set up. */
export function useTargetsQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['targets', org.value],
    enabled: () => org.value !== '',
    query: async ({ signal }) => {
      let installUrl: string | null = null
      const { items } = await collect(async (cursor) => {
        const page = body(
          await $api.GET('/v1/organizations/{organization_id}/targets', {
            params: { path: { organization_id: org.value }, query: { limit: 200, cursor } },
            signal,
          }),
        )
        installUrl = page.github_install_url ?? null
        return page
      })
      return {
        items,
        projects: items.filter((item) => item.kind === 'windkraft'),
        repositories: items.filter((item) => item.kind === 'github'),
        installUrl: installUrl as string | null,
      }
    },
  })
}

export function useTokensQuery() {
  const { $api } = useNuxtApp()
  const org = useOrganizationId()
  return useQuery({
    key: () => ['tokens', org.value],
    enabled: () => org.value !== '',
    query: ({ signal }) =>
      collect(async (cursor) =>
        body(
          await $api.GET('/v1/organizations/{organization_id}/tokens', {
            params: { path: { organization_id: org.value }, query: { limit: 200, cursor } },
            signal,
          }),
        ),
      ).then((result) => result.items),
  })
}
