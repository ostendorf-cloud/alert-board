<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

// A page without a sidebar: no bar at the top. Language and color mode float small at the top right.
useFocusMainHeading()
const { t } = useI18n()
const { languages, language, languageName } = useAppearance()
</script>

<template>
  <div class="min-h-dvh">
    <SkipLink />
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
    <main id="main" tabindex="-1" class="w-full p-4 pt-20 outline-none md:pt-28">
      <p class="mx-auto mb-8 flex w-fit justify-center items-center gap-2 font-semibold">
        <BrandMark />
        {{ productName }}
      </p>
      <slot />
    </main>
  </div>
</template>
