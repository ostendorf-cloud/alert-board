// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApiClient, toApiError } from '@alert-board/api-client'
import { errorMessageKey } from '../app/utils/errors'

describe('toApiError', () => {
  it('keeps the problem of an answer', () => {
    const error = toApiError(400, { title: 'Bad name', status: 400, code: 'invalid_request' })
    expect(error).toBeInstanceOf(ApiError)
    expect(error.status).toBe(400)
    expect(error.message).toBe('Bad name')
    expect(error.code).toBe('invalid_request')
  })

  it('keeps only the status of a body that is no problem', () => {
    const error = toApiError(502, 'text')
    expect(error.problem).toBeNull()
    expect(error.status).toBe(502)
  })
})

describe('createApiClient', () => {
  it('calls the path of the contract with the session cookie', async () => {
    const fetchMock = vi.fn(async (_request: Request) => Response.json({ id: 'a', organizations: [] }))
    const client = createApiClient('https://api.example.com/', {
      fetch: fetchMock as unknown as typeof fetch,
    })

    await client.GET('/v1/me')

    const request = fetchMock.mock.calls[0]![0]
    expect(request.url).toBe('https://api.example.com/v1/me')
    expect(request.credentials).toBe('include')
  })

  it('throws an ApiError and reports a missing session', async () => {
    const fetchMock = async () =>
      new Response(JSON.stringify({ title: 'Sign in', status: 401, code: 'unauthenticated' }), {
        status: 401,
        headers: { 'Content-Type': 'application/problem+json' },
      })
    const onUnauthenticated = vi.fn()
    const client = createApiClient('https://api.example.com', {
      fetch: fetchMock as unknown as typeof fetch,
      onUnauthenticated,
    })

    await expect(client.GET('/v1/me')).rejects.toMatchObject({ status: 401, code: 'unauthenticated' })
    expect(onUnauthenticated).toHaveBeenCalledOnce()
  })
})

describe('errorMessageKey', () => {
  it('names a text for each kind of failure', () => {
    const error = (code: string) => new ApiError(400, 'x', { title: 'x', status: 400, code } as never)
    expect(errorMessageKey(error('channel_failed'))).toBe('errors.code.channelFailed')
    expect(errorMessageKey(new ApiError(502, 'x', null))).toBe('errors.code.server')
    expect(errorMessageKey(new TypeError('Failed to fetch'))).toBe('errors.network')
  })
})
