<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import type { AppVersion } from '#ui/app-version'

// The footer of the UI library. The imprint and the privacy policy are the pages the settings of the
// running image name, and they are absent otherwise.
const { t } = useI18n()
const links = useSiteLinks()
const year = new Date().getFullYear()

const license = computed(() => links.value.license.map((to) => ({ to, label: t('footer.licenseLink') })))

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
    :copyright="t('footer.copyright', { year, productName })"
    :repository-url="links.repository[0] ?? ''"
    :docs-url="links.docs[0] ?? ''"
    :imprint-url="links.imprint[0] ?? ''"
    :privacy-url="links.privacy[0] ?? ''"
    :repository-label="t('footer.github')"
    :docs-label="t('footer.docs')"
    :imprint-label="t('footer.imprint')"
    :privacy-label="t('footer.privacy')"
    :links-label="t('footer.label')"
    :legal-label="t('footer.legalLabel')"
    :links="license"
  >
    <span class="flex items-center gap-2 text-base font-semibold text-foreground">
      <BrandMark />
      {{ productName }}
    </span>
    <p>{{ t('footer.text') }}</p>
  </CustomSiteFooter>
</template>
