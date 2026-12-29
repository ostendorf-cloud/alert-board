<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { settingsLabels, type SettingsGroup } from '#ui/settings'

const { t, locale } = useI18n()
const session = useSessionStore()
const { languages, language } = useAppearance()
const labels = computed(() => settingsLabels[locale.value])
const groups = computed<SettingsGroup[]>(() => [
  { id: 'general', label: labels.value.general, cards: ['account', 'appearance', 'delete'] },
  { id: 'channels', label: t('channels.title'), cards: ['delivery'] },
  { id: 'tokens', label: t('tokens.title'), cards: ['access'] },
  { id: 'ai', label: labels.value.ai, cards: session.organization ? ['model'] : [] },
])
useHead({ title: () => t('nav.settings') })
</script>

<template>
  <CustomSettingsPage
    :labels="labels"
    :groups="groups"
    :card-labels="{ delivery: t('channels.title'), access: t('tokens.title'), model: labels.ai }"
  >
    <template #account
      ><CustomSettingsAccount
        :labels="labels"
        :display-name="session.me?.name || ''"
        :email="session.me?.email || ''"
        :description="t('settings.account.text')"
      >
        <div class="grid min-w-0 gap-6">
          <dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[10rem_1fr]">
            <dt class="text-muted-foreground">{{ t('settings.account.organization') }}</dt>
            <dd class="break-words">{{ session.organization?.name }}</dd>
            <dt class="text-muted-foreground">{{ t('settings.account.organizationId') }}</dt>
            <dd class="break-all">{{ session.organization?.id }}</dd>
          </dl>
          <AccountPanel mode="settings" />
          <section class="grid min-w-0 gap-3" aria-labelledby="account-export">
            <h3 id="account-export" class="font-medium">{{ t('settings.account.export.title') }}</h3>
            <p class="text-sm text-muted-foreground">{{ t('settings.account.export.text') }}</p>
            <div>
              <AccountExport />
            </div>
          </section></div></CustomSettingsAccount
    ></template>
    <template #appearance
      ><CustomSettingsAppearance v-model:locale="language" :labels="labels" :locales="languages"
    /></template>
    <template #delete><div id="account-danger" /></template>
    <template #delivery="{ active }"><SettingsChannels :active="active" /></template>
    <template #access="{ active }"><SettingsTokens :active="active" /></template>
    <template #model
      ><SettingsModel
        v-if="session.organization"
        :key="session.organization.id"
        :subject="session.organization.id"
        :name="session.organization.name"
    /></template>
  </CustomSettingsPage>
</template>
