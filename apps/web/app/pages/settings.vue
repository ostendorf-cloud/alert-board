<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { settingsLabels, type SettingsGroup } from '#ui/settings'

const { t, locale } = useI18n()
const session = useSessionStore()
definePageMeta({
  middleware(to) {
    const query = accountLink(to.query, to.hash)
    if (query) return navigateTo({ path: useLocalePath()('/account'), query }, { replace: true })
  },
})
const labels = computed(() => settingsLabels[locale.value])
const groups = computed<SettingsGroup[]>(() => [
  { id: 'organization', label: labels.value.general, cards: ['organization'] },
  { id: 'channels', label: t('channels.title'), cards: ['delivery'] },
  { id: 'tokens', label: t('tokens.title'), cards: ['access'] },
  { id: 'ai', label: labels.value.ai, cards: session.organization ? ['model'] : [] },
])
useHead({ title: () => t('nav.settings') })
</script>

<template>
  <CustomSettingsPage
    app-only
    :labels="labels"
    :groups="groups"
    :card-labels="{
      organization: t('settings.account.organization'),
      delivery: t('channels.title'),
      access: t('tokens.title'),
      model: labels.ai,
    }"
  >
    <template #organization>
      <CustomSettingsCard :title="t('settings.account.organization')">
        <CustomSettingsRow
          >{{ t('settings.account.organization')
          }}<template #control>{{ session.organization?.name }}</template></CustomSettingsRow
        >
        <CustomSettingsRow
          >{{ t('settings.account.organizationId')
          }}<template #control>{{ session.organization?.id }}</template></CustomSettingsRow
        >
      </CustomSettingsCard></template
    >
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
