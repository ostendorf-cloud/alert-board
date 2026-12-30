<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank', i18n: false })
const { link, ready } = useMailLink('deletion')
const { t } = useI18n()
const labels = useAccountLabels()
const session = useSessionStore()
const { $accounts } = useNuxtApp()
useHead({ title: () => labels.value.deletion })
async function deleted() {
  await session.refresh()
  if (!session.me) session.clear()
}
</script>
<template>
  <CustomPageFrame kind="reading">
    <CustomAccountDeletionPage
      v-if="ready"
      :config="$accounts"
      :link="link"
      :labels="labels"
      :consequences="t('accounts.delete.consequences')"
      @deleted="deleted"
    />
  </CustomPageFrame>
</template>
