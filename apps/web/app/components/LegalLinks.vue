<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

// The links to the imprint and to the privacy policy, which the operator hosts elsewhere. They
// show when the settings name an address, open in a new tab and are absent otherwise.
const { t } = useI18n()
const { $settings } = useNuxtApp()

const links = computed(() =>
  [
    { href: $settings.imprint_url, label: t('legal.imprint') },
    { href: $settings.privacy_url, label: t('legal.privacy') },
  ].filter((link): link is { href: string; label: string } => link.href !== null),
)

const value = process.env.APP_VERSION
const version = computed<AppVersion>(() =>
  !value || value === 'dev'
    ? { kind: 'build', value: 'dev', label: t('appVersion.dev') }
    : {
        kind: 'release',
        value,
        label: t('appVersion.release', { version: value }),
        releaseNotesUrl: `https://github.com/ostendorf-cloud/alert-board/releases/tag/v${value}`,
      },
)
</script>

<template>
  <nav :aria-label="t('legal.label')">
    <ul class="flex flex-wrap items-center gap-x-4 text-xs text-muted-foreground">
      <li v-for="link in links" :key="link.label">
        <a
          :href="link.href"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-block rounded-sm py-1.5 underline-offset-4 hover:underline focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {{ link.label }}<span class="sr-only"> {{ t('legal.newTab') }}</span>
        </a>
      </li>
      <li class="min-w-0 [&_a]:inline-block [&_a]:py-1.5"><CustomAppVersion :version="version" /></li>
    </ul>
  </nav>
</template>
