<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'

// A system that can be added. The button or link is the only control, and a click anywhere on the
// tile reaches it, as in CustomConnectionTile.
defineOptions({ inheritAttrs: false })
defineProps<{
  system: 'windkraft' | 'github'
  title: string
  text: string
  action: string
  /** An address outside the app. Without one, the tile reports `open`. */
  href?: string
}>()
defineEmits<{ open: [] }>()
const { t } = useI18n()
const wholeTile =
  'after:absolute after:inset-0 after:rounded-xl focus-visible:after:ring-2 focus-visible:after:ring-ring max-md:h-11'
</script>

<template>
  <div
    class="relative flex min-w-0 flex-col items-start gap-4 rounded-xl border bg-card p-5 text-sm [overflow-wrap:anywhere] has-[a:hover,button:hover]:bg-accent"
  >
    <div class="flex items-center gap-3">
      <IntegrationMark :system="system" />
      <h3 class="min-w-0 text-base font-semibold">{{ title }}</h3>
    </div>
    <p class="text-muted-foreground">{{ text }}</p>
    <UiButton v-if="href" v-bind="$attrs" as-child variant="outline" class="mt-auto" :class="wholeTile">
      <a :href="href" target="_blank" rel="noopener noreferrer">
        {{ action }}
        <ExternalLink aria-hidden="true" />
        <span class="sr-only">{{ t('legal.newTab') }}</span>
      </a>
    </UiButton>
    <UiButton
      v-else
      v-bind="$attrs"
      type="button"
      variant="outline"
      class="mt-auto"
      :class="wholeTile"
      @click="$emit('open')"
    >
      {{ action }}
    </UiButton>
  </div>
</template>
