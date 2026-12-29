// SPDX-License-Identifier: Elastic-2.0

import { get } from 'node:http'
import { apiOrigin, expect, test } from './fixtures.ts'

test('the app accepts only local request paths', async ({ baseURL }) => {
  const status = await new Promise<number | undefined>((resolve, reject) => {
    get(baseURL!, { path: `${apiOrigin}/v1/sign-in-methods` }, (response) => {
      response.resume()
      resolve(response.statusCode)
    }).on('error', reject)
  })
  expect(status).toBe(400)
})

test('the provider always returns to the configured app', async ({ request, baseURL }) => {
  const result = await request.get(`${apiOrigin}/authorize`, { maxRedirects: 0 })
  expect(result.status()).toBe(302)
  expect(result.headers().location).toBe(`${baseURL}/v1/oidc/sso/callback?state=x&code=y`)
})
