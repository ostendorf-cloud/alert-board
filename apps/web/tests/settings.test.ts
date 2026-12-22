// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import { loadSettings, parseSettings } from '../app/utils/runtime-settings'

describe('parseSettings', () => {
  it('reads the origin of the API and drops a trailing slash', () => {
    expect(parseSettings({ api_url: 'https://api.example.com/some/path/' })).toEqual({
      api_url: 'https://api.example.com/some/path',
    })
  })

  it.each([null, 'text', {}, { api_url: '' }, { api_url: 'not a url' }, { api_url: 'ftp://x.test' }])(
    'refuses %j',
    (value) => {
      expect(() => parseSettings(value)).toThrow()
    },
  )
})

describe('loadSettings', () => {
  it('reads config.json below the base path without a cache', async () => {
    const calls: [string, RequestInit | undefined][] = []
    const fetchMock = (async (url: string, init?: RequestInit) => {
      calls.push([url, init])
      return Response.json({ api_url: 'https://api.example.com' })
    }) as unknown as typeof fetch
    expect(await loadSettings(fetchMock, '/app/')).toEqual({ api_url: 'https://api.example.com' })
    expect(calls).toEqual([['/app/config.json', { cache: 'no-store' }]])
  })

  it('fails when the file is not there', async () => {
    const fetchMock = (async () => new Response('', { status: 404 })) as unknown as typeof fetch
    await expect(loadSettings(fetchMock)).rejects.toThrow('status 404')
  })
})
