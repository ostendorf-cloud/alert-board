// SPDX-License-Identifier: Elastic-2.0

import { test as base } from '@playwright/test'
import { serveExport } from './static-server.ts'

export interface SiteOptions {
  /** The base path of the site, without a trailing slash. Empty at the root of a host. */
  basePath: string
}

export const test = base.extend<object, SiteOptions & { origin: string }>({
  basePath: ['', { option: true, scope: 'worker' }],
  origin: [
    async ({ basePath }, use) => {
      const server = await serveExport(basePath)
      await use(server.origin)
      await server.close()
    },
    { scope: 'worker' },
  ],
  baseURL: async ({ origin }, use) => use(origin),
})
