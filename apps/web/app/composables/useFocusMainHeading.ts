// SPDX-License-Identifier: Elastic-2.0

/** Moves the focus to a heading, the main one by default, when the element that had it goes away. */
export function focusHeading(within: ParentNode | null = document.querySelector('main')) {
  const heading = within?.querySelector<HTMLElement>('h1, h2')
  if (!heading) return
  heading.tabIndex = -1
  heading.focus({ preventScroll: true })
}

/** After a navigation to another page, focus moves to the main heading. */
export function useFocusMainHeading() {
  const route = useRoute()
  watch(
    () => route.path,
    async () => {
      await nextTick()
      focusHeading()
    },
  )
}
