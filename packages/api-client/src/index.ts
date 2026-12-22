// SPDX-License-Identifier: Elastic-2.0

import createClient, { type Middleware } from 'openapi-fetch'
import type { components, paths } from './schema'

export type { components, paths }
export type Schemas = components['schemas']
export type Hello = Schemas['Hello']
export type Problem = Schemas['Problem']

/** Error thrown for every answer that is not successful. Carries the status and, when the API sent one, the problem. */
export class ApiError extends Error {
  readonly status: number
  readonly problem: Problem | null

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
}

/**
 * Builds the API client. `apiUrl` is the origin of the API from the runtime settings, empty for
 * the origin of the page. The paths of the contract start with `/api/v1`. The client throws an
 * `ApiError` for every answer that is not successful.
 */
export function createApiClient(apiUrl: string, options: ClientOptions = {}) {
  const client = createClient<paths>({
    baseUrl: trimSlashes(apiUrl),
    ...(options.fetch ? { fetch: options.fetch } : {}),
  })
  const throwOnProblem: Middleware = {
    async onResponse({ response }) {
      if (response.ok) return undefined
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
