// SPDX-License-Identifier: Elastic-2.0

// Keeps the navigation in the language of the page after a switch of the language. The sidebar, the
// breadcrumb and the links to the neighbor pages share it.
//
// Duxt 0.29 (useDuxtNavigation) names its data by the language, and reads which collections to query
// from a shared state. On a switch Nuxt sees the new name at once and runs the query, and only then
// does Duxt write the new collections into the state. The titles of the old language then end up
// under the name of the new one. So the query runs again when the state changes, and Nuxt drops the
// answer of the first one. Remove this when the test of the language switch passes without it.
export default defineNuxtPlugin({
  name: 'navigation-language',
  setup(nuxtApp) {
    const source = useState<unknown>('duxt-navigation-source')
    // Every part of the page writes the state, mostly with the same content.
    watch(
      () => JSON.stringify(source.value),
      (_now, before) => {
        if (before === undefined) return
        const keys = Object.keys(nuxtApp._asyncData).filter((key) => key.startsWith('duxt-navigation-'))
        void nuxtApp.runWithContext(() => refreshNuxtData(keys))
      },
    )
  },
})
