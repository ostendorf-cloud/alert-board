// SPDX-License-Identifier: Elastic-2.0

export function useBoardPosition() {
  return useState('board-position', () => ({ id: '', top: 0 }))
}

export function useRestoreBoard() {
  const position = useBoardPosition()
  onMounted(() => {
    const { id, top } = position.value
    if (!id) return
    requestAnimationFrame(() => {
      window.scrollTo(0, top)
      document.getElementById('alert-' + id)?.focus({ preventScroll: true })
    })
    position.value = { id: '', top: 0 }
  })
}
