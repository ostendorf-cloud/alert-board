<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { canActivate } from '../utils/model-entry'
import { settingsActive } from '#ui/settings/panel'
import type { AiEntry, AiModel } from '#ui/ai-settings'
import type { ModelDiagnostic } from '../composables/useModelSettings'
import countries from '../../../../charts/alert-board/countries.json'

const props = defineProps<{ subject: string; name: string }>()
const { languages } = useAppearance()
const { t, locale } = useI18n()
const { setLanguage, view, failed, status, load, save, remove, activate, test, clearStatus } =
  useModelSettings(props.subject)
const panelActive = inject(settingsActive, null)
const id = useId()
const draft = reactive<AiModel>({ protocol: 'openai', endpoint: '', name: '' })
const country = ref('')
const key = ref('')
const editing = ref(false)
const attempted = ref(false)
const confirming = ref(false)
const busy = computed(() => status.value?.result === 'pending')
const own = computed(() => (view.value?.source === 'own' ? view.value : undefined))
/** Why sorting cannot be switched on while no provider would receive the alerts. */
const missing = computed(() => {
  if (!view.value || (view.value.recipient && view.value.country)) return undefined
  if (!view.value.edit) return t('model.none')
  return view.value.allow_own ? t('model.needsModel') : t('model.needsOperator')
})
const countryOptions = computed(() => {
  const names = new Intl.DisplayNames(locale.value, { type: 'region', fallback: 'none' })
  return Object.entries(countries)
    .map(([value, fallback]) => ({
      value,
      label: names.of(value) ?? fallback[locale.value === 'de-DE' ? 'de-DE' : 'en-US'],
    }))
    .sort((a, b) => a.label.localeCompare(b.label, locale.value))
})
const countryCodes = new Set(Object.keys(countries))
const utf8 = new TextEncoder()
const retained = computed(
  () => own.value?.has_key && own.value.endpoint === draft.endpoint && own.value.protocol === draft.protocol,
)

function providerURL(value: string) {
  if (
    utf8.encode(value).length > 2048 ||
    /%(?![\da-f]{2})/i.test(value) ||
    !/^https:\/\/[^/]+(?:\/|$)/.test(value) ||
    /^https:\/\/[^/]*([@%]|:(?:\/|$))/.test(value) ||
    /[\s?#\\]/.test(value) ||
    /\/(chat\/completions|messages)\/?$/.test(value) ||
    !URL.canParse(value)
  )
    return
  const url = new URL(value)
  const host = url.hostname.replace(/\.$/, '')
  if (host.includes('.') && !/\.(local|internal|localhost)$|^\d+\.\d+\.\d+\.\d+$/.test(host)) return url
}

const endpoint = computed(() => providerURL(draft.endpoint))
// Use the same Unicode whitespace set as Go's strings.TrimSpace.
const modelName = computed(() => draft.name.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, ''))
const errors = computed(() => ({
  country: !countryCodes.has(country.value) && t('model.countryRequired'),
  endpoint: !endpoint.value && t('model.address'),
  name:
    (!modelName.value || utf8.encode(draft.name).length > 256 || draft.name.includes('\0')) &&
    t('model.nameRequired'),
  key: key.value
    ? !/^[!-~]{1,8192}$/.test(key.value) && t('model.keyInvalid')
    : !retained.value && t('model.required'),
}))

let resetting = false
function reset() {
  resetting = true
  draft.protocol = own.value?.protocol === 'claude' ? 'claude' : 'openai'
  draft.endpoint = own.value?.endpoint ?? ''
  draft.name = own.value?.name ?? ''
  country.value = own.value?.country ?? ''
  key.value = ''
  attempted.value = false
  confirming.value = false
  resetting = false
}
watch(
  [
    () => view.value?.selection,
    () => view.value?.own_saved,
    () => view.value?.endpoint,
    () => view.value?.country,
  ],
  reset,
)
if (panelActive)
  watch(panelActive, (active) => {
    if (!active) confirming.value = false
  })

watch([() => draft.endpoint, () => draft.protocol], () => {
  key.value = ''
})
watch(
  [draft, country, key],
  () => {
    if (!resetting) clearStatus()
  },
  { deep: true, flush: 'sync' },
)

async function submit(check: boolean) {
  attempted.value = true
  const invalid = Object.entries(errors.value).find(([, error]) => error)
  if (invalid) {
    await nextTick()
    document.getElementById(`${id}-${invalid[0]}`)?.focus()
    return
  }
  const model = { ...draft, name: modelName.value }
  const entry: AiEntry = key.value ? { ...model, retain: false, key: key.value } : { ...model, retain: true }
  if (check) await test({ draft: modelEntry(entry, country.value) })
  else {
    await save(entry, country.value)
    if (status.value?.result === 'updated') reset()
  }
}

function cancel() {
  editing.value = false
  reset()
  clearStatus()
}
function removeOwn() {
  confirming.value = false
  return remove()
}

const messages = computed<Record<ModelDiagnostic | 'pending' | 'updated' | 'failed', string>>(() => ({
  pending: t('model.pending'),
  success: t('model.success'),
  refused: t('model.refused'),
  unknown: t('model.unknown'),
  unreachable: t('model.unreachable'),
  schema: t('model.schema'),
  limited: t('model.limited'),
  truncated: t('model.truncated'),
  budget: t('model.budget'),
  testLimited: t('model.testLimited'),
  inconclusive: t('model.inconclusive'),
  failed: t('model.failed'),
  updated: t('model.updated'),
}))
</script>

<template>
  <CustomSettingsCard :title="t('model.title')">
    <div v-if="failed" role="alert">
      <p>{{ t('states.error.title') }}</p>
      <UiButton @click="load">{{ t('states.error.retry') }}</UiButton>
    </div>
    <section v-else-if="view" :aria-label="t('model.title')" class="space-y-4 [overflow-wrap:anywhere]">
      <CustomSettingsRow>
        <p>{{ view.enabled ? t('model.on') : t('model.off') }}</p>
        <p class="text-sm text-muted-foreground">
          {{ t('model.organization') }} · {{ name }} · {{ view.edit ? t('model.editor') : t('model.viewer') }}
        </p>
        <template v-if="view.edit" #control
          ><UiSwitch
            :aria-label="view.enabled ? t('model.disable') : t('model.enable')"
            :aria-describedby="missing ? `${id}-missing` : undefined"
            :disabled="busy || (!view.enabled && !canActivate(view))"
            :model-value="view.enabled"
            @update:model-value="activate(view.enabled ? undefined : view.selection)"
        /></template>
      </CustomSettingsRow>
      <p v-if="missing" :id="`${id}-missing`">{{ missing }}</p>
      <CustomSettingsRow>
        <p>{{ t('model.language') }}</p>
        <p class="text-sm text-muted-foreground">{{ t('model.future') }}</p>
        <template #control>
          <UiNativeSelect
            v-if="view.edit"
            :key="status?.result"
            :aria-label="t('model.language')"
            :disabled="busy"
            :model-value="view.judgment_language"
            @update:model-value="(value) => setLanguage(String(value))"
          >
            <UiNativeSelectOption v-for="language in languages" :key="language.code" :value="language.code">{{
              language.name
            }}</UiNativeSelectOption>
          </UiNativeSelect>
          <span v-else>{{ languages.find((l) => l.code === view?.judgment_language)?.name }}</span>
        </template>
      </CustomSettingsRow>
      <p class="text-sm">{{ t('model.data') }}</p>
      <div class="grid gap-3 sm:grid-cols-2" data-layout-group>
        <UiCard class="min-w-0 gap-2 p-4">
          <h3>{{ t('model.operator') }}</h3>
          <UiBadge v-if="view.source === 'operator'">{{ t('model.current') }}</UiBadge>
          <template v-if="view.shared_eligible">
            <p>{{ view.shared_name }}</p>
            <p>
              {{ t('model.destination', { recipient: view.shared_recipient, country: view.shared_country }) }}
            </p>
          </template>
          <p v-else>{{ t('model.missing') }}</p>
        </UiCard>
        <UiCard class="min-w-0 gap-2 p-4">
          <h3>{{ t('model.own') }}</h3>
          <UiBadge v-if="own">{{ t('model.current') }}</UiBadge>
          <template v-if="own"
            ><p>{{ own.name }}</p>
            <p v-if="own.recipient && own.country">
              {{ t('model.destination', { recipient: own.recipient, country: own.country }) }}
            </p></template
          >
          <p v-else-if="view.own_saved">{{ t('model.unavailable') }}</p>
          <p v-else>{{ t('model.empty') }}</p>
          <p v-if="view.has_key && view.edit">{{ t('model.stored') }}</p>
          <p v-if="!view.allow_own">{{ t('model.forbidden') }}</p>
        </UiCard>
      </div>
      <p class="text-sm">{{ t('model.precedence') }}</p>
      <div v-if="view.edit && (view.selection || view.own_saved || view.allow_own)" class="space-y-3">
        <p class="text-sm">{{ t('model.cost') }}</p>
        <div class="flex flex-wrap justify-end gap-2">
          <UiButton
            v-if="view.allow_own"
            variant="outline"
            class="h-auto min-h-11 whitespace-normal"
            :aria-expanded="editing"
            :disabled="busy"
            @click="editing = !editing"
            >{{ t('model.draft') }}</UiButton
          >
          <UiButton
            v-if="view.selection"
            variant="outline"
            :disabled="busy"
            @click="test({ selection: view.selection })"
            >{{ t('model.selected') }}</UiButton
          >
          <UiDialog v-if="view.own_saved && view.edit" v-model:open="confirming">
            <UiDialogTrigger as-child>
              <UiButton type="button" variant="outline" :disabled="busy">{{ t('model.remove') }}</UiButton>
            </UiDialogTrigger>
            <CustomDialogContent :close-label="t('model.close')">
              <UiDialogTitle>{{ t('model.confirm') }}</UiDialogTitle>
              <UiDialogDescription>{{ t('model.fallback') }}</UiDialogDescription>
              <CustomDialogFooter :close-label="t('model.cancel')">
                <UiButton type="button" variant="destructive" @click="removeOwn">{{
                  t('model.remove')
                }}</UiButton>
              </CustomDialogFooter>
            </CustomDialogContent>
          </UiDialog>
        </div>
      </div>
      <form v-if="view.edit && view.allow_own && editing" novalidate @submit.prevent="submit(false)">
        <fieldset :disabled="busy" class="min-w-0 space-y-4">
          <UiFieldLegend variant="legend" class="sr-only">{{ t('model.draft') }}</UiFieldLegend>
          <div class="grid gap-4 md:grid-cols-2">
            <UiField>
              <UiLabel :for="`${id}-country`">{{ t('model.country') }}</UiLabel>
              <UiNativeSelect
                :id="`${id}-country`"
                v-model="country"
                required
                class="w-full"
                :aria-invalid="attempted && !!errors.country"
                :aria-describedby="attempted && errors.country ? `${id}-country-error` : undefined"
              >
                <option value="">{{ t('model.chooseCountry') }}</option>
                <option v-for="option in countryOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </UiNativeSelect>
              <UiFieldDescription
                v-if="attempted && errors.country"
                :id="`${id}-country-error`"
                role="alert"
                >{{ errors.country }}</UiFieldDescription
              >
            </UiField>
            <UiField>
              <UiLabel :for="`${id}-endpoint`">{{ t('model.endpoint') }}</UiLabel>
              <UiInput
                :id="`${id}-endpoint`"
                v-model="draft.endpoint"
                type="url"
                autocomplete="off"
                required
                :aria-invalid="attempted && !!errors.endpoint"
                :aria-describedby="attempted && errors.endpoint ? `${id}-endpoint-error` : undefined"
              />
              <UiFieldDescription
                v-if="attempted && errors.endpoint"
                :id="`${id}-endpoint-error`"
                role="alert"
                >{{ errors.endpoint }}</UiFieldDescription
              >
            </UiField>
            <UiField>
              <UiLabel :for="`${id}-protocol`">{{ t('model.protocol') }}</UiLabel>
              <UiNativeSelect :id="`${id}-protocol`" v-model="draft.protocol" class="w-full">
                <option value="openai">{{ t('model.openai') }}</option>
                <option value="claude">{{ t('model.claude') }}</option>
              </UiNativeSelect>
            </UiField>
            <UiField>
              <UiLabel :for="`${id}-name`">{{ t('model.name') }}</UiLabel>
              <UiInput
                :id="`${id}-name`"
                v-model="draft.name"
                autocomplete="off"
                required
                :aria-invalid="attempted && !!errors.name"
                :aria-describedby="attempted && errors.name ? `${id}-name-error` : undefined"
              />
              <UiFieldDescription v-if="attempted && errors.name" :id="`${id}-name-error`" role="alert">{{
                errors.name
              }}</UiFieldDescription>
            </UiField>
            <UiField>
              <UiLabel :for="`${id}-key`">{{ t('model.key') }}</UiLabel>
              <UiInput
                :id="`${id}-key`"
                v-model="key"
                type="password"
                autocomplete="new-password"
                :required="!retained"
                :aria-invalid="attempted && !!errors.key"
                :aria-describedby="`${id}-key-hint`"
              />
              <UiFieldDescription
                :id="`${id}-key-hint`"
                :role="attempted && errors.key ? 'alert' : undefined"
              >
                {{ attempted && errors.key ? errors.key : retained ? t('model.retain') : t('model.absent') }}
              </UiFieldDescription>
            </UiField>
          </div>

          <div class="flex flex-wrap gap-2">
            <UiButton type="button" variant="outline" @click="cancel">{{ t('model.cancel') }}</UiButton>
            <UiButton type="button" variant="secondary" @click="submit(true)">{{ t('model.test') }}</UiButton>
            <UiButton type="submit">{{ t('model.save') }}</UiButton>
          </div>
        </fieldset>
      </form>
      <p role="status">{{ status ? messages[status.result] : '' }}</p>
    </section>
    <p v-else role="status">{{ t('states.loading') }}</p>
  </CustomSettingsCard>
</template>
