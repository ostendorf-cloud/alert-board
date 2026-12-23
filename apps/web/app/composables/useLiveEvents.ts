// SPDX-License-Identifier: Elastic-2.0

import { useQueryCache } from '@pinia/colada'

/** The reads that an event of the stream makes stale. */
export const staleRoots = {
  alerts: ['alerts', 'sources'],
  heartbeats: ['heartbeats', 'sources'],
} as const

const retryAfter = 10_000

/**
 * Keeps the reads of the app current through the server-sent events of the organization. The events
 * carry no content, so the reads run again. After a reconnect everything is read again, because the
 * stream has no replay.
 */
export function useLiveEvents() {
  const { $api, $settings } = useNuxtApp()
  const session = useSessionStore()
  const cache = useQueryCache()
  let stream: EventSource | null = null
  let timer: ReturnType<typeof setTimeout> | undefined
  let lost = false

  const refresh = (roots: readonly string[]) => {
    for (const root of roots) void cache.invalidateQueries({ key: [root] })
  }

  function close() {
    clearTimeout(timer)
    stream?.close()
    stream = null
  }

  function open(id: string) {
    close()
    stream = new EventSource(`${$settings.api_url}/v1/organizations/${id}/events`, { withCredentials: true })
    stream.addEventListener('alerts', () => refresh(staleRoots.alerts))
    stream.addEventListener('heartbeats', () => refresh(staleRoots.heartbeats))
    stream.onopen = () => {
      if (lost) refresh(['alerts', 'sources', 'heartbeats'])
      lost = false
    }
    stream.onerror = () => {
      lost = true
      // The browser reconnects by itself, except after an answer that is not a stream.
      if (stream?.readyState !== EventSource.CLOSED) return
      timer = setTimeout(() => {
        // Ask once, so that an ended session leads to the sign-in page.
        $api
          .GET('/v1/me')
          .catch(() => undefined)
          .finally(() => {
            if (session.organization) open(id)
          })
      }, retryAfter)
    }
  }

  onMounted(() => {
    watch(
      () => session.organization?.id,
      (id) => (id ? open(id) : close()),
      { immediate: true },
    )
  })
  onUnmounted(close)
}
