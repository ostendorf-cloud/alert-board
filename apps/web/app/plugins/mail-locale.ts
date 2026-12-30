// SPDX-License-Identifier: Elastic-2.0

// Locale detection writes the default cookie on routes without a language prefix.
export default defineNuxtPlugin({
  name: 'mail-locale',
  enforce: 'pre',
  setup() {
    return { provide: { landingLocale: readCookie('alert-board_locale') } }
  },
})
