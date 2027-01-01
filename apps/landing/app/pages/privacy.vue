<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import {
  cloudflarePlaceholder,
  hetznerDatabaseBackupDaysPlaceholder,
  hetznerHostingPlaceholder,
  hetznerMailPlaceholder,
  operatorPlaceholders,
  selfHostingPlaceholder,
} from '#ui/operator'
import {
  modelProviderCountry,
  modelProviderPlaceholder,
  transferCountry,
  transferTermsUrl,
} from '../legal/model-provider'
import { browserStorage, privacySections } from '../legal/text'

// The shared blocks of the library with the sections of this product between them. The deployment
// chooses the blocks on hosting, Cloudflare and mail. It can name the provider of the model and the
// days that the database backups at Hetzner keep a deleted record.
const { t, locale } = useI18n()
// Filter after static-server replaces the marker. The build folds a literal condition to true.
const providers = [modelProviderPlaceholder].filter(Boolean)
// Match the paragraph that static-server removes when the destination is empty.
const destinations = computed(() => {
  const country = transferCountry[locale.value]
  return country ? [country] : []
})
const switchLocalePath = useSwitchLocalePath()
useLegalHead(
  '/privacy',
  () => t('privacy.title'),
  () => t('privacy.description', { productName }),
)
</script>

<template>
  <CustomLegalPage
    :title="t('privacy.title')"
    :locale="locale"
    :operator="operatorPlaceholders"
    :missing-label="t('legal.missing')"
    :german-to="switchLocalePath('de-DE')"
  >
    <LegalHosting
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <LegalCloudflare :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <LegalCopies :locale="locale" :database-backup-days="hetznerDatabaseBackupDaysPlaceholder" />
    <LegalController :locale="locale" :operator="operatorPlaceholders" />
    <LegalRights :locale="locale" />
    <LegalEncryption :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <div :lang="locale" class="flex flex-col gap-8">
      <section
        v-for="section in privacySections[locale]"
        :id="section.id"
        :key="section.id"
        class="flex flex-col gap-3"
      >
        <h2 class="text-xl font-semibold">{{ section.title }}</h2>
        <p v-for="paragraph in section.paragraphs" :key="paragraph">{{ paragraph }}</p>
        <template v-if="section.id === 'model'">
          <p v-for="provider in providers" :key="provider" :data-ss-any="provider" data-model-scope>
            {{ t('privacy.sharedModel') }}
          </p>
          <LegalModelProvider
            :locale="locale"
            :name="modelProviderPlaceholder"
            country=""
            :localized-country="modelProviderCountry[locale]"
          />
          <p
            v-for="destination in destinations"
            :key="destination"
            :data-ss-any="destination"
            data-model-transfer
          >
            <i18n-t keypath="privacy.transfer" scope="global">
              <template #destination>{{ destination }}</template>
              <template #safeguard>
                <a :href="transferTermsUrl" class="underline">{{ t('privacy.safeguard') }}</a>
              </template>
            </i18n-t>
          </p>
        </template>
      </section>
      <section id="windkraft" class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">{{ t('privacy.tasks') }}</h2>
        <p>{{ t('privacy.automation') }}</p>
      </section>
    </div>
    <LegalLocalStorage :locale="locale">
      <p v-for="paragraph in browserStorage[locale]" :key="paragraph">{{ paragraph }}</p>
    </LegalLocalStorage>
    <LegalServerLogs
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <LegalContact :locale="locale" :hetzner-mail="hetznerMailPlaceholder" />
  </CustomLegalPage>
</template>
