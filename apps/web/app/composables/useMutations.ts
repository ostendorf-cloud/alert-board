// SPDX-License-Identifier: Elastic-2.0

import { useMutation, useQueryCache } from '@pinia/colada'
import type { Schemas } from '@alert-board/api-client'

/** Every change the app makes. A change refreshes the reads it touches. */
export function useMutations() {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  const session = useSessionStore()
  const path = () => ({ organization_id: session.organization?.id ?? '' })

  function refresh(...roots: string[]) {
    for (const root of roots) void cache.invalidateQueries({ key: [root] })
  }

  const resolveAlert = useMutation({
    mutation: async (id: string) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/alerts/{alert_id}/resolve', {
          params: { path: { ...path(), alert_id: id } },
        }),
      ),
    onSettled: () => refresh('alerts'),
  })

  const acknowledgeAlert = useMutation({
    mutation: async (id: string) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/alerts/{alert_id}/acknowledgment', {
          params: { path: { ...path(), alert_id: id } },
        }),
      ),
    onSettled: () => refresh('alerts'),
  })

  const removeAcknowledgment = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/alerts/{alert_id}/acknowledgment', {
        params: { path: { ...path(), alert_id: id } },
      })
    },
    onSettled: () => refresh('alerts'),
  })

  const endSilence = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/alerts/{alert_id}/silence', {
        params: { path: { ...path(), alert_id: id } },
      })
    },
    onSettled: () => refresh('alerts'),
  })

  const silenceAlert = useMutation({
    mutation: async (input: { id: string; until: string }) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/alerts/{alert_id}/silence', {
          params: { path: { ...path(), alert_id: input.id } },
          body: { until: input.until },
        }),
      ),
    onSettled: () => refresh('alerts'),
  })

  const createSource = useMutation({
    mutation: async (input: Schemas['SourceCreate']) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/sources', {
          params: { path: path() },
          body: input,
        }),
      ),
    onSettled: () => refresh('sources'),
  })

  const updateSource = useMutation({
    mutation: async (input: { id: string; changes: Schemas['SourceUpdate'] }) =>
      body(
        await $api.PATCH('/v1/organizations/{organization_id}/sources/{source_id}', {
          params: { path: { ...path(), source_id: input.id } },
          body: input.changes,
        }),
      ),
    onSettled: () => refresh('sources', 'alerts'),
  })

  const deleteSource = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/sources/{source_id}', {
        params: { path: { ...path(), source_id: id } },
      })
    },
    onSettled: () => refresh('sources', 'alerts'),
  })

  const replaceSourceToken = useMutation({
    mutation: async (id: string) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/sources/{source_id}/token', {
          params: { path: { ...path(), source_id: id } },
        }),
      ),
    onSettled: () => refresh('sources'),
  })

  const createHeartbeat = useMutation({
    mutation: async (input: Schemas['HeartbeatCreate']) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/heartbeats', {
          params: { path: path() },
          body: input,
        }),
      ),
    onSettled: () => refresh('heartbeats'),
  })

  const updateHeartbeat = useMutation({
    mutation: async (input: { id: string; changes: Schemas['HeartbeatUpdate'] }) =>
      body(
        await $api.PATCH('/v1/organizations/{organization_id}/heartbeats/{heartbeat_id}', {
          params: { path: { ...path(), heartbeat_id: input.id } },
          body: input.changes,
        }),
      ),
    onSettled: () => refresh('heartbeats', 'alerts'),
  })

  const deleteHeartbeat = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/heartbeats/{heartbeat_id}', {
        params: { path: { ...path(), heartbeat_id: id } },
      })
    },
    onSettled: () => refresh('heartbeats', 'alerts'),
  })

  const replaceHeartbeatToken = useMutation({
    mutation: async (id: string) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/heartbeats/{heartbeat_id}/token', {
          params: { path: { ...path(), heartbeat_id: id } },
        }),
      ),
    onSettled: () => refresh('heartbeats'),
  })

  const createChannel = useMutation({
    mutation: async (input: Schemas['ChannelCreate']) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/channels', {
          params: { path: path() },
          body: input,
        }),
      ),
    onSettled: () => refresh('channels'),
  })

  const updateChannel = useMutation({
    mutation: async (input: { id: string; changes: Schemas['ChannelUpdate'] }) =>
      body(
        await $api.PATCH('/v1/organizations/{organization_id}/channels/{channel_id}', {
          params: { path: { ...path(), channel_id: input.id } },
          body: input.changes,
        }),
      ),
    onSettled: () => refresh('channels'),
  })

  const deleteChannel = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/channels/{channel_id}', {
        params: { path: { ...path(), channel_id: id } },
      })
    },
    onSettled: () => refresh('channels'),
  })

  const testChannel = useMutation({
    mutation: async (id: string) => {
      await $api.POST('/v1/organizations/{organization_id}/channels/{channel_id}/test', {
        params: { path: { ...path(), channel_id: id } },
      })
    },
    onSettled: () => refresh('channels'),
  })

  const addGitHubTarget = useMutation({
    mutation: async (input: Schemas['GitHubTargetCreate']) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/targets/github', {
          params: { path: path() },
          body: input,
        }),
      ),
  })

  // Keep the token out of the mutation cache.
  async function windkraftProjects(input: Schemas['WindkraftCredentials']) {
    return body(
      await $api.POST('/v1/organizations/{organization_id}/targets/windkraft/projects', {
        params: { path: path() },
        body: input,
      }),
    )
  }

  async function addWindkraftTarget(input: Schemas['WindkraftTargetCreate']) {
    const target = body(
      await $api.POST('/v1/organizations/{organization_id}/targets/windkraft', {
        params: { path: path() },
        body: input,
      }),
    )
    refresh('targets', 'automation')
    return target
  }

  const deleteTarget = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/targets/{target_id}', {
        params: { path: { ...path(), target_id: id } },
      })
    },
    onSettled: () => refresh('targets', 'automation'),
  })

  const createTicket = useMutation({
    mutation: async (input: { alertId: string; ticket: Schemas['TicketCreate'] }) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/alerts/{alert_id}/tickets', {
          params: { path: { ...path(), alert_id: input.alertId } },
          body: input.ticket,
        }),
      ),
    onSettled: () => refresh('alerts', 'targets'),
  })

  const createToken = useMutation({
    mutation: async (input: Schemas['TokenCreate']) =>
      body(
        await $api.POST('/v1/organizations/{organization_id}/tokens', {
          params: { path: path() },
          body: input,
        }),
      ),
    onSettled: () => refresh('tokens'),
  })

  const revokeToken = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/v1/organizations/{organization_id}/tokens/{token_id}', {
        params: { path: { ...path(), token_id: id } },
      })
    },
    onSettled: () => refresh('tokens'),
  })

  return {
    resolveAlert,
    acknowledgeAlert,
    removeAcknowledgment,
    silenceAlert,
    endSilence,
    createSource,
    updateSource,
    deleteSource,
    replaceSourceToken,
    createHeartbeat,
    updateHeartbeat,
    deleteHeartbeat,
    replaceHeartbeatToken,
    createChannel,
    updateChannel,
    deleteChannel,
    testChannel,
    addGitHubTarget,
    windkraftProjects,
    addWindkraftTarget,
    deleteTarget,
    createTicket,
    createToken,
    revokeToken,
  }
}

export async function applyMembers<T extends { id: string }>(
  targets: T[],
  mutate: (id: string) => Promise<unknown>,
) {
  const results = await Promise.allSettled(targets.map(async (a) => mutate(a.id)))
  return targets.filter((_, i) => results[i]?.status === 'rejected')
}
