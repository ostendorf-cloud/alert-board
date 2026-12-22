// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApiClient, toApiError } from '@alert-board/api-client'
import { errorMessageKey } from '../app/utils/error-key'

describe('toApiError', () => {
  it('keeps the problem of an answer', () => {
    const error = toApiError(400, { title: 'Bad name', status: 400 })
    expect(error).toBeInstanceOf(ApiError)
    expect(error.status).toBe(400)
    expect(error.message).toBe('Bad name')
    expect(error.problem?.status).toBe(400)
  })

  it('keeps only the status of a body that is no problem', () => {
    const error = toApiError(502, 'text')
    expect(error.problem).toBeNull()
    expect(error.status).toBe(502)
  })
})

describe('createApiClient', () => {
  it('calls the path of the contract below the address of the API', async () => {
    const fetchMock = vi.fn(async (_request: Request) => Response.json({ message: 'Hello, Ada!' }))
    const client = createApiClient('https://api.example.com/', {
      fetch: fetchMock as unknown as typeof fetch,
    })

    const { data } = await client.GET('/api/v1/hello', { params: { query: { name: 'Ada' } } })

    expect(data?.message).toBe('Hello, Ada!')
    expect(fetchMock.mock.calls[0]?.[0].url).toBe('https://api.example.com/api/v1/hello?name=Ada')
  })

  it('throws an ApiError for a failed answer', async () => {
    const fetchMock = async () =>
      new Response(JSON.stringify({ title: 'Bad name', status: 400 }), {
        status: 400,
        headers: { 'Content-Type': 'application/problem+json' },
      })
    const client = createApiClient('https://api.example.com', { fetch: fetchMock as unknown as typeof fetch })
    await expect(client.GET('/api/v1/hello')).rejects.toMatchObject({ status: 400, message: 'Bad name' })
  })
})

describe('errorMessageKey', () => {
  it('names a text for each kind of failure', () => {
    expect(errorMessageKey(new ApiError(400, 'x', null))).toBe('errors.invalidName')
    expect(errorMessageKey(new ApiError(500, 'x', null))).toBe('errors.server')
    expect(errorMessageKey(new TypeError('Failed to fetch'))).toBe('errors.network')
  })
})
