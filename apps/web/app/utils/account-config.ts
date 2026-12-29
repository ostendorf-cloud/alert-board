// SPDX-License-Identifier: Elastic-2.0

import type { AccountConfig } from '#ui/accounts'

/** The page that the sign-in provider sends the browser back to. It has no locale in its path. */
export const providerReturnPath = '/account/return'

/** Where the tab keeps the language while the browser is at the provider. */
export const returnLanguageKey = 'alert-board_language'

/** The value of a cookie that the page may read. */
export function readCookie(name: string, all: string = document.cookie): string | undefined {
  const start = `${name}=`
  return all
    .split(';')
    .map((part) => part.trim())
    .find((part) => part.startsWith(start))
    ?.slice(start.length)
}

/** The name of the CSRF cookie. Browsers accept the prefix `__Host-` on HTTPS only. */
export function csrfCookie(protocol: string = location.protocol): string {
  return protocol === 'https:' ? '__Host-alert-board_csrf' : 'alert-board_csrf'
}

// TypeScript 5.9 does not know the Navigation API yet. This is the part that is used here.
interface NavigateEvent extends Event {
  readonly destination: { readonly url: string }
}
interface NavigationTarget {
  addEventListener(type: 'navigate', listener: (event: NavigateEvent) => void): void
  removeEventListener(type: 'navigate', listener: (event: NavigateEvent) => void): void
}

/**
 * On a local start, the provider can have an `http` address, which the UI library refuses. This gives
 * the library an `https` address in its place and opens the real one when the page leaves. Only a
 * page on plain HTTP does so, and the server allows that on a loopback address only.
 */
function allowLocalProvider(send: typeof fetch): (request: Request) => Promise<Response> {
  return async (request) => {
    const response = await send(request)
    if (!response.ok || !request.url.endsWith('/oidc/start')) return response
    const answer = (await response.json()) as { authorization_url: string }
    const real = new URL(answer.authorization_url)
    if (real.protocol !== 'http:') return Response.json(answer)
    const stand = real.href.replace(/^http:/, 'https:')
    const { navigation } = window as unknown as { navigation: NavigationTarget }
    navigation.addEventListener('navigate', function open(event) {
      if (event.destination.url !== stand) return
      navigation.removeEventListener('navigate', open)
      event.preventDefault()
      setTimeout(() => location.assign(real.href))
    })
    return Response.json({ ...answer, authorization_url: stand })
  }
}

/** How the account pages of the UI library reach the API: at the address of the app itself. */
export function accountConfig(): AccountConfig {
  const send: typeof fetch = (...request) => fetch(...request)
  return {
    mount: '/',
    csrfCookie: csrfCookie(),
    providerReturnPath,
    ...(location.protocol === 'http:' ? { fetch: allowLocalProvider(send) } : {}),
  }
}

/** Adds the organizations that the person confirmed to the last request of a deletion. */
export function withConfirmedDeletion(
  config: AccountConfig,
  confirmed: () => string[],
  onRefused: () => void,
): AccountConfig {
  const send = config.fetch ?? ((request: Request) => fetch(request))
  return {
    ...config,
    async fetch(request) {
      if (request.method !== 'POST' || !request.url.endsWith('/v1/accounts/current/deletion')) {
        return send(request)
      }
      const proof = (await request.json()) as Record<string, unknown>
      const response = await send(
        new Request(request.url, {
          method: 'POST',
          headers: request.headers,
          credentials: 'same-origin',
          mode: 'same-origin',
          redirect: 'error',
          cache: 'no-store',
          signal: request.signal,
          body: JSON.stringify({ ...proof, organization_ids: confirmed() }),
        }),
      )
      if (response.status === 409) onRefused()
      return response
    },
  }
}
