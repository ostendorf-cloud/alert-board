// SPDX-License-Identifier: Elastic-2.0

import type { RouteLocationNormalized } from 'vue-router'

/**
 * Asks before a page loses changes that are not saved. `leave` runs a step that loses them, at once
 * or after the person agreed. The page passes its navigations to `guard`, which covers Back. It calls
 * `forget` when the changes are gone without a decision.
 */
export function useUnsavedChanges(keeps: (to: RouteLocationNormalized) => boolean) {
  const router = useRouter()
  const session = useSessionStore()
  const dirty = ref(false)
  const wanted = shallowRef<() => unknown>()
  const asking = computed({
    get: () => wanted.value !== undefined,
    set: (open) => {
      if (!open) wanted.value = undefined
    },
  })

  // The browser moves before the router asks. The distance tells a step in the history from a link.
  const position = () => Number(window.history.state?.position ?? 0)
  let here = position()
  onScopeDispose(
    router.afterEach((_to, _from, failure) => {
      if (!failure) here = position()
    }),
  )

  function leave(step: () => unknown) {
    if (dirty.value) wanted.value = step
    else void step()
  }
  function guard(to: RouteLocationNormalized) {
    // Without a session nothing can be saved, and the sign-in must not wait for an answer.
    if (!dirty.value || !session.me || keeps(to)) return
    const distance = position() - here
    wanted.value = () => (distance ? router.go(distance) : router.push(to))
    return false
  }
  function forget() {
    wanted.value = undefined
    dirty.value = false
  }
  function discard() {
    const step = wanted.value
    forget()
    void step?.()
  }

  // Closing the tab and a reload are the browser's to ask about.
  function unload(event: BeforeUnloadEvent) {
    if (dirty.value && session.me) event.preventDefault()
  }
  window.addEventListener('beforeunload', unload)
  onScopeDispose(() => window.removeEventListener('beforeunload', unload))

  return { dirty, asking, leave, guard, discard, forget }
}
