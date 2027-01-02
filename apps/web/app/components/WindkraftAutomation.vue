<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Schemas, Target } from '@alert-board/api-client'
import { ChevronDown, CircleAlert } from '@lucide/vue'

// The settings of the automatic tasks. One request saves them all. The slot holds further buttons
// beside the one that saves, also while the settings load or cannot be read.
const props = defineProps<{ projects: Target[]; severalServers: boolean }>()
/** True while the form holds changes that are not saved. A refresh keeps them. */
const dirty = defineModel<boolean>('dirty', { required: true })
const { t } = useI18n()
const notify = useNotify()
const { query, save } = useAutomation()
const sources = useSourcesQuery()
const id = useId()

const draft = ref<Schemas['WindkraftAutomation']>()
const more = ref(false)
const busy = ref(false)
let changes = 0
watch(
  query.data,
  (value) => {
    if (!value || dirty.value) return
    draft.value = { ...value, ...routesToSave(value), overrides: [...value.overrides] }
    if (!value.default_target_id) more.value = true
  },
  { immediate: true },
)

const problem = computed(() => draft.value && automationProblem(draft.value))
const blocked = computed(() => draft.value?.overrides.some((route) => route.blocked))
const options = computed(() =>
  props.projects.map((project) => ({
    value: project.id,
    label: props.severalServers
      ? `${project.project_name} · ${serverHost(project.server_url ?? '')}`
      : (project.project_name ?? ''),
  })),
)
const standard = computed(() => {
  const chosen = options.value.find((option) => option.value === draft.value?.default_target_id)
  return chosen ? t('automation.defaultOf', { name: chosen.label }) : t('automation.inherit')
})
const severities = computed(() => [
  { value: 'critical', label: t('severity.critical') },
  { value: 'warning', label: t('severity.warning') },
  { value: 'info', label: t('automation.allSeverities') },
])

function change(values: Partial<Schemas['WindkraftAutomation']>) {
  if (!draft.value) return
  draft.value = { ...draft.value, ...values }
  changes++
  dirty.value = true
}
function enable(enabled: boolean) {
  change({ enabled })
  // Nobody turns the tasks on without seeing who can read what is sent.
  if (enabled) more.value = true
}

// The browser refuses an empty or wrong number on saving, so the draft keeps the last whole one.
function limit(value: string | number) {
  const count = Number(value)
  if (value !== '' && Number.isInteger(count)) change({ daily_limit: count })
}

async function submit() {
  if (!draft.value || busy.value) return
  const saved = changes
  busy.value = true
  try {
    await save(draft.value)
    if (saved === changes) dirty.value = false
    notify.success(t('automation.saved'))
    await query.refetch()
  } catch (error) {
    notify.failure(error)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <UiAlert v-if="query.error.value" variant="destructive" role="alert" class="mt-6">
    <CircleAlert />
    <UiAlertDescription>
      <p>{{ t('automation.error') }}</p>
      <UiButton variant="outline" size="sm" class="mt-3 text-foreground max-md:h-11" @click="query.refetch()">
        {{ t('states.error.retry') }}
      </UiButton>
    </UiAlertDescription>
  </UiAlert>
  <div v-else-if="!draft" role="status" class="mt-6 flex flex-col gap-3">
    <span class="sr-only">{{ t('states.loading') }}</span>
    <UiSkeleton v-for="n in 3" :key="n" class="h-12" />
  </div>

  <form v-if="draft" @submit.prevent="submit">
    <UiAlert v-if="query.data.value?.limit_reached" role="status" class="mt-6">
      <CircleAlert />
      <UiAlertDescription>{{ t('automation.full') }}</UiAlertDescription>
    </UiAlert>
    <UiAlert v-if="blocked" variant="destructive" role="alert" class="mt-6">
      <CircleAlert />
      <UiAlertDescription>{{ t('automation.blocked') }}</UiAlertDescription>
    </UiAlert>

    <h3 class="mt-6 mb-1 text-base font-semibold">{{ t('automation.title') }}</h3>
    <p v-if="severalServers" class="mb-3 text-sm text-muted-foreground">{{ t('automation.allServers') }}</p>
    <CustomSettingsRow class="border-t py-3.25">
      <UiLabel :for="`${id}-on`" class="leading-5 font-semibold">{{ t('automation.enable') }}</UiLabel>
      <p :id="`${id}-on-hint`" class="text-sm text-muted-foreground">{{ t('automation.enableHint') }}</p>
      <template #control>
        <UiSwitch
          :id="`${id}-on`"
          :model-value="draft.enabled"
          :aria-describedby="`${id}-on-hint`"
          class="h-5.5 w-9.5 px-0.5 [&>span]:data-[state=checked]:translate-x-4"
          @update:model-value="enable"
        />
      </template>
    </CustomSettingsRow>
    <CustomSettingsRow class="border-t py-3.25">
      <UiLabel :for="`${id}-severity`" class="leading-5 font-semibold">{{
        t('automation.severity')
      }}</UiLabel>
      <template #control>
        <UiNativeSelect
          :id="`${id}-severity`"
          :model-value="draft.minimum_severity ?? 'info'"
          class="field-sizing-content max-md:h-11"
          @update:model-value="
            change({ minimum_severity: $event as Schemas['WindkraftAutomation']['minimum_severity'] })
          "
        >
          <UiNativeSelectOption v-for="option in severities" :key="option.value" :value="option.value">
            {{ option.label }}
          </UiNativeSelectOption>
        </UiNativeSelect>
      </template>
    </CustomSettingsRow>
    <CustomSettingsRow class="border-t py-3.25">
      <UiLabel :for="`${id}-limit`" class="leading-5 font-semibold">{{ t('automation.cap') }}</UiLabel>
      <p :id="`${id}-limit-hint`" class="text-sm text-muted-foreground">{{ t('automation.capHint') }}</p>
      <template #control>
        <UiInput
          :id="`${id}-limit`"
          :model-value="draft.daily_limit"
          type="number"
          min="1"
          max="2147483647"
          required
          :aria-describedby="`${id}-limit-hint`"
          class="w-23 [appearance:textfield] text-right tabular-nums max-md:h-11 [&::-webkit-inner-spin-button]:appearance-none"
          @update:model-value="limit"
        />
      </template>
    </CustomSettingsRow>

    <h3 class="mt-6 mb-1 text-base font-semibold">{{ t('automation.sources') }}</h3>
    <UiAlert v-if="sources.error.value" variant="destructive" role="alert" class="my-3">
      <CircleAlert />
      <UiAlertDescription>
        <p>{{ t('automation.sourcesError') }}</p>
        <UiButton
          type="button"
          variant="outline"
          size="sm"
          class="mt-3 text-foreground max-md:h-11"
          @click="sources.refetch()"
        >
          {{ t('states.error.retry') }}
        </UiButton>
      </UiAlertDescription>
    </UiAlert>
    <div v-else-if="!sources.data.value" role="status" class="my-3 flex flex-col gap-3">
      <span class="sr-only">{{ t('states.loading') }}</span>
      <UiSkeleton v-for="n in 3" :key="n" class="h-9 max-md:h-11" />
    </div>
    <p v-if="sources.data.value?.length === 0" class="text-sm text-muted-foreground">
      {{ t('automation.noSources') }}
    </p>
    <CustomSettingsRow
      v-for="(source, index) in sources.data.value ?? []"
      :key="source.id"
      class="border-t py-3.25"
    >
      <UiLabel :for="`${id}-source-${index}`" class="leading-5 font-semibold">{{ source.name }}</UiLabel>
      <template #control>
        <UiNativeSelect
          :id="`${id}-source-${index}`"
          :model-value="routeChoice(draft, source.id)"
          class="field-sizing-content max-md:h-11"
          @update:model-value="change(routeChange(draft, source.id, String($event)))"
        >
          <UiNativeSelectOption v-if="routeChoice(draft, source.id) === stillBlocked" :value="stillBlocked">
            {{ t('automation.removed') }}
          </UiNativeSelectOption>
          <UiNativeSelectOption value="">{{ standard }}</UiNativeSelectOption>
          <UiNativeSelectOption v-for="option in options" :key="option.value" :value="option.value">
            {{ option.label }}
          </UiNativeSelectOption>
          <UiNativeSelectOption :value="noTasks">{{ t('automation.noTasks') }}</UiNativeSelectOption>
        </UiNativeSelect>
      </template>
    </CustomSettingsRow>

    <UiCollapsible v-model:open="more" class="border-t">
      <UiCollapsibleTrigger as-child>
        <UiButton
          type="button"
          variant="ghost"
          class="group -mx-2 w-[calc(100%+1rem)] justify-between has-[>svg]:px-2 max-md:h-11"
        >
          {{ t('automation.more') }}
          <ChevronDown
            aria-hidden="true"
            class="text-muted-foreground group-data-[state=open]:rotate-180 motion-safe:transition-transform"
          />
        </UiButton>
      </UiCollapsibleTrigger>
      <UiCollapsibleContent class="flex flex-col gap-4 pt-2 pb-1">
        <SelectField
          :label="t('automation.project')"
          :model-value="draft.default_target_id ?? ''"
          :options="[{ value: '', label: t('automation.none') }, ...options]"
          @update:model-value="change({ default_target_id: $event || undefined })"
        />
        <SelectField
          :label="t('windkraft.state')"
          :model-value="draft.state"
          :options="[
            { value: 'new', label: t('windkraft.new') },
            { value: 'backlog', label: t('windkraft.backlog') },
          ]"
          @update:model-value="change({ state: $event === 'new' ? 'new' : 'backlog' })"
        />
        <p class="text-sm text-muted-foreground">{{ t('automation.disclosure') }}</p>
      </UiCollapsibleContent>
    </UiCollapsible>

    <div class="mt-6 flex flex-wrap gap-2.5">
      <UiButton
        class="max-md:h-11"
        type="submit"
        :disabled="busy || !automationReady(draft)"
        :aria-describedby="problem ? `${id}-problem` : undefined"
      >
        {{ t('actions.save') }}
      </UiButton>
      <slot />
      <p v-if="problem" :id="`${id}-problem`" class="basis-full text-sm text-muted-foreground">
        {{ problem === 'project' ? t('automation.needsProject') : t('automation.needsRoute') }}
      </p>
    </div>
  </form>
  <div v-else class="mt-6 flex flex-wrap gap-2.5"><slot /></div>
</template>
