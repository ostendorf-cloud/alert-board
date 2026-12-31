<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { useAccounts } from '#ui/accounts'
import { CircleCheck } from '@lucide/vue'

definePageMeta({ layout: 'blank' })

const { t, locale } = useI18n()
const session = useSessionStore()
const labels = useAccountLabels()
const { $accounts } = useNuxtApp()
const localePath = useLocalePath()
const error = useState<string>('providerError')
const state = useAccounts(
  { ...$accounts, returnTo: localePath('/') },
  () => labels.value,
  undefined,
  undefined,
  undefined,
  () => locale.value,
)
watch(
  () => state.selected,
  (command) => {
    if (command) error.value = ''
    if (command?.action === 'provider') sessionStorage.setItem(returnLanguageKey, locale.value)
  },
  { flush: 'sync' },
)
watch(
  () => state.snapshot?.account,
  async (account) => {
    if (!account) return
    session.deleted = false
    session.clear()
    await navigateTo(localePath('/'), { replace: true })
  },
)
onUnmounted(() => {
  error.value = ''
})
useHead({ title: () => t('signIn.title') })
</script>

<template>
  <CustomPageFrame kind="full">
    <div class="grid justify-items-center gap-6">
      <p v-if="error" role="alert" class="max-w-prose">{{ error }}</p>
      <UiAlert v-if="session.deleted" role="status">
        <CircleCheck />
        <UiAlertDescription>{{ t('accounts.accepted') }}</UiAlertDescription>
      </UiAlert>
      <CustomSignIn primary :heading="t('signIn.title')" :state="state" :labels="labels" />
      <LegalLinks />
    </div>
  </CustomPageFrame>
</template>
