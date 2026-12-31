<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const route = useRoute()
const localePath = useLocalePath()
const router = useRouter()
const { t } = useI18n()
function close() {
  void router.replace(localePath({ path: '/', query: route.query }))
}
</script>
<template>
  <AlertBoard>
    <template #default="{ members, refresh }">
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
          class="w-full gap-5 overflow-y-auto p-6 sm:max-w-[560px]"
          @close-auto-focus.prevent
        >
          <AlertPanel :key="route.path" :members="members" :refresh="refresh" />
        </CustomSheetContent>
      </UiSheet>
    </template>
  </AlertBoard>
</template>
