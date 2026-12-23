// SPDX-License-Identifier: Elastic-2.0

import { defineConfig, devices } from '@playwright/test'

// The suite runs the build of the image. `task check:landing-e2e` builds first.
export default defineConfig({
  testDir: 'e2e',
  testMatch: '**/*.spec.ts',
  fullyParallel: true,
  retries: 0,
  reporter: [['list']],
  use: { baseURL: 'http://127.0.0.1:4192', locale: 'en-US', trace: 'off' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: 'node e2e/static-server.ts',
    url: 'http://127.0.0.1:4192/en-US',
    reuseExistingServer: false,
  },
})
