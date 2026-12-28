<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { AppVersion } from '#ui/app-version'

const { t } = useI18n({
  messages: {
    'en-US': {
      appVersion: {
        release: 'Release notes for version {version}',
        dev: 'Development build',
        legal: 'Legal',
        links: 'Project links',
      },
    },
    'de-DE': {
      appVersion: {
        release: 'Versionshinweise für Version {version}',
        dev: 'Entwicklungsversion',
        legal: 'Rechtliches',
        links: 'Projektlinks',
      },
    },
  },
})
const duxt = useDuxtConfig()
const localeLink = useDuxtLink()
const consent = useDuxtConsent()
const sidebarFoot = inject(duxtSidebarFootKey, undefined)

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
  <CustomSiteFooter
    :version="version"
    class="mt-16"
    container-class="max-w-(--duxt-container-width)"
    :copyright="duxt.footer?.copyright ?? ''"
    :imprint-url="duxt.legal?.imprint ?? ''"
    :privacy-url="duxt.legal?.privacyPolicy ?? ''"
    :imprint-label="t('duxt.footer.legal.imprint')"
    :privacy-label="t('duxt.footer.legal.privacyPolicy')"
    :links-label="t('appVersion.links')"
    :legal-label="t('appVersion.legal')"
    repository-label=""
    docs-label=""
  >
    <NuxtLink :to="localeLink('/')" :aria-label="duxt.logo?.alt || duxt.title"
      ><DuxtBrand size="sm"
    /></NuxtLink>
    <a
      v-if="duxt.poweredBy !== false && duxt.layerVersion"
      :class="{ 'lg:hidden': sidebarFoot }"
      :href="duxt.layerHomepage ?? duxt.layerRepository"
      target="_blank"
      rel="noopener"
      class="hover:text-foreground"
    >
      {{ t('duxt.footer.poweredBy') }} duxt&nbsp;v{{ duxt.layerVersion }}
    </a>
    <button
      v-if="consent.connected.value"
      type="button"
      class="cursor-pointer hover:text-foreground"
      @click="consent.open()"
    >
      {{ t('duxt.footer.consent') }}
    </button>
  </CustomSiteFooter>
</template>
