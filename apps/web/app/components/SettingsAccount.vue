<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Download } from '@lucide/vue'

const { t } = useI18n()
const session = useSessionStore()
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
  <UiCard>
    <UiCardHeader>
      <h2 class="leading-none font-semibold">{{ t('settings.account.title') }}</h2>
      <UiCardDescription>{{ t('settings.account.text') }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="grid min-w-0 gap-6">
      <dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[10rem_1fr]">
        <dt class="text-muted-foreground">{{ t('settings.account.email') }}</dt>
        <dd class="break-words">{{ session.me?.email || t('settings.account.none') }}</dd>
        <dt class="text-muted-foreground">{{ t('settings.account.organization') }}</dt>
        <dd class="break-words">{{ session.organization?.name }}</dd>
        <dt class="text-muted-foreground">{{ t('settings.account.organizationId') }}</dt>
        <dd class="break-all">{{ session.organization?.id }}</dd>
      </dl>
      <AccountPanel mode="settings" />
      <section class="grid min-w-0 gap-3" aria-labelledby="account-export">
        <h3 id="account-export" class="font-medium">{{ t('settings.account.export.title') }}</h3>
        <p class="text-sm text-muted-foreground">{{ t('settings.account.export.text') }}</p>
        <div>
          <UiButton
            variant="outline"
            class="max-md:h-11"
            :disabled="exportAccount.isLoading.value"
            @click="save"
          >
            <Download aria-hidden="true" />
            {{ t('settings.account.export.action') }}
          </UiButton>
        </div>
      </section>
    </UiCardContent>
  </UiCard>
</template>
