// SPDX-License-Identifier: Elastic-2.0

export function rememberBoard(id: string) {
  useState('board-position', () => ({ id: '', top: 0 })).value = { id, top: window.scrollY }
}

export function useBoardPosition() {
  const position = useState('board-position', () => ({ id: '', top: 0 }))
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
