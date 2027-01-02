<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// A dialog that asks before something that cannot be taken back, and names what is lost.
// It closes itself when the person chooses. The parent sends the request.
withDefaults(
  defineProps<{ title: string; description: string; confirmLabel: string; destructive?: boolean }>(),
  { destructive: true },
)
const emit = defineEmits<{ confirm: [] }>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()

// The focus returns to the button that opened the dialog. When the answer of the server takes that
// button away, the focus goes to the heading of the page or the panel, so that it is not lost.
let opener: Element | null = null
let panel: Element | null = null
let observer: MutationObserver | undefined
const stop = () => observer?.disconnect()
watch(
  open,
  (value) => {
    if (!value) return
    stop()
    opener = document.activeElement
    panel = opener?.closest('[role="dialog"]') ?? null
  },
  { flush: 'sync' },
)
onScopeDispose(stop)
function keepFocus() {
  observer = new MutationObserver(() => {
    if (opener?.isConnected !== false) return
    stop()
    if (document.activeElement === document.body) focusRemaining()
  })
  observer.observe(document.body, { childList: true, subtree: true })
}
function focusRemaining() {
  // A panel that closes returns the focus itself.
  if (panel?.isConnected !== false) focusHeading(panel ?? undefined)
}
// The answer can also arrive while the dialog still closes.
function returnFocus(event: Event) {
  if (opener?.isConnected !== false) return
  event.preventDefault()
  focusRemaining()
}

// The parent hears the choice before the dialog closes, so that it still knows what it is about.
function confirm() {
  keepFocus()
  emit('confirm')
  open.value = false
}
</script>

<template>
  <UiAlertDialog v-model:open="open">
    <UiAlertDialogContent @close-auto-focus="returnFocus">
      <UiAlertDialogHeader>
        <UiAlertDialogTitle>{{ title }}</UiAlertDialogTitle>
        <UiAlertDialogDescription>{{ description }}</UiAlertDialogDescription>
      </UiAlertDialogHeader>
      <UiAlertDialogFooter>
        <UiAlertDialogCancel>{{ t('dialog.cancel') }}</UiAlertDialogCancel>
        <UiButton :variant="destructive ? 'destructive' : 'default'" @click="confirm">
          {{ confirmLabel }}
        </UiButton>
      </UiAlertDialogFooter>
    </UiAlertDialogContent>
  </UiAlertDialog>
</template>
