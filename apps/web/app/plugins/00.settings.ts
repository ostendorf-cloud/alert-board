// SPDX-License-Identifier: Elastic-2.0

import { createApiClient } from '@alert-board/api-client'

// Loads /config.json before the app starts and builds the API client from it.
export default defineNuxtPlugin({
  name: 'alert-board-settings',
  async setup() {
    let settings: RuntimeSettings
    try {
      settings = await loadSettings(fetch, useRuntimeConfig().app.baseURL)
    } catch (error) {
      throw createError({
        fatal: true,
        statusCode: 500,
        statusMessage: 'settings',
        message: error instanceof Error ? error.message : String(error),
      })
    }
    return { provide: { settings, api: createApiClient(settings.api_url) } }
  },
})
