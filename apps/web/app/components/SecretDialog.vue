<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// Shows a secret that the API returns only once. A click next to the dialog does not close it.
defineProps<{ title: string; description: string }>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
</script>

<template>
  <UiDialog v-model:open="open">
    <CustomDialogContent
      :close-label="t('dialog.close')"
      class="max-h-dvh overflow-y-auto sm:max-w-2xl"
      @interact-outside="$event.preventDefault()"
    >
      <UiDialogHeader>
        <UiDialogTitle>{{ title }}</UiDialogTitle>
        <UiDialogDescription>{{ description }}</UiDialogDescription>
      </UiDialogHeader>
      <div class="flex min-w-0 flex-col gap-5">
        <slot />
      </div>
      <UiDialogFooter>
        <UiButton @click="open = false">{{ t('dialog.done') }}</UiButton>
      </UiDialogFooter>
    </CustomDialogContent>
  </UiDialog>
</template>
