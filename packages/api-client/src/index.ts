// SPDX-License-Identifier: Elastic-2.0

import createClient, { type Middleware } from 'openapi-fetch'
import type { components, paths } from './schema'

export type { components, paths }
export type Schemas = components['schemas']
export type Problem = Schemas['Problem']
export type ErrorCode = Problem['code']
export type Me = Schemas['Me']
export type Organization = Schemas['Organization']
export type AffectedOrganization = Schemas['AffectedOrganization']
export type AccountExport = Schemas['AccountExport']
export type Alert = Schemas['Alert']
export type AlertDetail = Schemas['AlertDetail']
export type Episode = Schemas['Episode']
export type Target = Schemas['Target']
export type Ticket = Schemas['Ticket']
export type Source = Schemas['Source']
export type SourceSecret = Schemas['SourceSecret']
export type SourceKind = Schemas['SourceKind']
export type Heartbeat = Schemas['Heartbeat']
export type HeartbeatSecret = Schemas['HeartbeatSecret']
export type Channel = Schemas['Channel']
export type Token = Schemas['Token']
export type TokenSecret = Schemas['TokenSecret']
export type Severity = Schemas['Severity']
export type AlertState = Schemas['AlertState']
export type HeartbeatState = Schemas['HeartbeatState']
export type Ending = Schemas['Ending']
export type Language = Schemas['Language']

// The values of the enums of the contract. `satisfies` fails the type check when one is wrong.
export const severities = ['critical', 'warning', 'info', 'unknown'] as const satisfies readonly Severity[]
export const alertStates = ['open', 'resolved', 'stale'] as const satisfies readonly AlertState[]
export const heartbeatStates = [
  'waiting',
  'up',
  'down',
  'paused',
] as const satisfies readonly HeartbeatState[]
export const endings = ['resolved', 'manual', 'stale', 'removed'] as const satisfies readonly Ending[]
export const sourceKinds = [
  'alertmanager',
  'uptime_kuma',
  'opsgenie',
] as const satisfies readonly SourceKind[]

/** Error thrown for every answer that is not successful. Carries the status and, when the API sent one, the problem. */
export class ApiError extends Error {
  readonly status: number
  readonly problem: Problem | null

  /** The stable name of the error, or null when the API sent no problem. */
  get code(): ErrorCode | null {
    return this.problem?.code ?? null
  }

  constructor(status: number, message: string, problem: Problem | null) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.problem = problem
  }
}

function isProblem(value: unknown): value is Problem {
  if (typeof value !== 'object' || value === null) return false
  const v = value as Record<string, unknown>
  return typeof v.title === 'string' && typeof v.status === 'number'
}

/** Maps a failed response body to a typed error. A body that is no problem keeps only the status. */
export function toApiError(status: number, body: unknown): ApiError {
  if (isProblem(body)) return new ApiError(status, body.title, body)
  return new ApiError(status, `Request failed with status ${status}`, null)
}

function trimSlashes(value: string): string {
  let end = value.length
  while (end > 0 && value[end - 1] === '/') end -= 1
  return value.slice(0, end)
}

export interface ClientOptions {
  /** Replaces the global `fetch`, for tests. */
  fetch?: typeof fetch
  /** Returns the value that a writing request repeats in `X-CSRF-Token`. */
  csrf?: () => string | undefined
  /** Called for an answer that says the session is missing. */
  onUnauthenticated?: () => void
}

/**
 * Builds the API client. `apiUrl` is the origin of the API, empty for the origin of the page. The
 * paths of the contract start with `/v1`. Requests carry the session cookie. The client throws an `ApiError` for every answer
 * that is not successful.
 */
export function createApiClient(apiUrl: string, options: ClientOptions = {}) {
  const client = createClient<paths>({
    baseUrl: trimSlashes(apiUrl),
    credentials: 'include',
    ...(options.fetch ? { fetch: options.fetch } : {}),
  })
  const prove: Middleware = {
    onRequest({ request }) {
      const value = request.method === 'GET' ? undefined : options.csrf?.()
      if (value) request.headers.set('X-CSRF-Token', value)
      return request
    },
  }
  client.use(prove)
  const throwOnProblem: Middleware = {
    async onResponse({ response }) {
      if (response.ok) return undefined
      if (response.status === 401) options.onUnauthenticated?.()
      let body: unknown = null
      try {
        body = await response.clone().json()
      } catch {
        body = null
      }
      throw toApiError(response.status, body)
    },
  }
  client.use(throwOnProblem)
  return client
}

export type ApiClient = ReturnType<typeof createApiClient>
