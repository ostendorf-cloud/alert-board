<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { takeProviderReturn } from '#ui/accounts'

// The provider sends the browser here, at an address without a locale. The page fetches the outcome
// of the sign-in and goes back to where it started.
definePageMeta({ layout: 'blank', i18n: false })
const { $accounts, $landingLocale } = useNuxtApp()
const session = useSessionStore()
// The outcome can be another person. Nothing of the one before stays.
session.clear()
const { t, locales, setLocale } = useI18n()
const localePath = useLocalePath()
const router = useRouter()
// The address names no language, so the page takes the one of the page before.
const error = useState<string>('providerError')
const kept = takeReturnLanguage(sessionStorage) ?? $landingLocale
const language = locales.value.find((item) => item.code === kept)
if (language) await setLocale(language.code)
const handoff = await takeProviderReturn(router, $accounts)
useHead({ title: () => t('signIn.title') })
if (!handoff) {
  error.value = t('accounts.nothingToFinish')
  await navigateTo(localePath('/sign-in'), { replace: true })
}
</script>
<template>
  <CustomPageFrame kind="full"
    ><AccountPanel v-if="handoff" mode="return" :handoff="handoff"
  /></CustomPageFrame>
</template>
