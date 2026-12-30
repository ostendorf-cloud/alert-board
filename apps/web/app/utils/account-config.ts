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

/** How the account pages of the UI library reach the API: at the address of the app itself. */
export function accountConfig(): AccountConfig {
  return {
    mount: '/',
    csrfCookie: csrfCookie(),
    providerReturnPath,
  }
}

/** Adds the organizations that the person confirmed to the last request of a deletion. */
export function withConfirmedDeletion(
  config: AccountConfig,
  confirmed: () => string[],
  onRefused: () => void,
  onAccepted?: () => void,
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
      // The return page can unmount before the UI announces the result.
      if (response.status === 202 && onAccepted) {
        const result: unknown = await response.clone().json()
        if (result && typeof result === 'object' && 'status' in result && result.status === 'accepted')
          onAccepted()
      }
      return response
    },
  }
}

export function isMailPage(path: string) {
  return /^\/account\/(deletion|confirm-email)\/?$/.test(path)
}

export function takeReturnLanguage(storage: Pick<Storage, 'getItem' | 'removeItem'>) {
  const language = storage.getItem(returnLanguageKey)
  storage.removeItem(returnLanguageKey)
  return language
}
