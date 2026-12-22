<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { BookOpenText, FileJson, Layers, LayoutDashboard, Package } from '@lucide/vue'

// What the repository holds. The keys are written out, so the check for unused keys sees them.
const { t } = useI18n()
const features = [
  { icon: FileJson, title: 'features.contract.title', text: 'features.contract.text' },
  { icon: LayoutDashboard, title: 'features.app.title', text: 'features.app.text' },
  { icon: BookOpenText, title: 'features.docs.title', text: 'features.docs.text' },
  { icon: Package, title: 'features.images.title', text: 'features.images.text' },
]
</script>

<template>
  <section aria-labelledby="features" class="section-edge px-4 py-20 sm:px-6 sm:py-28">
    <SectionHeading
      id="features"
      :eyebrow="t('features.eyebrow')"
      :icon="Layers"
      :title="t('features.title')"
      :intro="t('features.intro')"
    />
    <ul class="mx-auto mt-14 grid max-w-6xl gap-6 sm:grid-cols-2 lg:grid-cols-4">
      <li v-for="feature in features" :key="feature.title">
        <UiCard class="h-full gap-4 shadow-none">
          <UiCardHeader class="gap-4">
            <span class="flex size-10 items-center justify-center rounded-md bg-muted text-primary">
              <component :is="feature.icon" class="size-5" aria-hidden="true" />
            </span>
            <UiCardTitle class="text-lg leading-snug">{{ t(feature.title) }}</UiCardTitle>
          </UiCardHeader>
          <UiCardContent class="text-muted-foreground">{{ t(feature.text) }}</UiCardContent>
        </UiCard>
      </li>
    </ul>
  </section>
</template>
