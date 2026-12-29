// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it, vi } from 'vitest'
import { createApiClient } from '@alert-board/api-client'
import { csrfCookie, readCookie, withConfirmedDeletion } from '../app/utils/account-config'

describe('the CSRF cookie', () => {
  it('has the prefix on HTTPS only', () => {
    expect(csrfCookie('https:')).toBe('__Host-alert-board_csrf')
    expect(csrfCookie('http:')).toBe('alert-board_csrf')
  })

  it('is found by its whole name and keeps an equals sign in its value', () => {
    const all = 'x-alert-board_csrf=no; alert-board_csrf=a=b; other=1'
    expect(readCookie('alert-board_csrf', all)).toBe('a=b')
    expect(readCookie('board_csrf', all)).toBeUndefined()
  })

  it('goes with a writing request and not with a read', async () => {
    const sent: Request[] = []
    const client = createApiClient('https://board.example.com', {
      csrf: () => 'value',
      fetch: (async (request: Request) => {
        sent.push(request)
        return Response.json({})
      }) as typeof fetch,
    })
    await client.GET('/v1/me')
    await client.DELETE('/v1/organizations/{organization_id}/sources/{source_id}', {
      params: { path: { organization_id: 'a', source_id: 'b' } },
    })
    expect(sent.map((request) => request.headers.get('X-CSRF-Token'))).toEqual([null, 'value'])
  })
})

describe('withConfirmedDeletion', () => {
  const config = { mount: '/', csrfCookie: 'c', providerReturnPath: '/account/return' }
  const deletion = 'https://board.example.com/v1/accounts/current/deletion'

  it('adds the confirmed organizations to the deletion only', async () => {
    const bodies: unknown[] = []
    const send = async (request: Request) => {
      bodies.push(await request.json())
      return new Response(null, { status: 202 })
    }
    const wrapped = withConfirmedDeletion({ ...config, fetch: send }, () => ['one'], vi.fn())
    for (const url of [deletion, `${deletion}/oidc/start`]) {
      await wrapped.fetch!(new Request(url, { method: 'POST', body: '{"challenge":"x"}' }))
    }
    expect(bodies).toEqual([{ challenge: 'x', organization_ids: ['one'] }, { challenge: 'x' }])
  })

  it('reports a list that changed', async () => {
    const refused = vi.fn()
    const send = async () => new Response(null, { status: 409 })
    const wrapped = withConfirmedDeletion({ ...config, fetch: send }, () => [], refused)
    const response = await wrapped.fetch!(new Request(deletion, { method: 'POST', body: '{}' }))
    expect(response.status).toBe(409)
    expect(refused).toHaveBeenCalledOnce()
  })

  it('leaves mail links and withdrawal outside the organization proof', async () => {
    const confirmed = vi.fn(() => ['one'])
    const refused = vi.fn()
    const send = vi.fn(
      async (request: Request) => new Response(null, { status: request.method === 'DELETE' ? 204 : 202 }),
    )
    const wrapped = withConfirmedDeletion({ ...config, fetch: send }, confirmed, refused)
    for (const request of [
      new Request(deletion, { method: 'DELETE' }),
      new Request('https://board.example.com/v1/account-deletions/confirm', { method: 'POST', body: '{}' }),
    ]) {
      await wrapped.fetch!(request)
      expect(send).toHaveBeenLastCalledWith(request)
    }
    expect(confirmed).not.toHaveBeenCalled()
    expect(refused).not.toHaveBeenCalled()
  })
})
