<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const route = useRoute()
const localePath = useLocalePath()
const router = useRouter()
const { t } = useI18n()
function close() {
  void router.replace(localePath({ path: '/', query: route.query }))
}
// The heading is there while the alert still loads, so the focus stays when the content arrives.
function focusHeading(event: Event) {
  event.preventDefault()
  ;(event.target as HTMLElement).querySelector('h1')?.focus()
}
</script>
<template>
  <AlertBoard>
    <template #default="{ members, refresh, judged }">
      <UiSheet
        :open="true"
        @update:open="
          (value) => {
            if (!value) close()
          }
        "
      >
        <CustomSheetContent
          :close-label="t('alert.back')"
          class="w-full gap-5 bg-card overflow-y-auto p-6 sm:max-w-[560px]"
          @open-auto-focus="focusHeading"
          @close-auto-focus.prevent
        >
          <AlertPanel :key="route.path" :members="members" :refresh="refresh" :judged="judged" />
        </CustomSheetContent>
      </UiSheet>
    </template>
  </AlertBoard>
</template>
