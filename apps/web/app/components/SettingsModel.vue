<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { AiLabels, AiSettings, AiModel, AiSelection } from '#ui/ai-settings'

const props = defineProps<{ subject: string; name: string }>()
const { t, locale } = useI18n()
const { view, failed, status, country, load, save, remove, activate, test } = useModelSettings(props.subject)
const draft = shallowRef<AiModel>()
const settings = computed<AiSettings>(() => {
  const v = view.value
  const selected: AiSelection = {
    protocol: v?.protocol === 'claude' ? 'claude' : 'openai',
    endpoint: v?.endpoint ?? '',
    name: v?.name ?? '',
    id: v?.selection ?? '',
    provider: v?.recipient ?? '',
    country: v?.country ?? '',
    eligible: !!v?.selection,
  }
  const result: AiSettings = { subject: props.subject, displayName: props.name, kind: 'organization' }
  if (v?.source === 'operator') result.operator = selected
  if (v?.source === 'own') result.own = { ...selected, hasKey: v.has_key }
  else if (v?.own_saved)
    result.own = {
      protocol: 'openai',
      name: t('model.unavailable'),
      endpoint: '',
      country: '',
      id: 'disabled',
      provider: '',
      eligible: false,
      hasKey: true,
    }
  if (v?.enabled && v.selection) result.consent = v.selection
  return result
})
const draftDisclosure = computed(() => {
  const d = draft.value
  if (!d) return
  return {
    ...d,
    provider: new URL(d.endpoint).host,
    data: t('model.synthetic', { country: country.value.toUpperCase() }),
  }
})
const labels = computed<AiLabels>(() => ({
  title: t('model.title'),
  person: t('model.person'),
  organization: t('model.organization'),
  viewer: t('model.viewer'),
  editor: t('model.editor'),
  operator: t('model.operator'),
  missing: t('model.missing'),
  unavailable: t('model.unavailable'),
  own: t('model.own'),
  empty: t('model.empty'),
  forbidden: t('model.forbidden'),
  invalid: t('model.invalid'),
  current: t('model.current'),
  none: t('model.none'),
  enable: t('model.enable'),
  disable: t('model.disable'),
  off: t('model.off'),
  on: t('model.on'),
  waiting: t('model.waiting'),
  used: t('model.used'),
  limit: t('model.limit'),
  unlimited: t('model.unlimited'),
  exhausted: t('model.exhausted'),
  stored: t('model.stored'),
  absent: t('model.absent'),
  retain: t('model.retain'),
  required: t('model.required'),
  protocol: t('model.protocol'),
  openai: t('model.openai'),
  claude: t('model.claude'),
  endpoint: t('model.endpoint'),
  address: t('model.address'),
  name: t('model.name'),
  key: t('model.key'),
  preset: t('model.preset'),
  draft: t('model.draft'),
  test: t('model.test'),
  selected: t('model.selected'),
  cost: t('model.cost'),
  save: t('model.save'),
  cancel: t('model.cancel'),
  close: t('model.close'),
  remove: t('model.remove'),
  confirm: t('model.confirm'),
  fallback: t('model.fallback'),
  pending: t('model.pending'),
  success: t('model.success'),
  refused: t('model.refused'),
  unknown: t('model.unknown'),
  invalidAddress: t('model.invalidAddress'),
  unreachable: t('model.unreachable'),
  schema: t('model.schema'),
  tools: t('model.tools'),
  limited: t('model.limited'),
  truncated: t('model.truncated'),
  budget: t('model.budget'),
  inconclusive: t('model.inconclusive'),
  failed: t('model.failed'),
  updated: t('model.updated'),
}))
</script>
<template>
  <UiCard
    ><UiCardContent class="space-y-4">
      <div v-if="failed" role="alert">
        <p>{{ t('states.error.title') }}</p>
        <UiButton @click="load">{{ t('states.error.retry') }}</UiButton>
      </div>
      <template v-else-if="view">
        <p>{{ t('model.precedence') }}</p>
        <p v-if="view.source === 'own' && view.shared_eligible">
          {{ labels.operator }} · {{ view.shared_recipient }} · {{ view.shared_country }} ·
          {{ view.shared_name }}
        </p>
        <div v-if="view.edit && view.allow_own" class="space-y-2">
          <UiLabel for="model-country">{{ t('model.country') }}</UiLabel>
          <UiInput
            id="model-country"
            v-model="country"
            maxlength="2"
            autocomplete="off"
            :disabled="status?.result === 'pending'"
          />
        </div>
        <!-- The API withholds the full endpoint from members. The editor requires it for validation. -->
        <section
          v-if="!view.edit && view.source === 'own'"
          class="space-y-2 [overflow-wrap:anywhere]"
          :aria-label="labels.title"
        >
          <h2>{{ labels.title }}</h2>
          <p>{{ labels.organization }} · {{ name }}</p>
          <p>{{ labels.viewer }}</p>
          <p>{{ labels.own }} · {{ view.name }}</p>
          <h3>{{ labels.current }}</h3>
          <p v-if="view.recipient && view.country">
            {{ t('model.destination', { recipient: view.recipient, country: view.country }) }}
          </p>
          <p v-else>{{ labels.waiting }}</p>
          <p>{{ view.enabled ? labels.on : labels.off }}</p>
          <p>{{ t('model.data') }}</p>
        </section>
        <CustomAiSettings
          v-else
          :settings="settings"
          :policy="{ edit: view.edit, allowOwn: view.allow_own, approve: () => true }"
          :labels="labels"
          :locale="locale"
          :presets="[]"
          :status="status"
          :disclosure="{ selection: view.selection ?? '', data: t('model.data') }"
          :draft-disclosure="draftDisclosure"
          @draft="draft = $event"
          @test="test"
          @save="save"
          @remove="remove"
          @enable="activate"
          @disable="activate"
        />
      </template>
      <p v-else role="status">{{ t('states.loading') }}</p>
    </UiCardContent></UiCard
  >
</template>
