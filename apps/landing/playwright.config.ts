// SPDX-License-Identifier: Elastic-2.0

import { defineConfig, devices } from '@playwright/test'

const port = 4192
// The same build on a server without a single optional address and without an operator: every element the file server can
// remove is gone.
const emptyPort = 4193

const server = (listen: number, env: Record<string, string> = {}) => ({
  command: 'node e2e/static-server.ts',
  url: `http://127.0.0.1:${listen}/en-US`,
  reuseExistingServer: false,
  env: { E2E_LANDING_PORT: String(listen), ...env },
})

// The suite runs the build of the image. `task check:landing-e2e` builds first.
export default defineConfig({
  testDir: 'e2e',
  testMatch: '**/*.spec.ts',
  fullyParallel: true,
  retries: 0,
  reporter: [['list']],
  use: { baseURL: `http://127.0.0.1:${port}`, locale: 'en-US', trace: 'off' },
  projects: [
    { name: 'chromium', testIgnore: '**/empty.spec.ts', use: { ...devices['Desktop Chrome'] } },
    {
      name: 'empty',
      testMatch: '**/empty.spec.ts',
      use: { ...devices['Desktop Chrome'], baseURL: `http://127.0.0.1:${emptyPort}` },
    },
  ],
  webServer: [server(port), server(emptyPort, { E2E_LANDING_EMPTY: '1' })],
})
