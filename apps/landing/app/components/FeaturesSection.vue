<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import { Bell, HeartPulse, Layers, LayoutList, Plug, Send, TerminalSquare } from '@lucide/vue'

// What the product does. The keys are written out, so the check for unused keys sees them.
const { t } = useI18n()
const features = [
  { icon: LayoutList, title: 'features.board.title', text: 'features.board.text' },
  { icon: Plug, title: 'features.sources.title', text: 'features.sources.text' },
  { icon: HeartPulse, title: 'features.heartbeats.title', text: 'features.heartbeats.text' },
  { icon: Send, title: 'features.messages.title', text: 'features.messages.text' },
  { icon: TerminalSquare, title: 'features.api.title', text: 'features.api.text' },
  { icon: Bell, title: 'features.states.title', text: 'features.states.text' },
]
</script>

<template>
  <section aria-labelledby="features" class="section-edge px-4 py-20 sm:px-6 sm:py-28">
    <SectionHeading
      id="features"
      :eyebrow="t('features.eyebrow')"
      :icon="Layers"
      :title="t('features.title')"
      :intro="t('features.intro', { productName })"
    />
    <ul class="mx-auto mt-14 grid max-w-6xl gap-6 sm:grid-cols-2 lg:grid-cols-3">
      <li v-for="feature in features" :key="feature.title">
        <UiCard class="h-full gap-4 shadow-none">
          <UiCardHeader class="gap-4">
            <span class="flex size-10 items-center justify-center rounded-md bg-muted text-primary">
              <component :is="feature.icon" class="size-5" aria-hidden="true" />
            </span>
            <h3 class="text-lg leading-snug font-semibold">{{ t(feature.title) }}</h3>
          </UiCardHeader>
          <UiCardContent class="text-muted-foreground">{{ t(feature.text, { productName }) }}</UiCardContent>
        </UiCard>
      </li>
    </ul>
  </section>
</template>
