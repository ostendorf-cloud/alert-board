// SPDX-License-Identifier: Elastic-2.0

// The account routes of the mock API, with the answers of accounts-go: its problem format, a session
// cookie, a readable CSRF cookie, and a provider that the browser really travels to.
import { randomBytes } from 'node:crypto'
import type { IncomingMessage, ServerResponse } from 'node:http'
import { me, orgId, sharedOrgId } from './data.ts'

export const sessionCookie = 'alert-board_account'
export const csrfCookie = 'alert-board_csrf'
export const csrfValue = 'example-csrf'
const attemptId = '0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d99'
const pictureVersion = '0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d77'
const appOrigin = `http://127.0.0.1:${Number(process.env.E2E_APP_PORT ?? 4191)}`
const current = '/v1/accounts/current'

interface Accounts {
  name: string | null
  picture: Buffer | null
  password: string | null
  totp: boolean
  linked: string[]
  keys: { id: string; name: string; scope: string; created_at: string; updated_at: string }[]
  attempt: { kind: string; operation?: string; answer: 'ready' | 'refused' } | null
  /** What the provider answers next. */
  provider: 'ready' | 'refused'
  challenge: string | null
  /** What the last deletion sent. */
  mail: boolean
  pending: boolean
  unconfirmed: boolean
  blocked: boolean
  deletion: unknown
}
const fresh = (): Accounts => ({
  name: me.name ?? null,
  picture: null,
  password: null,
  totp: false,
  linked: ['person'],
  keys: [],
  attempt: null,
  provider: 'ready',
  challenge: null,
  mail: false,
  pending: false,
  unconfirmed: false,
  blocked: false,
  deletion: null,
})
let state = fresh()

/** Handles `POST /__mock/accounts-*`, and the reset. */
export function control(action: string) {
  if (action === 'reset') state = fresh()
  if (action === 'accounts-refuse') state.provider = 'refused'
  if (action === 'accounts-mail') state.mail = true
  if (action === 'accounts-pending') state.pending = state.mail = true
  if (action === 'accounts-unconfirmed') state.unconfirmed = state.mail = true
  if (action === 'accounts-blocked') state.blocked = true
  if (action === 'accounts-totp') state.totp = true
}
export const lastDeletion = () => state.deletion
export const displayName = () => state.name

const json = (response: ServerResponse, status: number, body?: unknown) => {
  const type = status >= 400 ? 'application/problem+json' : 'application/json'
  response.writeHead(status, body === undefined ? {} : { 'Content-Type': type })
  response.end(body === undefined ? undefined : JSON.stringify(body))
  return true
}
const refuse = (response: ServerResponse, status: number, code: string) =>
  json(response, status, { status, code, detail: code })

function startSession(response: ServerResponse) {
  response.setHeader('Set-Cookie', [
    `${sessionCookie}=1; Path=/; HttpOnly; SameSite=Lax`,
    `${csrfCookie}=${csrfValue}; Path=/; SameSite=Lax`,
  ])
}
function endSession(response: ServerResponse) {
  response.setHeader(
    'Set-Cookie',
    [sessionCookie, csrfCookie].map((name) => `${name}=; Path=/; Max-Age=0`),
  )
}

async function bytes(request: IncomingMessage): Promise<Buffer> {
  const chunks: Buffer[] = []
  for await (const chunk of request) chunks.push(chunk as Buffer)
  return Buffer.concat(chunks)
}

const page = (items: unknown[]) => ({ items, next_cursor: '' })
const profile = () => ({
  account_id: me.id,
  email: me.email,
  display_name: state.name,
  picture_version: state.picture ? pictureVersion : null,
})

/** Answers an account route and returns true, or returns false for every other path. */
export async function accounts(
  request: IncomingMessage,
  response: ServerResponse,
  url: URL,
  self: string,
): Promise<boolean> {
  const path = url.pathname
  const method = request.method ?? 'GET'
  const signedIn = !!request.headers.cookie?.includes(`${sessionCookie}=1`)
  const isAccount =
    /^\/v1\/(sign-in-methods|sessions|oidc|accounts|account-deletions|email-confirmations)(\/|$)/.test(
      path,
    ) || path === '/authorize'
  if (!isAccount) return false

  // The page of the provider. It sends the browser back at once.
  if (path === '/authorize') {
    response.writeHead(302, {
      Location: `${appOrigin}/v1/oidc/sso/callback?state=x&code=y`,
    })
    response.end()
    return true
  }
  if (path === '/v1/oidc/sso/callback') {
    response.writeHead(303, { Location: '/account/return' })
    response.end()
    return true
  }
  if (path === '/v1/sign-in-methods')
    return json(response, 200, {
      password: true,
      passkey: false,
      signup: false,
      signup_mode: 'closed',
      password_reset: false,
      email_sign_in: false,
      providers: [{ id: 'sso', display_name: 'Example Login', kind: 'keycloak' }],
    })

  const origin = request.headers.origin
  if (method !== 'GET' && !origin) return refuse(response, 403, 'forbidden')
  if (path === '/v1/email-confirmations/confirm') {
    state.unconfirmed = false
    return json(response, 204)
  }
  if (path.startsWith('/v1/account-deletions/')) {
    if (!state.pending) return refuse(response, 400, 'invalid')
    if (path.endsWith('/preview'))
      return json(response, 200, { email: 'reader@example.org', expires_at: '2030-01-01T12:00:00Z' })
    state.pending = false
    return json(response, 202, { status: 'accepted' })
  }
  const open =
    path === '/v1/sessions' || path === '/v1/sessions/oidc/start' || path === '/v1/sessions/complete'
  if (path !== '/v1/oidc/results' && !open) {
    if (!signedIn) return refuse(response, 401, 'unauthorized')
    if (method !== 'GET' && request.headers['x-csrf-token'] !== csrfValue)
      return refuse(response, 403, 'forbidden')
  }
  if (path === `${current}/profile/picture`) {
    state.picture = method === 'PUT' ? await bytes(request) : null
    return json(response, 200, profile())
  }
  if (path.startsWith(`/v1/accounts/${me.id}/pictures/`)) {
    if (!state.picture) return refuse(response, 404, 'missing')
    response.writeHead(200, { 'Content-Type': 'image/jpeg' }).end(state.picture)
    return true
  }
  const raw = await bytes(request)
  const input = (raw.length ? JSON.parse(raw.toString()) : {}) as Record<string, string | undefined>

  const start = (kind: string) => {
    state.attempt = { kind, operation: input['operation'], answer: state.provider }
    return json(response, 200, {
      attempt_id: attemptId,
      authorization_url: `${self}/authorize`,
    })
  }
  /** Whether the request proves who sends it: a fresh session, the password or a challenge. */
  const proven = () => {
    if (input['challenge']) {
      const right = input['challenge'] === state.challenge
      state.challenge = null
      return right
    }
    if (input['current_password']) return input['current_password'] === state.password
    // A deletion never goes by the age of the session alone.
    return path !== `${current}/deletion`
  }
  const guarded = (then: () => boolean) => {
    if (proven()) return then()
    return input['challenge'] || input['current_password']
      ? refuse(response, 401, 'unauthorized')
      : refuse(response, 403, 'fresh_authentication_required')
  }

  switch (`${method} ${path}`) {
    case 'POST /v1/sessions/oidc/start':
      return start('login')
    case `POST ${current}/oidc/start`:
      return guarded(() => start('link'))
    case `POST ${current}/credential-changes/oidc/start`:
      return start('credential')
    case `POST ${current}/deletion/oidc/start`:
      return start('deletion')
    case 'POST /v1/oidc/results': {
      const attempt = state.attempt
      state.attempt = null
      if (!attempt || input['attempt_id'] !== attemptId) return refuse(response, 410, 'oidc_stale')
      if (attempt.answer === 'refused') return refuse(response, 403, 'oidc_refused')
      if (attempt.kind === 'link') {
        state.linked.push('work')
        return json(response, 204)
      }
      if (attempt.kind === 'login' && !state.totp) {
        startSession(response)
        return json(response, 200, { id: me.id, email: me.email })
      }
      state.challenge = randomBytes(32).toString('base64url')
      return json(response, 202, {
        kind: attempt.kind,
        ...(attempt.operation ? { operation: attempt.operation } : {}),
        challenge: state.challenge,
        expires_at: new Date(Date.now() + 240_000).toISOString(),
      })
    }
    case 'POST /v1/sessions/complete':
      if (input['challenge'] !== state.challenge || input['totp_code'] !== '123456')
        return refuse(response, 401, 'unauthorized')
      startSession(response)
      return json(response, 200, { id: me.id, email: me.email })
    case 'POST /v1/sessions':
      if (!state.password || input['password'] !== state.password)
        return refuse(response, 401, 'unauthorized')
      startSession(response)
      return json(response, 200, { id: me.id, email: me.email })
    case 'GET /v1/sessions/current':
      return json(response, 200, { id: me.id, email: me.email })
    case 'DELETE /v1/sessions/current':
      endSession(response)
      return json(response, 204)
    case `GET ${current}/profile`:
      return json(response, 200, profile())
    case `PUT ${current}/profile`:
      state.name = input['display_name'] ?? null
      return json(response, 200, profile())
    case `GET ${current}/sign-in-methods`:
      return json(response, 200, {
        password_set: state.password !== null,
        totp_enabled: state.totp,
        recovery_codes_remaining: state.totp ? 10 : 0,
        identities: page(
          state.linked.map((subject) => ({
            provider: { id: 'sso', display_name: 'Example Login', kind: 'keycloak' },
            subject,
            email: me.email,
            linked_at: '2026-12-01T08:00:00Z',
            removable: state.linked.length > 1 || state.password !== null,
          })),
        ),
      })
    case `POST ${current}/password`:
      return guarded(() => {
        state.password = input['new_password'] ?? null
        endSession(response)
        return json(response, 204)
      })
    case `POST ${current}/totp-enrollments`:
      return guarded(() =>
        json(response, 200, {
          provisioning_uri: 'otpauth://totp/Alert%20Board:alex?secret=ABCDEFGHIJKLMNOPQRSTUVWXYZ234567',
          expires_at: new Date(Date.now() + 240_000).toISOString(),
        }),
      )
    case `POST ${current}/totp-enrollments/confirm`:
      if (input['totp_code'] !== '123456') return refuse(response, 400, 'invalid')
      state.totp = true
      return json(response, 200, { recovery_codes: ['abcde-23456', 'fghjk-34567'] })
    case `GET ${current}/api-keys`:
      return json(response, 200, page(state.keys))
    case `POST ${current}/api-keys`:
      return guarded(() => {
        if (input['scope'] !== 'read') return refuse(response, 400, 'invalid')
        const at = '2026-12-24T08:00:00Z'
        const key = {
          id: pictureVersion,
          name: input['name']!,
          scope: 'read',
          created_at: at,
          updated_at: at,
        }
        state.keys.push(key)
        return json(response, 201, { key, secret: 'abk_example-key' })
      })
    case `DELETE ${current}/api-keys/${pictureVersion}`:
      state.keys = []
      return json(response, 204)
    case `POST ${current}/oidc/unlink`:
      return guarded(() => {
        state.linked = state.linked.filter((subject) => subject !== input['subject'])
        return json(response, 204)
      })
    case `GET ${current}/deletion`:
      return json(response, 200, {
        pending: state.pending,
        email_confirmation_required: state.mail && !state.unconfirmed,
      })
    case `DELETE ${current}/deletion`:
      state.pending = false
      return json(response, 204)
    case `POST ${current}/email-confirmation`:
      return json(response, 202)
    case `POST ${current}/deletion`: {
      const ids = input['organization_ids'] as unknown
      if (!Array.isArray(ids)) return refuse(response, 400, 'invalid')
      if (ids.join() !== orgId)
        return json(response, 409, {
          status: 409,
          code: 'deletion_refused',
          reason: 'organizations_changed',
          detail: 'Changed',
        })
      return guarded(() => {
        state.deletion = {
          organization_ids: ids,
          proof: Object.keys(input).filter((k) => k !== 'organization_ids'),
        }
        state.pending = state.mail
        if (!state.mail) endSession(response)
        return json(response, 202, { status: state.mail ? 'confirmation_pending' : 'accepted' })
      })
    }
  }
  return refuse(response, 404, 'missing')
}

/** The two reads of the app about the account. */
export function appAccount(path: string): unknown {
  if (path === '/v1/me/deletion-impact')
    return {
      address_confirmation_required: state.unconfirmed,
      organizations: [
        {
          id: orgId,
          name: me.organizations[0]!.name,
          deleted: !state.blocked,
          blocking: state.blocked,
          other_members: state.blocked ? 1 : 0,
        },
        { id: sharedOrgId, name: 'Shared operations', deleted: false, blocking: false, other_members: 1 },
      ],
    }
  if (path === '/v1/me/export')
    return {
      id: me.id,
      email: me.email,
      created_at: '2026-12-01T08:00:00Z',
      identities: [],
      personal_keys: [],
      memberships: [],
    }
  return undefined
}
