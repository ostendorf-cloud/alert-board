// SPDX-License-Identifier: Elastic-2.0

import { defineConfig, devices } from '@playwright/test'
import type { SiteOptions } from './tests/e2e/test.ts'

// The suite reads the build of the image. `task check:docs-e2e` builds first. Every worker starts a
// server of its own on a free port (tests/e2e/test.ts).
export default defineConfig<object, SiteOptions>({
  testDir: 'tests/e2e',
  testMatch: '**/*.spec.ts',
  fullyParallel: true,
  retries: 0,
  // Five round trips take longer on a small runner than the default of 30 seconds allows.
  timeout: 60_000,
  reporter: [['list']],
  use: { ...devices['Desktop Chrome'], locale: 'en-US', trace: 'off' },
  // The same export at the root of a host and below a path, as static-server can serve it.
  projects: [
    { name: 'root', use: { basePath: '' } },
    { name: 'below-a-path', use: { basePath: '/manual' } },
  ],
})
