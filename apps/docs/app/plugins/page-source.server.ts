// SPDX-License-Identifier: Elastic-2.0

// Keeps the Markdown source of a page out of its payload. The layer only checks that the source is
// there, and its copy button fetches the exported Markdown file. So a marker is enough, and the
// static export does not hold every source a second time.
export default defineNuxtPlugin({
  name: 'page-source',
  setup(nuxtApp) {
    nuxtApp.hook('app:rendered', () => {
      for (const entry of Object.values(nuxtApp.payload.data)) {
        const page = (entry as { page?: { rawbody?: unknown } } | null | undefined)?.page
        if (page?.rawbody) page.rawbody = '-'
      }
    })
  },
})
