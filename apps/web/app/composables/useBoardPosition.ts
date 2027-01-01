// SPDX-License-Identifier: Elastic-2.0

const initial = () => ({ id: '', top: 0, pages: 5 })

export function useBoardPosition() {
  return useState('board-position', initial)
}

export function useRestoreBoard(status: Ref<ViewStatus>) {
  const position = useBoardPosition()
  const { id, top } = position.value
  if (!id) return
  onMounted(() => {
    watchEffect(
      (onCleanup) => {
        if (status.value === 'loading' || status.value === 'error' || position.value.id !== id) return
        const frame = requestAnimationFrame(() => {
          const link = document.getElementById('alert-' + id)
          const section = link?.closest('details')
          if (section) section.open = true
          window.scrollTo(0, top)
          link?.scrollIntoView({ block: 'nearest' })
          link?.focus({ preventScroll: true })
          position.value = initial()
        })
        onCleanup(() => cancelAnimationFrame(frame))
      },
      { flush: 'post' },
    )
  })
}
