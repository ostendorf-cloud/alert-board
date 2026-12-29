// SPDX-License-Identifier: Elastic-2.0

import { createServer } from 'node:net'
import { defineConfig, devices } from '@playwright/test'

function freePort(): Promise<string> {
  return new Promise((resolve, reject) => {
    const server = createServer()
    server.once('error', reject)
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address() as { port: number }
      server.close(() => resolve(String(port)))
    })
  })
}

// Free ports, chosen once per run, so that several runs do not meet. The workers and the test
// servers read them from the environment.
process.env.E2E_APP_PORT ??= await freePort()
process.env.E2E_API_PORT ??= await freePort()
const app = `http://127.0.0.1:${process.env.E2E_APP_PORT}`
const api = `http://127.0.0.1:${process.env.E2E_API_PORT}`

// The suite runs the static build against a small mock API. `task check:web-e2e` builds first.
export default defineConfig({
  testDir: 'e2e',
  testMatch: '**/*.spec.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: app,
    locale: 'en-US',
    trace: 'off',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    { command: 'node e2e/mock-api.ts', url: `${api}/health`, reuseExistingServer: false },
    {
      command: 'node e2e/static-server.ts',
      url: `${app}/config.json`,
      reuseExistingServer: false,
    },
  ],
})
