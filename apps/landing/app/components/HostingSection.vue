<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import { Server } from '@lucide/vue'

const { t } = useI18n()
const links = useSiteLinks()
</script>

<template>
  <section aria-labelledby="hosting" class="section-edge px-4 py-20 sm:px-6 sm:py-28">
    <SectionHeading
      id="hosting"
      :eyebrow="t('hosting.eyebrow')"
      :icon="Server"
      :title="t('hosting.title')"
      :intro="t('hosting.intro', { productName })"
    />
    <p class="mx-auto mt-6 max-w-2xl text-center text-muted-foreground text-pretty">
      {{ t('hosting.security') }}
    </p>
    <p
      v-for="href in links.license"
      :key="href"
      :data-ss-any="href"
      class="mx-auto mt-4 max-w-2xl text-center text-muted-foreground text-pretty"
    >
      <a :href="href" class="underline underline-offset-4">{{ t('hosting.license') }}</a>
    </p>
  </section>
</template>
