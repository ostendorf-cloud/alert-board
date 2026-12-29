<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { settingsActive } from '#ui/settings/panel'
import type { AiEntry, AiModel } from '#ui/ai-settings'
import type { ModelDiagnostic } from '../composables/useModelSettings'
import countries from '../../../../charts/alert-board/countries.json'

const props = defineProps<{ subject: string; name: string }>()
const { t, locale } = useI18n()
const { view, failed, status, load, save, remove, activate, test, clearStatus } = useModelSettings(
  props.subject,
)
const panelActive = inject(settingsActive, null)
const id = useId()
const draft = reactive<AiModel>({ protocol: 'openai', endpoint: '', name: '' })
const country = ref('')
const key = ref('')
const attempted = ref(false)
const confirming = ref(false)
const busy = computed(() => status.value?.result === 'pending')
const own = computed(() => (view.value?.source === 'own' ? view.value : undefined))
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
const retained = computed(
  () => own.value?.has_key && own.value.endpoint === draft.endpoint && own.value.protocol === draft.protocol,
)

function providerURL(value: string) {
  if (
    value.length > 2048 ||
    !/^https:\/\/[^/]+(?:\/|$)/.test(value) ||
    /^https:\/\/[^/]*(@|:(?:\/|$))/.test(value) ||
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
const errors = computed(() => ({
  country: !countryCodes.has(country.value) && t('model.countryRequired'),
  endpoint: !endpoint.value && t('model.address'),
  name:
    (!draft.name.trim() || new TextEncoder().encode(draft.name).length > 256 || draft.name.includes('\0')) &&
    t('model.nameRequired'),
  key: key.value
    ? !/^[!-~]{1,8192}$/.test(key.value) && t('model.keyInvalid')
    : !retained.value && t('model.required'),
}))

function reset() {
  draft.protocol = own.value?.protocol === 'claude' ? 'claude' : 'openai'
  draft.endpoint = own.value?.endpoint ?? ''
  draft.name = own.value?.name ?? ''
  country.value = own.value?.country ?? ''
  key.value = ''
  attempted.value = false
  confirming.value = false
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

watch([() => draft.endpoint, () => draft.protocol], async ([address, protocol], [previous], onCleanup) => {
  key.value = ''
  if (address === own.value?.endpoint && protocol === own.value?.protocol)
    country.value = own.value?.country ?? ''
  else if (providerURL(previous)) country.value = ''
  const declared = view.value?.shared_country
  const fingerprint = view.value?.shared_endpoint_fingerprint
  if (
    country.value ||
    !endpoint.value ||
    !declared ||
    !countryCodes.has(declared) ||
    !fingerprint ||
    !crypto.subtle
  )
    return

  let current = true
  onCleanup(() => {
    current = false
  })
  const input = new TextEncoder().encode(protocol + '\n' + address.replace(/\/+$/, ''))
  const bytes = await crypto.subtle.digest('SHA-256', input)
  const hex = Array.from(new Uint8Array(bytes), (byte) => byte.toString(16).padStart(2, '0')).join('')
  if (
    current &&
    !country.value &&
    fingerprint === view.value?.shared_endpoint_fingerprint &&
    hex === fingerprint
  )
    country.value = declared
})
watch([draft, country, key], clearStatus, { deep: true, flush: 'sync' })

async function submit(check: boolean) {
  attempted.value = true
  const invalid = Object.entries(errors.value).find(([, error]) => error)
  if (invalid) {
    await nextTick()
    document.getElementById(`${id}-${invalid[0]}`)?.focus()
    return
  }
  const model = { ...draft, name: draft.name.trim() }
  const entry: AiEntry = key.value ? { ...model, retain: false, key: key.value } : { ...model, retain: true }
  if (check) await test({ draft: modelEntry(entry, country.value) })
  else {
    await save(entry, country.value)
    if (status.value?.result === 'updated') reset()
  }
}

function cancel() {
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
  <UiCard>
    <UiCardContent class="space-y-4">
      <div v-if="failed" role="alert">
        <p>{{ t('states.error.title') }}</p>
        <UiButton @click="load">{{ t('states.error.retry') }}</UiButton>
      </div>
      <section v-else-if="view" :aria-labelledby="id" class="space-y-4 [overflow-wrap:anywhere]">
        <header>
          <h2 :id="id" class="text-xl font-semibold">{{ t('model.title') }}</h2>
          <p>{{ t('model.organization') }} · {{ name }}</p>
          <p>{{ view.edit ? t('model.editor') : t('model.viewer') }}</p>
        </header>
        <p>{{ t('model.precedence') }}</p>
        <div class="grid gap-4 md:grid-cols-2">
          <div class="space-y-2 rounded-lg border p-4">
            <h3 class="font-semibold">{{ t('model.operator') }}</h3>
            <p v-if="view.shared_eligible">
              {{ view.shared_recipient }} · {{ view.shared_country }} · {{ view.shared_name }}
            </p>
            <p v-else>{{ t('model.missing') }}</p>
          </div>
          <div class="space-y-2 rounded-lg border p-4">
            <h3 class="font-semibold">{{ t('model.own') }}</h3>
            <p v-if="own">{{ own.name }}</p>
            <p v-else-if="view.own_saved">{{ t('model.unavailable') }}</p>
            <p v-else>{{ t('model.empty') }}</p>
            <p v-if="view.has_key && view.edit">{{ t('model.stored') }}</p>
            <p v-if="!view.allow_own">{{ t('model.forbidden') }}</p>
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
        <div class="space-y-2">
          <h3 class="font-semibold">{{ t('model.current') }}</h3>
          <p v-if="view.recipient && view.country">
            {{ t('model.destination', { recipient: view.recipient, country: view.country }) }}
          </p>
          <p v-else>{{ t('model.none') }}</p>
          <p v-if="view.selection">{{ t('model.data') }}</p>
          <p>{{ view.enabled ? t('model.on') : t('model.off') }}</p>
          <div v-if="view.edit" class="flex flex-wrap gap-2">
            <UiButton
              type="button"
              :disabled="busy || (!view.enabled && (!view.selection || !view.recipient || !view.country))"
              @click="activate(view.enabled ? undefined : view.selection)"
            >
              {{ view.enabled ? t('model.disable') : t('model.enable') }}
            </UiButton>
            <UiButton
              v-if="view.selection"
              type="button"
              variant="outline"
              :disabled="busy"
              @click="test({ selection: view.selection })"
              >{{ t('model.selected') }}</UiButton
            >
          </div>
          <p v-if="view.edit && view.selection">{{ t('model.cost') }}</p>
        </div>
        <form v-if="view.edit && view.allow_own" novalidate @submit.prevent="submit(false)">
          <fieldset :disabled="busy" class="min-w-0 space-y-4 rounded-lg border p-4">
            <legend class="px-1 font-semibold">{{ t('model.draft') }}</legend>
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
                  {{
                    attempted && errors.key ? errors.key : retained ? t('model.retain') : t('model.absent')
                  }}
                </UiFieldDescription>
              </UiField>
            </div>
            <p>{{ t('model.cost') }}</p>
            <div class="flex flex-wrap gap-2">
              <UiButton type="button" variant="outline" @click="cancel">{{ t('model.cancel') }}</UiButton>
              <UiButton type="button" variant="secondary" @click="submit(true)">{{
                t('model.test')
              }}</UiButton>
              <UiButton type="submit">{{ t('model.save') }}</UiButton>
            </div>
          </fieldset>
        </form>
        <p role="status">{{ status ? messages[status.result] : '' }}</p>
      </section>
      <p v-else role="status">{{ t('states.loading') }}</p>
    </UiCardContent>
  </UiCard>
</template>
