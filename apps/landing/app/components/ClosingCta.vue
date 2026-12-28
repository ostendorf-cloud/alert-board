<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import { ArrowRight } from '@lucide/vue'

const { t } = useI18n()
const links = useSiteLinks()
</script>

<template>
  <section aria-labelledby="cta" class="section-edge px-4 py-20 sm:px-6 sm:py-28">
    <div class="mx-auto max-w-3xl text-center">
      <h2 id="cta" class="text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
        {{ t('cta.title') }}
      </h2>
      <p class="mx-auto mt-4 max-w-xl text-lg text-muted-foreground text-pretty">
        {{ t('cta.text', { productName }) }}
      </p>
      <div class="mt-10 flex flex-wrap items-center justify-center gap-3">
        <UiButton v-for="href in links.start" :key="href" as-child size="lg">
          <a :href="href">{{ t('hero.start') }}<ArrowRight aria-hidden="true" /></a>
        </UiButton>
        <UiButton v-for="href in links.repository" :key="href" as-child size="lg" variant="outline">
          <a :href="href"><GithubMark />{{ t('hero.source') }}</a>
        </UiButton>
      </div>
    </div>
  </section>
</template>
