<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { takeProviderReturn } from '#ui/accounts'

// The provider sends the browser here, at an address without a locale. The page fetches the outcome
// of the sign-in and goes back to where it started.
definePageMeta({ layout: 'blank', i18n: false })
const { $accounts } = useNuxtApp()
const session = useSessionStore()
// The outcome can be another person. Nothing of the one before stays.
session.clear()
const { t, locales, setLocale } = useI18n()
const localePath = useLocalePath()
const router = useRouter()
// The address names no language, so the page takes the one of the page before.
const kept = sessionStorage.getItem(returnLanguageKey)
sessionStorage.removeItem(returnLanguageKey)
const language = locales.value.find((item) => item.code === kept)
if (language) await setLocale(language.code)
const handoff = await takeProviderReturn(router, $accounts)
useHead({ title: () => t('accounts.verify') })
</script>

<template>
  <section class="flex flex-col gap-6">
    <h1 tabindex="-1" class="text-xl font-semibold outline-none">{{ t('accounts.verify') }}</h1>
    <AccountPanel v-if="handoff" mode="return" :handoff="handoff" />
    <template v-else>
      <p class="text-muted-foreground">{{ t('accounts.nothingToFinish') }}</p>
      <div>
        <UiButton as-child class="max-md:h-11">
          <NuxtLink :to="localePath('/sign-in')">{{ t('signIn.title') }}</NuxtLink>
        </UiButton>
      </div>
    </template>
  </section>
</template>
