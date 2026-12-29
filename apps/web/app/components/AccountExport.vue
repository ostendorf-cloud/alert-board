<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Download } from '@lucide/vue'
const { t } = useI18n()
const notify = useNotify()
const exportAccount = useExportAccount()

async function save() {
  try {
    await exportAccount.mutateAsync()
  } catch (error) {
    notify.failure(error)
  }
}
</script>

<template>
  <UiButton
    type="button"
    variant="outline"
    class="max-md:h-11"
    :disabled="exportAccount.isLoading.value"
    @click="save"
  >
    <Download aria-hidden="true" />
    {{ t('settings.account.export.action') }}
  </UiButton>
</template>
