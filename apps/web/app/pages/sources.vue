<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { sourceKinds, type Source, type SourceKind, type SourceSecret } from '@alert-board/api-client'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { dateTime, relative } = useFormat()
const now = useNow()
const notify = useNotify()
useHead({ title: () => t('sources.title') })

const query = useSourcesQuery()
const items = computed(() => query.data.value ?? [])
const status = useViewState(query, () => items.value.length)
const { createSource, updateSource, deleteSource, replaceSourceToken } = useMutations()

// `?new=1` opens the dialog, so that another page can link to it.
const creating = computed({
  get: () => route.query.new === '1',
  set: (open: boolean) => void router.replace({ query: { ...route.query, new: open ? '1' : undefined } }),
})
const editing = ref<Source | null>(null)
const form = reactive({
  name: '',
  kind: 'alertmanager' as string,
  hours: '24',
  severity: 'warning' as NonNullable<Source['default_severity']>,
})
const errors = reactive<{ name?: string; hours?: string }>({})
const failure = ref<unknown>(null)
const secret = ref<SourceSecret | null>(null)

watch(
  creating,
  (open) => {
    if (!open) return
    Object.assign(form, { name: '', kind: 'alertmanager', hours: '24', severity: 'warning' })
    Object.assign(errors, { name: undefined, hours: undefined })
    failure.value = null
  },
  { immediate: true },
)

function edit(source: Source) {
  Object.assign(form, {
    name: source.name,
    kind: source.kind,
    hours: String(source.stale_after_hours),
    severity: source.default_severity ?? 'warning',
  })
  Object.assign(errors, { name: undefined, hours: undefined })
  failure.value = null
  editing.value = source
}

function valid(): boolean {
  errors.name = form.name.trim() ? undefined : messageKey('form.required')
  const hours = Number(form.hours)
  errors.hours =
    editing.value && form.kind !== 'opsgenie' && !(Number.isInteger(hours) && hours >= 1 && hours <= 720)
      ? messageKey('sources.edit.hoursRange')
      : undefined
  return !errors.name && !errors.hours
}

async function create() {
  if (!valid()) return
  failure.value = null
  try {
    const created = await createSource.mutateAsync({
      name: form.name.trim(),
      kind: form.kind as SourceKind,
      // Messages stay off until a person switches them on.
      notify: false,
      stale_after_hours: 24,
      ...(form.kind === 'opsgenie' ? { default_severity: form.severity } : {}),
    })
    creating.value = false
    secret.value = created
  } catch (error) {
    failure.value = error
  }
}

async function save() {
  const source = editing.value
  if (!source || !valid()) return
  failure.value = null
  try {
    await updateSource.mutateAsync({
      id: source.id,
      changes: {
        name: form.name.trim(),
        ...(source.kind === 'opsgenie'
          ? { default_severity: form.severity }
          : { stale_after_hours: Number(form.hours) }),
      },
    })
    editing.value = null
    notify.success(t('sources.edit.done'))
  } catch (error) {
    failure.value = error
  }
}

async function setNotify(source: Source, value: boolean) {
  try {
    await updateSource.mutateAsync({ id: source.id, changes: { notify: value } })
    notify.success(t(value ? 'sources.notify.on' : 'sources.notify.off', { name: source.name }))
  } catch (error) {
    notify.failure(error)
  }
}

const confirm = ref<{ type: 'delete' | 'token'; source: Source } | null>(null)
const confirmOpen = computed({
  get: () => confirm.value !== null,
  set: (open) => {
    if (!open) confirm.value = null
  },
})
async function confirmed() {
  const request = confirm.value
  if (!request) return
  try {
    if (request.type === 'delete') {
      await deleteSource.mutateAsync(request.source.id)
      notify.success(t('sources.delete.done'))
    } else {
      secret.value = await replaceSourceToken.mutateAsync(request.source.id)
    }
  } catch (error) {
    notify.failure(error)
  }
}

const confirmTexts = computed(() => {
  const type = confirm.value?.type ?? 'delete'
  const name = confirm.value?.source.name ?? ''
  return {
    title: t(`sources.${type}.title`, { name }),
    text: t(`sources.${type}.text`),
    action: t(`sources.${type}.action`),
  }
})

const editOpen = computed({
  get: () => editing.value !== null,
  set: (open) => {
    if (!open) editing.value = null
  },
})
const secretOpen = computed({
  get: () => secret.value !== null,
  set: (open) => {
    if (!open) secret.value = null
  },
})
const severityOptions = computed(() =>
  ['critical', 'warning', 'info'].map((value) => ({ value, label: t(`severity.${value}`) })),
)
const kindOptions = computed(() => sourceKinds.map((value) => ({ value, label: t(`sourceKind.${value}`) })))
</script>

<template>
  <ViewFrame
    :title="t('sources.title')"
    :description="t('sources.text')"
    :status="status"
    :error="query.error.value"
    :empty-title="t('sources.empty.title')"
    :empty-text="t('sources.empty.text')"
    @retry="query.refetch()"
  >
    <template #filters>
      <UiButton class="max-md:h-11" @click="creating = true">
        <Plus aria-hidden="true" />
        {{ t('sources.create.action') }}
      </UiButton>
    </template>
    <template #empty-action>
      <UiButton @click="creating = true">{{ t('sources.create.action') }}</UiButton>
    </template>

    <ul class="divide-y rounded-lg border bg-card">
      <li v-for="source in items" :key="source.id" class="flex flex-col gap-3 p-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h2 class="font-semibold wrap-anywhere">{{ source.name }}</h2>
            <p class="text-sm text-muted-foreground">
              {{ t(`sourceKind.${source.kind}`) }},
              <template v-if="source.last_delivery_at">
                {{ t('sources.lastDelivery') }}
                <time :datetime="source.last_delivery_at" :title="dateTime(source.last_delivery_at)">{{
                  relative(source.last_delivery_at, now)
                }}</time>
              </template>
              <template v-else>{{ t('sources.neverDelivered') }}</template>
            </p>
            <p class="font-mono text-xs break-all text-muted-foreground">{{ source.intake_url }}</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <UiButton variant="outline" size="sm" class="max-md:h-11" @click="edit(source)">
              {{ t('actions.edit') }} <span class="sr-only">{{ source.name }}</span>
            </UiButton>
            <UiButton
              variant="outline"
              size="sm"
              class="max-md:h-11"
              @click="confirm = { type: 'token', source }"
            >
              {{ t('sources.token.action') }} <span class="sr-only">{{ source.name }}</span>
            </UiButton>
            <UiButton
              variant="ghost"
              size="sm"
              class="max-md:h-11"
              @click="confirm = { type: 'delete', source }"
            >
              {{ t('actions.delete') }} <span class="sr-only">{{ source.name }}</span>
            </UiButton>
          </div>
        </div>
        <div class="flex items-center gap-3">
          <UiSwitch
            :id="`notify-${source.id}`"
            :model-value="source.notify"
            :aria-describedby="`notify-${source.id}-hint`"
            @update:model-value="setNotify(source, $event)"
          />
          <div class="flex flex-col">
            <UiLabel :for="`notify-${source.id}`">
              {{ t('sources.notify.label') }} <span class="sr-only">{{ source.name }}</span>
            </UiLabel>
            <span :id="`notify-${source.id}-hint`" class="text-sm text-muted-foreground">
              {{ t('sources.notify.hint') }}
            </span>
          </div>
        </div>
      </li>
    </ul>

    <template #after><WindkraftAutomation :sources="items" /></template>
    <template #dialogs>
      <FormDialog
        v-model:open="creating"
        :title="t('sources.create.title')"
        :description="t('sources.create.text')"
        :submit-label="t('sources.create.action')"
        :failure="failure"
        :busy="createSource.asyncStatus.value === 'loading'"
        @submit="create"
      >
        <SelectField v-model="form.kind" :label="t('sources.field.kind')" :options="kindOptions" />
        <TextField
          v-model="form.name"
          :label="t('form.name')"
          :hint="t('sources.field.nameHint')"
          :error="errors.name"
          :maxlength="80"
          required
        />
        <SelectField
          v-if="form.kind === 'opsgenie'"
          v-model="form.severity"
          :label="t('sources.field.defaultSeverity')"
          :options="severityOptions"
        />
      </FormDialog>
      <FormDialog
        v-model:open="editOpen"
        :title="t('sources.edit.title')"
        :description="form.kind === 'opsgenie' ? t('sources.edit.opsgenie') : t('sources.edit.text')"
        :submit-label="t('actions.save')"
        :failure="failure"
        :busy="updateSource.asyncStatus.value === 'loading'"
        @submit="save"
      >
        <TextField
          v-model="form.name"
          :label="t('form.name')"
          :error="errors.name"
          :maxlength="80"
          required
        />
        <SelectField
          v-if="form.kind === 'opsgenie'"
          v-model="form.severity"
          :label="t('sources.field.defaultSeverity')"
          :options="severityOptions"
        />
        <TextField
          v-else
          v-model="form.hours"
          :label="t('sources.field.hours')"
          :hint="t('sources.field.hoursHint')"
          :error="errors.hours"
          inputmode="numeric"
          required
        />
      </FormDialog>
      <SecretDialog
        v-model:open="secretOpen"
        :title="t('sources.setup.title', { name: secret?.source.name ?? '' })"
        :description="t('sources.setup.once')"
      >
        <SourceSetup v-if="secret" :secret="secret" />
      </SecretDialog>
      <ConfirmDialog
        v-model:open="confirmOpen"
        :title="confirmTexts.title"
        :description="confirmTexts.text"
        :confirm-label="confirmTexts.action"
        @confirm="confirmed"
      />
    </template>
  </ViewFrame>
</template>
