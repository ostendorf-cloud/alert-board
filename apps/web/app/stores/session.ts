// SPDX-License-Identifier: Elastic-2.0

import { accountClient } from '#ui/accounts'
import { useQueryCache } from '@pinia/colada'
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError, type Me } from '@alert-board/api-client'

// The session of the person, filled from GET /v1/me. Each account has one organization of its own,
// and the app works in the first one.
export const useSessionStore = defineStore('session', () => {
  const me = ref<Me | null>(null)
  const organization = computed(() => me.value?.organizations[0] ?? null)
  const loaded = ref(false)
  /** The person just deleted the account. The sign-in page says so. */
  const deleted = ref(false)
  let pending: Promise<Me | null> | null = null
  let generation = 0

  async function read(): Promise<Me | null> {
    const { $api } = useNuxtApp()
    const started = generation
    let next: Me | null = null
    try {
      const { data } = await $api.GET('/v1/me')
      next = data ?? null
    } catch (error) {
      if (!(error instanceof ApiError && error.status === 401)) throw error
    }
    // The session changed while the API answered. The answer is about the old one.
    if (started !== generation) return load()
    me.value = next
    loaded.value = true
    return next
  }

  /** Returns the person. Asks the API once, then answers from memory. */
  function load(): Promise<Me | null> {
    if (loaded.value) return Promise.resolve(me.value)
    pending ??= read().finally(() => {
      pending = null
    })
    return pending
  }

  /** Reads the person again and keeps the data of the app, for a new name. */
  async function refresh() {
    loaded.value = false
    await load()
  }

  /** Forgets the session and the data that was read with it. The next navigation asks the API again. */
  function clear() {
    generation++
    pending = null
    me.value = null
    loaded.value = false
    const cache = useQueryCache()
    for (const entry of cache.getEntries()) cache.remove(entry)
  }

  /** Ends the session on the server, then forgets it. Throws when the server does not answer. */
  async function signOut() {
    const { $accounts } = useNuxtApp()
    await accountClient($accounts).DELETE('/v1/sessions/current', {
      params: { header: { Origin: location.origin } },
    })
    clear()
  }

  return { me, organization, deleted, load, refresh, clear, signOut }
})
