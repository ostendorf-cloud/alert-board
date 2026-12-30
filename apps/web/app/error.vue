<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { NuxtError } from '#app'
import { productName } from '../shared/product'

// Shown when the app cannot start: no valid /config.json. Any other error is a page that does not exist.
// The page has no shell, so language and color mode float small at the top right.
const props = defineProps<{ error: NuxtError }>()
const { t, locale } = useI18n()
const localePath = useLocalePath()

type Kind = 'settings' | 'unreachable' | 'page'
const kind = computed<Kind>(() => {
  if (props.error.statusMessage === 'settings') return 'settings'
  if (props.error.statusMessage === 'unreachable') return 'unreachable'
  return 'page'
})

// The keys are declared with messageKey, so that the i18n check can see them.
const titles: Record<Kind, string> = {
  settings: messageKey('errors.settings.title'),
  unreachable: messageKey('errors.unreachable.title'),
  page: messageKey('errors.page.title'),
}
const texts: Record<Kind, string> = {
  settings: messageKey('errors.settings.text'),
  unreachable: messageKey('errors.unreachable.text'),
  page: messageKey('errors.page.text'),
}
useHead({
  htmlAttrs: { lang: locale },
  title: () => `${t(titles[kind.value])} - ${productName}`,
})
const { languages, language, languageName } = useAppearance()
</script>

<template>
  <div class="fixed top-3 right-3 z-50 sm:top-4 sm:right-4">
    <CustomHeaderControls
      v-model="language"
      :locales="languages"
      :language-label="t('preferences.languageNow', { name: languageName })"
      :theme-label="t('preferences.theme')"
      :light-label="t('theme.light')"
      :dark-label="t('theme.dark')"
      :system-label="t('theme.system')"
    />
  </div>
  <main id="main" tabindex="-1" class="flex min-h-dvh flex-col justify-center p-4 pt-20">
    <CustomPageFrame kind="reading">
      <div class="grid gap-4">
        <h1 tabindex="-1" class="text-xl font-semibold">{{ t(titles[kind]) }}</h1>
        <p class="text-muted-foreground">{{ t(texts[kind]) }}</p>
        <div class="flex flex-wrap gap-3">
          <UiButton @click="reloadNuxtApp()">{{ t('states.error.retry') }}</UiButton>
          <UiButton v-if="kind === 'page'" as-child variant="outline">
            <a :href="localePath('/')">{{ t('errors.toStart') }}</a>
          </UiButton>
        </div>
      </div>
    </CustomPageFrame>
  </main>
</template>
