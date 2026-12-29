// SPDX-License-Identifier: Elastic-2.0

// Locale detection writes the default cookie on routes without a language prefix.
// Remember the original choice before that happens on a visit from an email.
export default defineNuxtPlugin({
  name: 'mail-locale',
  enforce: 'pre',
  setup() {
    const mailPage = /^\/account\/(deletion|confirm-email)\/?$/.test(location.pathname)
    return { provide: { mailLocale: mailPage ? readCookie('alert-board_locale') : undefined } }
  },
})
